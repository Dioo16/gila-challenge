package payment

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/dioeng/ecommerce-challenge/internal/commons"
	"github.com/dioeng/ecommerce-challenge/internal/domain"
	"github.com/stripe/stripe-go/v82"
)

type fakeSessions struct {
	created      *stripe.CheckoutSessionCreateParams
	session      *stripe.CheckoutSession
	err          error
	refundErr    error
	refundStatus stripe.RefundStatus
	expired      string
}

func (f *fakeSessions) Create(_ context.Context, params *stripe.CheckoutSessionCreateParams) (*stripe.CheckoutSession, error) {
	f.created = params
	if f.err != nil {
		return nil, f.err
	}
	if f.session == nil {
		f.session = &stripe.CheckoutSession{ID: "cs_test", URL: "https://checkout.stripe.com/c/pay/cs_test"}
	}
	return f.session, nil
}

func (f *fakeSessions) Retrieve(context.Context, string) (*stripe.CheckoutSession, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.session, nil
}

func (f *fakeSessions) Expire(_ context.Context, id string) error {
	f.expired = id
	return nil
}

func (f *fakeSessions) Refund(context.Context, *stripe.RefundCreateParams) (*stripe.Refund, error) {
	if f.refundErr != nil {
		return nil, f.refundErr
	}
	if f.err != nil {
		return nil, f.err
	}
	status := f.refundStatus
	if status == "" {
		status = stripe.RefundStatusSucceeded
	}
	return &stripe.Refund{ID: "re_test", Status: status}, nil
}

func TestStripeCreateCheckout(t *testing.T) {
	api := &fakeSessions{}
	provider := StripeProvider{FrontendBaseURL: "http://127.0.0.1:5174", api: api}
	order := domain.Order{
		ID:             "order-1",
		CustomerEmail:  "buyer@example.com",
		IdempotencyKey: "idem-1",
		Items: []domain.OrderItem{
			{Name: "Air Purifier", SKU: "AP-002", Quantity: 2, UnitPrice: 189.99},
		},
	}
	ctx := commons.WithReturnBase(context.Background(), "http://localhost:5174")

	session, err := provider.CreateCheckout(ctx, order)
	if err != nil {
		t.Fatal(err)
	}
	if session.URL != "https://checkout.stripe.com/c/pay/cs_test" || session.SessionID != "cs_test" {
		t.Fatalf("session = %+v", session)
	}
	if api.created.Metadata["order_id"] != "order-1" {
		t.Fatalf("metadata = %+v", api.created.Metadata)
	}
	if got := stripe.StringValue(api.created.SuccessURL); got != "http://localhost:5174/checkout/success?order_id=order-1" {
		t.Fatalf("success url = %s", got)
	}
	if got := stripe.StringValue(api.created.CustomerEmail); got != "buyer@example.com" {
		t.Fatalf("email = %s", got)
	}
	if len(api.created.LineItems) != 1 || stripe.Int64Value(api.created.LineItems[0].PriceData.UnitAmount) != 18999 {
		t.Fatalf("line items = %+v", api.created.LineItems)
	}
}

func TestStripePaid(t *testing.T) {
	order := domain.Order{
		ID:               "order-1",
		PaymentSessionID: "cs_test",
		Items:            []domain.OrderItem{{Quantity: 1, UnitPrice: 10}},
	}
	provider := StripeProvider{api: &fakeSessions{session: &stripe.CheckoutSession{
		ID:            "cs_test",
		PaymentStatus: stripe.CheckoutSessionPaymentStatusPaid,
		AmountTotal:   1000,
		Metadata:      map[string]string{"order_id": "order-1"},
	}}}
	if err := provider.Paid(context.Background(), order); err != nil {
		t.Fatal(err)
	}

	unpaid := StripeProvider{api: &fakeSessions{session: &stripe.CheckoutSession{
		ID:            "cs_test",
		PaymentStatus: stripe.CheckoutSessionPaymentStatusUnpaid,
		AmountTotal:   1000,
		Metadata:      map[string]string{"order_id": "order-1"},
	}}}
	err := unpaid.Paid(context.Background(), order)
	if !errors.Is(err, commons.ErrValidation) {
		t.Fatalf("error = %v", err)
	}
}

