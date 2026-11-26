package service

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/dioeng/ecommerce-challenge/internal/commons"
	"github.com/dioeng/ecommerce-challenge/internal/domain"
	portsrepo "github.com/dioeng/ecommerce-challenge/internal/ports/repository"
	portsservice "github.com/dioeng/ecommerce-challenge/internal/ports/service"
)

const notifySlots = 8

type CheckoutService struct {
	products       portsrepo.Product
	orders         portsrepo.Order
	provider       portsservice.Payment
	notifier       portsservice.OrderNotifier
	reservationTTL time.Duration
	notifySem      chan struct{}
	log            *slog.Logger
}

func NewCheckoutService(
	products portsrepo.Product,
	orders portsrepo.Order,
	provider portsservice.Payment,
	notifier portsservice.OrderNotifier,
	reservationTTL time.Duration,
	log *slog.Logger,
) *CheckoutService {
	return &CheckoutService{
		products:       products,
		orders:         orders,
		provider:       provider,
		notifier:       notifier,
		reservationTTL: reservationTTL,
		notifySem:      make(chan struct{}, notifySlots),
		log:            log,
	}
}

func (s *CheckoutService) Checkout(ctx context.Context, actor domain.Actor, req domain.CheckoutRequest) (domain.CheckoutResponse, error) {
	if strings.TrimSpace(req.IdempotencyKey) == "" {
		commons.Warn(s.log, ctx, commons.LogEventCheckoutRejected, commons.ErrIdempotencyRequired)
		return domain.CheckoutResponse{}, commons.ErrIdempotencyRequired
	}
	if len(req.Items) == 0 {
		commons.Warn(s.log, ctx, commons.LogEventCheckoutRejected, commons.ErrItemsRequired, commons.LogAttrIdemKey, req.IdempotencyKey)
		return domain.CheckoutResponse{}, commons.ErrItemsRequired
	}
	for _, item := range req.Items {
		if item.Quantity <= 0 {
			commons.Warn(s.log, ctx, commons.LogEventCheckoutRejected, commons.ErrQuantityInvalid, commons.LogAttrIdemKey, req.IdempotencyKey, commons.LogAttrProductID, item.ProductID)
			return domain.CheckoutResponse{}, commons.ErrQuantityInvalid
		}
	}

	if existing, err := s.orders.FindByIdempotencyKey(ctx, req.IdempotencyKey); err == nil {
		if !actor.Allowed(existing.UserID) {
			commons.Warn(s.log, ctx, commons.LogEventOrderAccessDenied, commons.ErrForbidden, commons.LogAttrOrderID, existing.ID, commons.LogAttrIdemKey, req.IdempotencyKey)
			return domain.CheckoutResponse{}, commons.ErrForbidden
		}
		commons.Info(s.log, ctx, commons.LogEventCheckoutReplayed, commons.LogAttrOrderID, existing.ID, commons.LogAttrIdemKey, req.IdempotencyKey, commons.LogAttrOrderState, existing.Status)
		return domain.CheckoutResponse{Order: existing, Provider: string(existing.PaymentProvider)}, nil
	} else if !errors.Is(err, commons.ErrNotFound) {
		commons.Error(s.log, ctx, commons.LogEventCheckoutFailed, err, commons.LogAttrIdemKey, req.IdempotencyKey, commons.LogAttrReason, "idempotency lookup failed")
		return domain.CheckoutResponse{}, commons.Normalize(err)
	}

	qtyByID := map[string]int{}
	ids := make([]string, 0, len(req.Items))
	for _, item := range req.Items {
		if _, ok := qtyByID[item.ProductID]; !ok {
			ids = append(ids, item.ProductID)
		}
		qtyByID[item.ProductID] += item.Quantity
	}

	products, err := s.products.GetByIDs(ctx, ids)
	if err != nil {
		commons.Error(s.log, ctx, commons.LogEventCheckoutFailed, err, commons.LogAttrIdemKey, req.IdempotencyKey, commons.LogAttrReason, "product lookup failed")
		return domain.CheckoutResponse{}, err
	}

	lines := make([]domain.ReservedLine, 0, len(ids))
	for _, id := range ids {
		qty := qtyByID[id]
		p, ok := products[id]
		if !ok {
			err = commons.WithMessagef(commons.ErrProductNotFound, "product %s not found", id)
			commons.Warn(s.log, ctx, commons.LogEventCheckoutRejected, err, commons.LogAttrIdemKey, req.IdempotencyKey, commons.LogAttrProductID, id)
			return domain.CheckoutResponse{}, err
		}
		if p.Stock < qty {
			err = commons.WithMessagef(commons.ErrInsufficientStock, "insufficient stock for sku %s", p.SKU)
			commons.Warn(s.log, ctx, commons.LogEventCheckoutRejected, err, commons.LogAttrIdemKey, req.IdempotencyKey, commons.LogAttrProductID, p.ID, commons.LogAttrSKU, p.SKU)
			return domain.CheckoutResponse{}, err
		}
		lines = append(lines, domain.ReservedLine{Product: p, Quantity: qty, UnitPrice: p.Price})
	}

	address, err := req.Address.Normalize()
	if err != nil {
		err = commons.WithMessage(commons.ErrValidation, "a complete delivery address is required")
		commons.Warn(s.log, ctx, commons.LogEventCheckoutRejected, err, commons.LogAttrIdemKey, req.IdempotencyKey)
		return domain.CheckoutResponse{}, err
	}
	var weight float64
	for _, line := range lines {
		weight += line.Product.WeightKg * float64(line.Quantity)
	}
	shipment, err := domain.QuoteShipment(weight, req.DeliveryDays, time.Now())
	if err != nil {
		err = commons.WithMessage(commons.ErrValidation, "choose a 2 or 5 day delivery")
		commons.Warn(s.log, ctx, commons.LogEventCheckoutRejected, err, commons.LogAttrIdemKey, req.IdempotencyKey)
		return domain.CheckoutResponse{}, err
	}
	shipment.Address = address

	expiresAt := time.Now().Add(s.reservationTTL)
	order, err := s.orders.CreatePendingWithReservation(
		ctx,
		actor.UserID,
		s.provider.Name(),
		strings.TrimSpace(actor.Email),
		req.IdempotencyKey,
		lines,
		expiresAt,
		shipment,
	)
	if err != nil {
		commons.Error(s.log, ctx, commons.LogEventCheckoutFailed, err, commons.LogAttrIdemKey, req.IdempotencyKey, commons.LogAttrReason, "stock reservation failed")
		return domain.CheckoutResponse{}, err
	}

	session, err := s.provider.CreateCheckout(ctx, order)
	if err != nil {
		_ = s.orders.ReleaseOrder(ctx, order.ID, domain.OrderStatusCancelled)
		commons.Error(s.log, ctx, commons.LogEventPaymentSessionFailed, err, commons.LogAttrOrderID, order.ID, commons.LogAttrIdemKey, req.IdempotencyKey, commons.LogAttrReason, "reservation released")
		return domain.CheckoutResponse{}, err
	}
	if err := s.orders.SetPaymentSession(ctx, order.ID, session.SessionID); err != nil {
		s.provider.Abandon(ctx, session.SessionID)
		_ = s.orders.ReleaseOrder(ctx, order.ID, domain.OrderStatusCancelled)
		commons.Error(s.log, ctx, commons.LogEventPaymentSessionFailed, err, commons.LogAttrOrderID, order.ID, commons.LogAttrSessionID, session.SessionID, commons.LogAttrReason, "could not store payment session")
		return domain.CheckoutResponse{}, commons.Normalize(err)
	}
	order.PaymentSessionID = session.SessionID

	commons.Info(s.log, ctx, commons.LogEventCheckoutReserved,
		commons.LogAttrOrderID, order.ID,
		commons.LogAttrSessionID, session.SessionID,
		commons.LogAttrIdemKey, req.IdempotencyKey,
		commons.LogAttrPayment, s.provider.Name(),
		commons.LogAttrItems, len(lines),
		commons.LogAttrOrderState, order.Status,
	)
	url := session.URL
	return domain.CheckoutResponse{
		Order:       order,
		CheckoutURL: &url,
		Provider:    string(s.provider.Name()),
	}, nil
}

