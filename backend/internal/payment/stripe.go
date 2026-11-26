package payment

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/url"
	"strings"

	"github.com/dioeng/ecommerce-challenge/internal/commons"
	"github.com/dioeng/ecommerce-challenge/internal/domain"
	"github.com/stripe/stripe-go/v82"
)

type StripeProvider struct {
	FrontendBaseURL string
	api             sessionAPI
}

type sessionAPI interface {
	Create(ctx context.Context, params *stripe.CheckoutSessionCreateParams) (*stripe.CheckoutSession, error)
	Retrieve(ctx context.Context, id string) (*stripe.CheckoutSession, error)
	Expire(ctx context.Context, id string) error
	Refund(ctx context.Context, params *stripe.RefundCreateParams) (*stripe.Refund, error)
}

type stripeClient struct {
	client *stripe.Client
}

func (c stripeClient) Create(ctx context.Context, params *stripe.CheckoutSessionCreateParams) (*stripe.CheckoutSession, error) {
	return c.client.V1CheckoutSessions.Create(ctx, params)
}

func (c stripeClient) Retrieve(ctx context.Context, id string) (*stripe.CheckoutSession, error) {
	return c.client.V1CheckoutSessions.Retrieve(ctx, id, nil)
}

func (c stripeClient) Expire(ctx context.Context, id string) error {
	_, err := c.client.V1CheckoutSessions.Expire(ctx, id, nil)
	return err
}

func (c stripeClient) Refund(ctx context.Context, params *stripe.RefundCreateParams) (*stripe.Refund, error) {
	return c.client.V1Refunds.Create(ctx, params)
}

func NewStripeProvider(secret, frontendBaseURL string) StripeProvider {
	return StripeProvider{
		FrontendBaseURL: strings.TrimRight(frontendBaseURL, "/"),
		api:             stripeClient{client: stripe.NewClient(secret)},
	}
}

func (p StripeProvider) Name() domain.PaymentProvider {
	return domain.PaymentProviderStripe
}

func (p StripeProvider) CreateCheckout(ctx context.Context, order domain.Order) (domain.CheckoutSession, error) {
	base := p.FrontendBaseURL
	if fromRequest := commons.ReturnBase(ctx); fromRequest != "" {
		base = fromRequest
	}
	if base == "" {
		return domain.CheckoutSession{}, commons.WithMessage(commons.ErrInternal, "store address is not configured")
	}

	orderID := url.QueryEscape(order.ID)
	params := &stripe.CheckoutSessionCreateParams{
		Mode:              stripe.String(string(stripe.CheckoutSessionModePayment)),
		SuccessURL:        stripe.String(base + "/checkout/success?order_id=" + orderID),
		CancelURL:         stripe.String(base + "/checkout/cancel?order_id=" + orderID),
		ClientReferenceID: stripe.String(order.ID),
		Metadata:          map[string]string{"order_id": order.ID},
		LineItems:         lineItems(order),
	}
	if email := strings.TrimSpace(order.CustomerEmail); strings.Contains(email, "@") && !strings.ContainsAny(email, " \t") {
		params.CustomerEmail = stripe.String(email)
	}
	if order.IdempotencyKey != "" {
		params.SetIdempotencyKey(order.IdempotencyKey)
	}

	session, err := p.api.Create(ctx, params)
	if err != nil {
		return domain.CheckoutSession{}, paymentError(err)
	}
	if session.URL == "" || session.ID == "" {
		return domain.CheckoutSession{}, commons.WithMessage(commons.ErrInternal, "payment page was not created")
	}
	return domain.CheckoutSession{URL: session.URL, SessionID: session.ID}, nil
}

func (p StripeProvider) Paid(ctx context.Context, order domain.Order) error {
	if strings.TrimSpace(order.PaymentSessionID) == "" {
		return commons.WithMessage(commons.ErrValidation, "payment is not complete")
	}
	session, err := p.api.Retrieve(ctx, order.PaymentSessionID)
	if err != nil {
		return paymentError(err)
	}
	if session.Metadata["order_id"] != order.ID || session.PaymentStatus != stripe.CheckoutSessionPaymentStatusPaid {
		return commons.WithMessage(commons.ErrValidation, "payment is not complete")
	}
	if session.AmountTotal != orderCents(order) {
		return commons.WithMessage(commons.ErrValidation, "payment amount does not match the order")
	}
	return nil
}