func TestStripeRefund(t *testing.T) {
	order := domain.Order{ID: "order-1", PaymentSessionID: "cs_test"}
	api := &fakeSessions{session: &stripe.CheckoutSession{
		ID:            "cs_test",
		PaymentIntent: &stripe.PaymentIntent{ID: "pi_test"},
		Metadata:      map[string]string{"order_id": "order-1"},
	}}
	if err := (StripeProvider{api: api}).Refund(context.Background(), order); err != nil {
		t.Fatal(err)
	}

	already := &fakeSessions{
		session:   api.session,
		refundErr: &stripe.Error{Code: stripe.ErrorCodeChargeAlreadyRefunded, Type: stripe.ErrorTypeInvalidRequest},
	}
	if err := (StripeProvider{api: already}).Refund(context.Background(), order); err != nil {
		t.Fatal(err)
	}
}

func TestStripeLocalEdges(t *testing.T) {
	provider := NewStripeProvider("sk_test_local_only", "http://localhost:5173/")
	if provider.Name() != domain.PaymentProviderStripe || provider.FrontendBaseURL != "http://localhost:5173" {
		t.Fatalf("provider = %+v", provider)
	}
	provider.Abandon(context.Background(), "")

	api := &fakeSessions{}
	local := StripeProvider{FrontendBaseURL: "http://localhost:5173", api: api}
	local.Abandon(context.Background(), "  ")
	local.Abandon(context.Background(), "cs_test")
	if api.expired != "cs_test" {
		t.Fatalf("expired %q", api.expired)
	}
	StripeProvider{}.Abandon(context.Background(), "cs_test")

	if _, err := (StripeProvider{api: api}).CreateCheckout(context.Background(), domain.Order{ID: "o"}); !errors.Is(err, commons.ErrInternal) {
		t.Fatalf("empty base error = %v", err)
	}
	emptySession := &fakeSessions{session: &stripe.CheckoutSession{}}
	if _, err := (StripeProvider{FrontendBaseURL: "http://localhost:5173", api: emptySession}).CreateCheckout(context.Background(), domain.Order{ID: "o"}); !errors.Is(err, commons.ErrInternal) {
		t.Fatalf("empty session error = %v", err)
	}
	invalid := &fakeSessions{err: &stripe.Error{Type: stripe.ErrorTypeInvalidRequest, Msg: "bad request"}}
	if _, err := (StripeProvider{FrontendBaseURL: "http://localhost:5173", api: invalid}).CreateCheckout(context.Background(), domain.Order{ID: "o"}); !errors.Is(err, commons.ErrValidation) {
		t.Fatalf("stripe validation error = %v", err)
	}
	broken := &fakeSessions{err: errors.New("down")}
	if _, err := (StripeProvider{FrontendBaseURL: "http://localhost:5173", api: broken}).CreateCheckout(context.Background(), domain.Order{ID: "o"}); !errors.Is(err, commons.ErrInternal) {
		t.Fatalf("stripe internal error = %v", err)
	}

	longName := make([]byte, 260)
	for i := range longName {
		longName[i] = 'a'
	}
	shipping := &fakeSessions{}
	_, err := (StripeProvider{FrontendBaseURL: "http://localhost:5173", api: shipping}).CreateCheckout(context.Background(), domain.Order{
		ID:            "order-2",
		CustomerEmail: "not an email",
		Shipping:      4,
		ShippingTax:   0.32,
		DeliveryDays:  5,
		Items: []domain.OrderItem{
			{SKU: "AP-002", Quantity: 1, UnitPrice: 1},
			{Quantity: 1, UnitPrice: 2},
			{Name: string(longName), Quantity: 1, UnitPrice: 3},
		},
	})
	if err != nil || len(shipping.created.LineItems) != 5 {
		t.Fatalf("lines %d, %v", len(shipping.created.LineItems), err)
	}
	if stripe.StringValue(shipping.created.CustomerEmail) != "" {
		t.Fatal("expected the invalid email to be omitted")
	}

	if err := (StripeProvider{}).Paid(context.Background(), domain.Order{}); !errors.Is(err, commons.ErrValidation) {
		t.Fatalf("missing session error = %v", err)
	}
	mismatch := StripeProvider{api: &fakeSessions{session: &stripe.CheckoutSession{
		PaymentStatus: stripe.CheckoutSessionPaymentStatusPaid,
		AmountTotal:   1,
		Metadata:      map[string]string{"order_id": "order-1"},
	}}}
	if err := mismatch.Paid(context.Background(), domain.Order{
		ID: "order-1", PaymentSessionID: "cs_test",
		Items: []domain.OrderItem{{Quantity: 1, UnitPrice: 10}},
	}); !errors.Is(err, commons.ErrValidation) {
		t.Fatalf("amount error = %v", err)
	}

	if err := (StripeProvider{}).Refund(context.Background(), domain.Order{}); !errors.Is(err, commons.ErrValidation) {
		t.Fatalf("missing refund session error = %v", err)
	}
	rejected := &fakeSessions{session: &stripe.CheckoutSession{Metadata: map[string]string{"order_id": "other"}}}
	if err := (StripeProvider{api: rejected}).Refund(context.Background(), domain.Order{ID: "order-1", PaymentSessionID: "cs_test"}); !errors.Is(err, commons.ErrValidation) {
		t.Fatalf("refund mismatch error = %v", err)
	}
	pending := &fakeSessions{
		session: &stripe.CheckoutSession{
			Metadata:      map[string]string{"order_id": "order-1"},
			PaymentIntent: &stripe.PaymentIntent{ID: "pi_test"},
		},
		refundErr: &stripe.Error{Type: stripe.ErrorTypeAPI, Msg: "no"},
	}
	pending.refundErr = errors.New("down")
	if err := (StripeProvider{api: pending}).Refund(context.Background(), domain.Order{ID: "order-1", PaymentSessionID: "cs_test"}); !errors.Is(err, commons.ErrInternal) {
		t.Fatalf("refund transport error = %v", err)
	}

	lookup := &fakeSessions{err: errors.New("down")}
	order := domain.Order{ID: "order-1", PaymentSessionID: "cs_test", Total: 10}
	if err := (StripeProvider{api: lookup}).Paid(context.Background(), order); err == nil {
		t.Fatal("expected retrieve failure")
	}
	if err := (StripeProvider{api: lookup}).Refund(context.Background(), order); err == nil {
		t.Fatal("expected refund retrieve failure")
	}
	held := &fakeSessions{
		session: &stripe.CheckoutSession{
			Metadata:      map[string]string{"order_id": "order-1"},
			PaymentIntent: &stripe.PaymentIntent{ID: "pi_test"},
		},
		refundStatus: stripe.RefundStatusFailed,
	}
	if err := (StripeProvider{api: held}).Refund(context.Background(), order); !errors.Is(err, commons.ErrValidation) {
		t.Fatalf("refund status error = %v", err)
	}
}