func (s *CheckoutService) Confirm(ctx context.Context, actor domain.Actor, orderID string) (domain.Order, error) {
	order, err := s.loadOwned(ctx, actor, orderID)
	if err != nil {
		return domain.Order{}, err
	}
	if order.Status == domain.OrderStatusPaid {
		commons.Info(s.log, ctx, commons.LogEventOrderConfirmed, commons.LogAttrOrderID, order.ID, commons.LogAttrOrderState, order.Status, commons.LogAttrReason, "already paid")
		return order, nil
	}
	if order.Status != domain.OrderStatusPending {
		err = commons.WithMessage(commons.ErrValidation, "order cannot be confirmed")
		commons.Warn(s.log, ctx, commons.LogEventOrderConfirmRejected, err, commons.LogAttrOrderID, order.ID, commons.LogAttrOrderState, order.Status)
		return domain.Order{}, err
	}
	if order.PaymentProvider == domain.PaymentProviderStripe {
		if err := s.provider.Paid(ctx, order); err != nil {
			commons.Warn(s.log, ctx, commons.LogEventOrderConfirmRejected, err, commons.LogAttrOrderID, order.ID, commons.LogAttrSessionID, order.PaymentSessionID, commons.LogAttrReason, "payment is not complete")
			return domain.Order{}, err
		}
	}
	if err := s.orders.MarkPaid(ctx, order.ID); err != nil {
		commons.Error(s.log, ctx, commons.LogEventOrderConfirmRejected, err, commons.LogAttrOrderID, order.ID, commons.LogAttrReason, "mark paid failed")
		return domain.Order{}, err
	}
	order.Status = domain.OrderStatusPaid
	commons.Info(s.log, ctx, commons.LogEventOrderConfirmed, commons.LogAttrOrderID, order.ID, commons.LogAttrPayment, order.PaymentProvider, commons.LogAttrItems, len(order.Items), commons.LogAttrOrderState, order.Status)
	s.enqueuePaid(ctx, order)
	return order, nil
}