func (p StripeProvider) Abandon(ctx context.Context, sessionID string) {
	if strings.TrimSpace(sessionID) == "" || p.api == nil {
		return
	}
	_ = p.api.Expire(ctx, sessionID)
}

func (p StripeProvider) Refund(ctx context.Context, order domain.Order) error {
	if strings.TrimSpace(order.PaymentSessionID) == "" {
		return commons.WithMessage(commons.ErrValidation, "payment cannot be refunded")
	}
	session, err := p.api.Retrieve(ctx, order.PaymentSessionID)
	if err != nil {
		return paymentError(err)
	}
	if session.Metadata["order_id"] != order.ID || session.PaymentIntent == nil || session.PaymentIntent.ID == "" {
		return commons.WithMessage(commons.ErrValidation, "payment cannot be refunded")
	}
	params := &stripe.RefundCreateParams{
		PaymentIntent: stripe.String(session.PaymentIntent.ID),
		Reason:        stripe.String(string(stripe.RefundReasonRequestedByCustomer)),
		Metadata:      map[string]string{"order_id": order.ID},
	}
	params.SetIdempotencyKey("refund-" + order.ID)
	refund, err := p.api.Refund(ctx, params)
	if err != nil {
		var stripeErr *stripe.Error
		if errors.As(err, &stripeErr) && stripeErr.Code == stripe.ErrorCodeChargeAlreadyRefunded {
			return nil
		}
		return paymentError(err)
	}
	if refund.Status != stripe.RefundStatusSucceeded && refund.Status != stripe.RefundStatusPending {
		return commons.WithMessage(commons.ErrValidation, "refund was not accepted")
	}
	return nil
}

func lineItems(order domain.Order) []*stripe.CheckoutSessionCreateLineItemParams {
	items := make([]*stripe.CheckoutSessionCreateLineItemParams, 0, len(order.Items)+2)
	for _, item := range order.Items {
		items = append(items, priceLine(productLabel(item), item.Quantity, usdCents(item.UnitPrice)))
	}
	if cents := usdCents(order.Shipping); cents > 0 {
		label := "Shipping"
		if order.DeliveryDays > 0 {
			label = fmt.Sprintf("Shipping, %d business days", order.DeliveryDays)
		}
		items = append(items, priceLine(label, 1, cents))
	}
	if cents := usdCents(order.ShippingTax); cents > 0 {
		items = append(items, priceLine("Shipping tax", 1, cents))
	}
	return items
}

func priceLine(name string, quantity int, cents int64) *stripe.CheckoutSessionCreateLineItemParams {
	return &stripe.CheckoutSessionCreateLineItemParams{
		Quantity: stripe.Int64(int64(quantity)),
		PriceData: &stripe.CheckoutSessionCreateLineItemPriceDataParams{
			Currency:   stripe.String(string(stripe.CurrencyUSD)),
			UnitAmount: stripe.Int64(cents),
			ProductData: &stripe.CheckoutSessionCreateLineItemPriceDataProductDataParams{
				Name: stripe.String(name),
			},
		},
	}
}

func orderCents(order domain.Order) int64 {
	var total int64
	for _, item := range order.Items {
		total += usdCents(item.UnitPrice) * int64(item.Quantity)
	}
	total += usdCents(order.Shipping)
	total += usdCents(order.ShippingTax)
	return total
}

func usdCents(amount float64) int64 {
	return int64(math.Round(amount * 100))
}

func productLabel(item domain.OrderItem) string {
	name := strings.TrimSpace(item.Name)
	if name == "" {
		name = strings.TrimSpace(item.SKU)
	}
	if name == "" {
		name = "Product"
	}
	runes := []rune(name)
	if len(runes) > 250 {
		name = string(runes[:250])
	}
	return name
}

func paymentError(err error) error {
	var stripeErr *stripe.Error
	if errors.As(err, &stripeErr) && stripeErr.Type == stripe.ErrorTypeInvalidRequest && stripeErr.Msg != "" {
		return commons.WithMessage(commons.ErrValidation, stripeErr.Msg)
	}
	return commons.Wrap(commons.ErrInternal, err)
}