type localBackend struct{}

func (localBackend) Call(_, _, _ string, _ stripe.ParamsContainer, v stripe.LastResponseSetter) error {
	switch dest := v.(type) {
	case *stripe.CheckoutSession:
		dest.ID = "cs_local"
		dest.URL = "https://example.test/pay"
	case *stripe.Refund:
		dest.ID = "re_local"
		dest.Status = stripe.RefundStatusSucceeded
	}
	return nil
}

func (localBackend) CallStreaming(_, _, _ string, _ stripe.ParamsContainer, _ stripe.StreamingLastResponseSetter) error {
	return nil
}

func (localBackend) CallRaw(_, _, _ string, _ []byte, _ *stripe.Params, _ stripe.LastResponseSetter) error {
	return nil
}

func (localBackend) CallMultipart(_, _, _, _ string, _ *bytes.Buffer, _ *stripe.Params, _ stripe.LastResponseSetter) error {
	return nil
}

func (localBackend) SetMaxNetworkRetries(int64) {}

func TestStripeClientWrappers(t *testing.T) {
	client := stripe.NewClient("sk_test_local", stripe.WithBackends(&stripe.Backends{API: localBackend{}}))
	api := stripeClient{client: client}
	session, err := api.Create(context.Background(), &stripe.CheckoutSessionCreateParams{})
	if err != nil || session.ID != "cs_local" {
		t.Fatalf("create = %+v, %v", session, err)
	}
	got, err := api.Retrieve(context.Background(), "cs_local")
	if err != nil || got.ID != "cs_local" {
		t.Fatalf("retrieve = %+v, %v", got, err)
	}
	if err := api.Expire(context.Background(), "cs_local"); err != nil {
		t.Fatal(err)
	}
	refund, err := api.Refund(context.Background(), &stripe.RefundCreateParams{})
	if err != nil || refund.ID != "re_local" {
		t.Fatalf("refund = %+v, %v", refund, err)
	}
}