func (s *CheckoutService) GetOrder(ctx context.Context, actor domain.Actor, id string) (domain.Order, error) {
	return s.loadOwned(ctx, actor, id)
}

func (s *CheckoutService) ListOrders(ctx context.Context, actor domain.Actor) ([]domain.Order, error) {
	if actor.UserID == "" {
		return nil, commons.ErrLoginRequired
	}
	orders, err := s.orders.ListByUser(ctx, actor.UserID)
	if err != nil {
		commons.Error(s.log, ctx, commons.LogEventCheckoutFailed, err, commons.LogAttrReason, "list orders failed")
		return nil, commons.Normalize(err)
	}
	if orders == nil {
		orders = []domain.Order{}
	}
	return orders, nil
}

func (s *CheckoutService) Cancel(ctx context.Context, actor domain.Actor, id string) (domain.Order, error) {
	order, err := s.loadOwned(ctx, actor, id)
	if err != nil {
		return domain.Order{}, err
	}
	if order.Status == domain.OrderStatusCancelled {
		return order, nil
	}
	if order.ArrivesAt.IsZero() || !time.Now().Before(order.ArrivesAt) || (order.Status != domain.OrderStatusPending && order.Status != domain.OrderStatusPaid) {
		err = commons.WithMessage(commons.ErrValidation, "this order can no longer be cancelled")
		commons.Warn(s.log, ctx, commons.LogEventOrderCancelled, err, commons.LogAttrOrderID, order.ID, commons.LogAttrOrderState, order.Status)
		return domain.Order{}, err
	}
	if order.Status == domain.OrderStatusPending {
		if err := s.orders.ReleaseOrder(ctx, id, domain.OrderStatusCancelled); err != nil {
			commons.Error(s.log, ctx, commons.LogEventCheckoutFailed, err, commons.LogAttrOrderID, id, commons.LogAttrReason, "cancel failed")
			return domain.Order{}, err
		}
		commons.Info(s.log, ctx, commons.LogEventOrderCancelled, commons.LogAttrOrderID, id, commons.LogAttrOrderState, domain.OrderStatusCancelled)
		return s.orders.GetByID(ctx, id)
	}
	if order.PaymentProvider == domain.PaymentProviderStripe {
		if err := s.provider.Refund(ctx, order); err != nil {
			commons.Error(s.log, ctx, commons.LogEventOrderCancelled, err, commons.LogAttrOrderID, order.ID, commons.LogAttrSessionID, order.PaymentSessionID, commons.LogAttrReason, "refund before cancel failed")
			return domain.Order{}, err
		}
	}
	if err := s.orders.CancelPaid(ctx, order.ID); err != nil {
		commons.Error(s.log, ctx, commons.LogEventOrderCancelled, err, commons.LogAttrOrderID, order.ID, commons.LogAttrReason, "cancel paid order failed")
		return domain.Order{}, err
	}
	order.Status = domain.OrderStatusCancelled
	commons.Info(s.log, ctx, commons.LogEventOrderCancelled, commons.LogAttrOrderID, order.ID, commons.LogAttrOrderState, order.Status)
	return order, nil
}

func (s *CheckoutService) Rate(ctx context.Context, actor domain.Actor, orderID, productID string, rating int, comment string) (domain.Order, error) {
	order, err := s.loadOwned(ctx, actor, orderID)
	if err != nil {
		return domain.Order{}, err
	}
	if order.Status != domain.OrderStatusPaid {
		err = commons.WithMessage(commons.ErrValidation, "only a paid order can be rated")
		commons.Warn(s.log, ctx, commons.LogEventCheckoutRejected, err, commons.LogAttrOrderID, order.ID)
		return domain.Order{}, err
	}
	if rating < 1 || rating > 5 {
		return domain.Order{}, commons.WithMessage(commons.ErrValidation, "rating must be from 1 to 5")
	}
	found := false
	for _, item := range order.Items {
		if item.ProductID == productID {
			found = true
			break
		}
	}
	if !found {
		return domain.Order{}, commons.WithMessage(commons.ErrValidation, "that product is not in this order")
	}
	for _, rated := range order.RatedProductIDs {
		if rated == productID {
			return order, nil
		}
	}
	comment = domain.CleanText(comment)
	if domain.ContainsDangerousMarkup(comment) || len([]rune(comment)) > 400 {
		return domain.Order{}, commons.WithMessage(commons.ErrValidation, "comment is not valid")
	}
	review := domain.Review{Author: domain.ReviewAuthor(actor.Name, actor.Email), Rating: rating, Comment: comment}
	if err := s.products.AddReview(ctx, productID, review); err != nil {
		commons.Error(s.log, ctx, commons.LogEventCheckoutFailed, err, commons.LogAttrOrderID, order.ID, commons.LogAttrProductID, productID, commons.LogAttrReason, "save rating failed")
		return domain.Order{}, commons.Normalize(err)
	}
	if err := s.orders.MarkRated(ctx, order.ID, productID); err != nil {
		commons.Error(s.log, ctx, commons.LogEventCheckoutFailed, err, commons.LogAttrOrderID, order.ID, commons.LogAttrProductID, productID, commons.LogAttrReason, "mark rating failed")
		return domain.Order{}, commons.Normalize(err)
	}
	order.RatedProductIDs = append(order.RatedProductIDs, productID)
	commons.Info(s.log, ctx, commons.LogEventProductUpdated, commons.LogAttrOrderID, order.ID, commons.LogAttrProductID, productID, commons.LogAttrReason, "customer rating saved")
	return order, nil
}

func (s *CheckoutService) Refund(ctx context.Context, actor domain.Actor, id string) (domain.Order, error) {
	order, err := s.loadOwned(ctx, actor, id)
	if err != nil {
		return domain.Order{}, err
	}
	if order.Status == domain.OrderStatusRefunded {
		return order, nil
	}
	if order.Status != domain.OrderStatusPaid || order.PaymentProvider != domain.PaymentProviderStripe {
		err = commons.WithMessage(commons.ErrValidation, "only a paid Stripe order can be refunded")
		commons.Warn(s.log, ctx, commons.LogEventOrderRefunded, err, commons.LogAttrOrderID, order.ID, commons.LogAttrOrderState, order.Status)
		return domain.Order{}, err
	}
	if err := s.provider.Refund(ctx, order); err != nil {
		commons.Error(s.log, ctx, commons.LogEventOrderRefunded, err, commons.LogAttrOrderID, order.ID, commons.LogAttrSessionID, order.PaymentSessionID, commons.LogAttrReason, "stripe refund failed")
		return domain.Order{}, err
	}
	if err := s.orders.MarkRefunded(ctx, order.ID); err != nil {
		commons.Error(s.log, ctx, commons.LogEventOrderRefunded, err, commons.LogAttrOrderID, order.ID, commons.LogAttrReason, "mark refunded failed")
		return domain.Order{}, err
	}
	order.Status = domain.OrderStatusRefunded
	commons.Info(s.log, ctx, commons.LogEventOrderRefunded, commons.LogAttrOrderID, order.ID, commons.LogAttrPayment, order.PaymentProvider, commons.LogAttrOrderState, order.Status)
	return order, nil
}

func (s *CheckoutService) loadOwned(ctx context.Context, actor domain.Actor, id string) (domain.Order, error) {
	order, err := s.orders.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, commons.ErrNotFound) {
			commons.Warn(s.log, ctx, commons.LogEventOrderAccessDenied, commons.ErrOrderNotFound, commons.LogAttrOrderID, id)
			return domain.Order{}, commons.ErrOrderNotFound
		}
		commons.Error(s.log, ctx, commons.LogEventCheckoutFailed, err, commons.LogAttrOrderID, id, commons.LogAttrReason, "order lookup failed")
		return domain.Order{}, commons.Normalize(err)
	}
	if !actor.Allowed(order.UserID) {
		commons.Warn(s.log, ctx, commons.LogEventOrderAccessDenied, commons.ErrForbidden, commons.LogAttrOrderID, order.ID)
		return domain.Order{}, commons.ErrForbidden
	}
	return order, nil
}

func (s *CheckoutService) enqueuePaid(ctx context.Context, order domain.Order) {
	if s.notifier == nil {
		return
	}
	detached := commons.Detach(ctx)
	select {
	case s.notifySem <- struct{}{}:
		go func() {
			defer func() { <-s.notifySem }()
			s.notifier.NotifyPaid(detached, order)
		}()
	default:
		commons.Warn(s.log, ctx, commons.LogEventOrderPaidQueued, nil, commons.LogAttrOrderID, order.ID, commons.LogAttrReason, "notification pool full; ran inline")
		s.notifier.NotifyPaid(detached, order)
	}
}
