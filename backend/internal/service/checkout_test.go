package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/dioeng/ecommerce-challenge/internal/commons"
	"github.com/dioeng/ecommerce-challenge/internal/domain"
	"github.com/dioeng/ecommerce-challenge/internal/payment"
)

type memProducts struct {
	items map[string]domain.Product
}

func (m memProducts) Create(context.Context, domain.ProductInput) (domain.Product, error) {
	return domain.Product{}, nil
}
func (m memProducts) GetByID(_ context.Context, id string) (domain.Product, error) {
	p, ok := m.items[id]
	if !ok {
		return domain.Product{}, commons.ErrNotFound
	}
	return p, nil
}
func (m memProducts) Update(context.Context, string, domain.ProductInput) (domain.Product, error) {
	return domain.Product{}, nil
}
func (m memProducts) Delete(context.Context, string) error { return nil }
func (m memProducts) List(context.Context, domain.ProductSearchParams) (domain.ProductSearchResult, error) {
	return domain.ProductSearchResult{}, nil
}
func (m memProducts) Categories(context.Context) ([]string, error) { return nil, nil }
func (m memProducts) AddReview(_ context.Context, id string, review domain.Review) error {
	p, ok := m.items[id]
	if !ok {
		return commons.ErrNotFound
	}
	p.Reviews = append(p.Reviews, review)
	m.items[id] = p
	return nil
}
func (m memProducts) GetByIDs(_ context.Context, ids []string) (map[string]domain.Product, error) {
	out := map[string]domain.Product{}
	for _, id := range ids {
		if p, ok := m.items[id]; ok {
			out[id] = p
		}
	}
	return out, nil
}

type memOrders struct {
	mu       sync.Mutex
	byID     map[string]domain.Order
	byKey    map[string]string
	released []string
	paid     int
	listErr  error
	listNil  bool
}

func newMemOrders() *memOrders {
	return &memOrders{byID: map[string]domain.Order{}, byKey: map[string]string{}}
}

func (m *memOrders) FindByIdempotencyKey(_ context.Context, key string) (domain.Order, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	id, ok := m.byKey[key]
	if !ok {
		return domain.Order{}, commons.ErrNotFound
	}
	return m.byID[id], nil
}

func (m *memOrders) GetByID(_ context.Context, id string) (domain.Order, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	o, ok := m.byID[id]
	if !ok {
		return domain.Order{}, commons.ErrNotFound
	}
	return o, nil
}

func (m *memOrders) CreatePendingWithReservation(_ context.Context, userID string, provider domain.PaymentProvider, email, idempotencyKey string, lines []domain.ReservedLine, expiresAt time.Time, shipment domain.Shipment) (domain.Order, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	items := make([]domain.OrderItem, 0, len(lines))
	var total float64
	for i, line := range lines {
		items = append(items, domain.OrderItem{
			ID: line.Product.ID + "-" + string(rune('a'+i)), ProductID: line.Product.ID, SKU: line.Product.SKU,
			Name: line.Product.Name, Quantity: line.Quantity, UnitPrice: line.UnitPrice,
		})
		total += line.UnitPrice * float64(line.Quantity)
	}
	order := domain.Order{
		ID: "order-1", UserID: userID, Status: domain.OrderStatusPending, PaymentProvider: provider,
		IdempotencyKey: idempotencyKey, CustomerEmail: email, Items: items, Subtotal: total,
		Shipping: shipment.Shipping, ShippingTax: shipment.ShippingTax,
		Total: total + shipment.Shipping + shipment.ShippingTax, ExpiresAt: expiresAt,
		DeliveryDays: shipment.DeliveryDays, ArrivesAt: shipment.ArrivesAt, Address: shipment.Address,
	}
	m.byID[order.ID] = order
	m.byKey[idempotencyKey] = order.ID
	return order, nil
}

func (m *memOrders) SetPaymentSession(_ context.Context, orderID, sessionID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	o, ok := m.byID[orderID]
	if !ok {
		return commons.ErrNotFound
	}
	o.PaymentSessionID = sessionID
	m.byID[orderID] = o
	return nil
}

func (m *memOrders) MarkPaid(_ context.Context, orderID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	o, ok := m.byID[orderID]
	if !ok {
		return commons.ErrNotFound
	}
	if o.Status == domain.OrderStatusPaid {
		return nil
	}
	o.Status = domain.OrderStatusPaid
	m.byID[orderID] = o
	m.paid++
	return nil
}

func (m *memOrders) MarkRefunded(_ context.Context, orderID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	o, ok := m.byID[orderID]
	if !ok {
		return commons.ErrNotFound
	}
	if o.Status == domain.OrderStatusRefunded {
		return nil
	}
	if o.Status != domain.OrderStatusPaid {
		return commons.WithMessage(commons.ErrValidation, "only a paid order can be refunded")
	}
	o.Status = domain.OrderStatusRefunded
	m.byID[orderID] = o
	return nil
}

func (m *memOrders) CancelPaid(_ context.Context, orderID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	o, ok := m.byID[orderID]
	if !ok {
		return commons.ErrNotFound
	}
	if o.Status == domain.OrderStatusCancelled {
		return nil
	}
	if o.Status != domain.OrderStatusPaid {
		return commons.WithMessage(commons.ErrValidation, "only a paid order can be cancelled")
	}
	o.Status = domain.OrderStatusCancelled
	m.byID[orderID] = o
	return nil
}

func (m *memOrders) MarkRated(_ context.Context, orderID, productID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	o, ok := m.byID[orderID]
	if !ok {
		return commons.ErrNotFound
	}
	for _, id := range o.RatedProductIDs {
		if id == productID {
			return commons.WithMessage(commons.ErrConflict, "this product was already rated")
		}
	}
	o.RatedProductIDs = append(o.RatedProductIDs, productID)
	m.byID[orderID] = o
	return nil
}

func (m *memOrders) ReleaseOrder(_ context.Context, orderID string, newStatus domain.OrderStatus) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	o, ok := m.byID[orderID]
	if !ok {
		return commons.ErrNotFound
	}
	m.released = append(m.released, orderID)
	if o.Status == domain.OrderStatusPending {
		o.Status = newStatus
		m.byID[orderID] = o
	}
	return nil
}

func (m *memOrders) ListExpiredPendingIDs(context.Context, time.Time) ([]string, error) {
	return nil, nil
}

func (m *memOrders) ListByUser(_ context.Context, userID string) ([]domain.Order, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.listErr != nil {
		return nil, m.listErr
	}
	if m.listNil {
		return nil, nil
	}
	out := []domain.Order{}
	for _, order := range m.byID {
		if order.UserID == userID {
			out = append(out, order)
		}
	}
	return out, nil
}

type recordingNotifier struct {
	called chan domain.Order
}

func (n *recordingNotifier) NotifyPaid(_ context.Context, order domain.Order) {
	n.called <- order
}

func ship(req domain.CheckoutRequest) domain.CheckoutRequest {
	if req.DeliveryDays == 0 {
		req.DeliveryDays = domain.DeliveryStandardDays
	}
	if req.Address.Line1 == "" {
		req.Address = domain.Address{Line1: "1 Main St", City: "Austin", Region: "TX", PostalCode: "78701", Country: "US"}
	}
	return req
}

func TestCheckoutValidationTableDriven(t *testing.T) {
	svc := NewCheckoutService(nil, nil, payment.FakeProvider{FrontendBaseURL: "http://localhost"}, nil, time.Minute, nil)
	actor := domain.Actor{UserID: "u1", Email: "a@b.c", Role: domain.UserRoleCustomer}

	tests := []struct {
		name string
		req  domain.CheckoutRequest
		want error
	}{
		{name: "missing idempotency", req: domain.CheckoutRequest{}, want: commons.ErrIdempotencyRequired},
		{name: "missing items", req: domain.CheckoutRequest{IdempotencyKey: "k"}, want: commons.ErrItemsRequired},
		{name: "non positive quantity", req: domain.CheckoutRequest{
			IdempotencyKey: "k",
			Items:          []domain.CheckoutItem{{ProductID: "p1", Quantity: 0}},
		}, want: commons.ErrQuantityInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.Checkout(context.Background(), actor, tt.req)
			if !errors.Is(err, tt.want) {
				t.Fatalf("error = %v; want %v", err, tt.want)
			}
		})
	}
}

func TestCheckoutFlowTableDriven(t *testing.T) {
	product := domain.Product{ID: "p1", SKU: "SKU-1", Name: "Shoes", Price: 10, Stock: 2}
	owner := domain.Actor{UserID: "u1", Email: "owner@example.com", Role: domain.UserRoleCustomer}
	other := domain.Actor{UserID: "u2", Email: "other@example.com", Role: domain.UserRoleCustomer}
	admin := domain.Actor{UserID: "admin", Email: "admin@example.com", Role: domain.UserRoleAdmin}

	newSvc := func(stock int, orders *memOrders, note *recordingNotifier) *CheckoutService {
		p := product
		p.Stock = stock
		return NewCheckoutService(
			memProducts{items: map[string]domain.Product{p.ID: p}},
			orders,
			payment.FakeProvider{FrontendBaseURL: "http://localhost"},
			note,
			time.Minute,
			nil,
		)
	}

	t.Run("pending order keeps request item order and token email", func(t *testing.T) {
		orders := newMemOrders()
		svc := newSvc(5, orders, nil)
		res, err := svc.Checkout(context.Background(), owner, ship(domain.CheckoutRequest{
			IdempotencyKey: "k1",
			CustomerEmail:  "spoof@example.com",
			Items: []domain.CheckoutItem{
				{ProductID: "p1", Quantity: 1},
				{ProductID: "p1", Quantity: 1},
			},
		}))
		if err != nil {
			t.Fatal(err)
		}
		if res.Order.Status != domain.OrderStatusPending {
			t.Fatalf("status = %s", res.Order.Status)
		}
		if res.Order.CustomerEmail != owner.Email {
			t.Fatalf("email = %s", res.Order.CustomerEmail)
		}
		if len(res.Order.Items) != 1 || res.Order.Items[0].Quantity != 2 {
			t.Fatalf("items = %+v", res.Order.Items)
		}
		if res.CheckoutURL == nil || *res.CheckoutURL == "" {
			t.Fatal("expected checkout url")
		}
	})

	t.Run("idempotent replay", func(t *testing.T) {
		orders := newMemOrders()
		svc := newSvc(5, orders, nil)
		req := ship(domain.CheckoutRequest{IdempotencyKey: "k2", Items: []domain.CheckoutItem{{ProductID: "p1", Quantity: 1}}})
		first, err := svc.Checkout(context.Background(), owner, req)
		if err != nil {
			t.Fatal(err)
		}
		second, err := svc.Checkout(context.Background(), owner, req)
		if err != nil {
			t.Fatal(err)
		}
		if second.Order.ID != first.Order.ID {
			t.Fatalf("replay id = %s; want %s", second.Order.ID, first.Order.ID)
		}
	})

	t.Run("missing product", func(t *testing.T) {
		svc := newSvc(5, newMemOrders(), nil)
		_, err := svc.Checkout(context.Background(), owner, ship(domain.CheckoutRequest{
			IdempotencyKey: "k3",
			Items:          []domain.CheckoutItem{{ProductID: "missing", Quantity: 1}},
		}))
		if !errors.Is(err, commons.ErrProductNotFound) {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("insufficient stock", func(t *testing.T) {
		svc := newSvc(1, newMemOrders(), nil)
		_, err := svc.Checkout(context.Background(), owner, ship(domain.CheckoutRequest{
			IdempotencyKey: "k4",
			Items:          []domain.CheckoutItem{{ProductID: "p1", Quantity: 2}},
		}))
		if !errors.Is(err, commons.ErrInsufficientStock) {
			t.Fatalf("error = %v", err)
		}
	})

	t.Run("confirm marks paid once and second confirm is idempotent", func(t *testing.T) {
		orders := newMemOrders()
		note := &recordingNotifier{called: make(chan domain.Order, 1)}
		svc := newSvc(5, orders, note)
		res, err := svc.Checkout(context.Background(), owner, ship(domain.CheckoutRequest{
			IdempotencyKey: "k5",
			Items:          []domain.CheckoutItem{{ProductID: "p1", Quantity: 1}},
		}))
		if err != nil {
			t.Fatal(err)
		}
		paid, err := svc.Confirm(context.Background(), owner, res.Order.ID)
		if err != nil {
			t.Fatal(err)
		}
		if paid.Status != domain.OrderStatusPaid {
			t.Fatalf("status = %s", paid.Status)
		}
		select {
		case got := <-note.called:
			if got.ID != res.Order.ID {
				t.Fatalf("notified %s", got.ID)
			}
		case <-time.After(time.Second):
			t.Fatal("notifier was not called")
		}
		again, err := svc.Confirm(context.Background(), owner, res.Order.ID)
		if err != nil {
			t.Fatal(err)
		}
		if again.Status != domain.OrderStatusPaid || orders.paid != 1 {
			t.Fatalf("paid calls = %d status = %s", orders.paid, again.Status)
		}
	})

	t.Run("cancel releases and other user is forbidden", func(t *testing.T) {
		orders := newMemOrders()
		svc := newSvc(5, orders, nil)
		res, err := svc.Checkout(context.Background(), owner, ship(domain.CheckoutRequest{
			IdempotencyKey: "k6",
			Items:          []domain.CheckoutItem{{ProductID: "p1", Quantity: 1}},
		}))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := svc.GetOrder(context.Background(), other, res.Order.ID); !errors.Is(err, commons.ErrForbidden) {
			t.Fatalf("get error = %v", err)
		}
		if _, err := svc.Cancel(context.Background(), other, res.Order.ID); !errors.Is(err, commons.ErrForbidden) {
			t.Fatalf("cancel error = %v", err)
		}
		cancelled, err := svc.Cancel(context.Background(), owner, res.Order.ID)
		if err != nil {
			t.Fatal(err)
		}
		if cancelled.Status != domain.OrderStatusCancelled || len(orders.released) != 1 {
			t.Fatalf("status %s released %+v", cancelled.Status, orders.released)
		}
		if _, err := svc.GetOrder(context.Background(), admin, res.Order.ID); err != nil {
			t.Fatalf("admin get: %v", err)
		}
	})

	t.Run("stripe confirm stays pending until the payment is paid", func(t *testing.T) {
		orders := newMemOrders()
		svc := NewCheckoutService(
			memProducts{items: map[string]domain.Product{product.ID: product}},
			orders,
			gatePayment{FakeProvider: payment.FakeProvider{FrontendBaseURL: "http://localhost"}, err: commons.WithMessage(commons.ErrValidation, "payment is not complete")},
			nil,
			time.Minute,
			nil,
		)
		res, err := svc.Checkout(context.Background(), owner, ship(domain.CheckoutRequest{
			IdempotencyKey: "k7",
			Items:          []domain.CheckoutItem{{ProductID: "p1", Quantity: 1}},
		}))
		if err != nil {
			t.Fatal(err)
		}
		if res.Order.PaymentProvider != domain.PaymentProviderStripe {
			t.Fatalf("provider = %s", res.Order.PaymentProvider)
		}
		_, err = svc.Confirm(context.Background(), owner, res.Order.ID)
		if !errors.Is(err, commons.ErrValidation) {
			t.Fatalf("error = %v", err)
		}
		if orders.paid != 0 {
			t.Fatalf("paid calls = %d", orders.paid)
		}
	})

	t.Run("stripe refund marks the paid order refunded once", func(t *testing.T) {
		orders := newMemOrders()
		pay := &refundPayment{FakeProvider: payment.FakeProvider{FrontendBaseURL: "http://localhost"}}
		svc := NewCheckoutService(
			memProducts{items: map[string]domain.Product{product.ID: product}},
			orders,
			pay,
			nil,
			time.Minute,
			nil,
		)
		res, err := svc.Checkout(context.Background(), owner, ship(domain.CheckoutRequest{
			IdempotencyKey: "k8",
			Items:          []domain.CheckoutItem{{ProductID: "p1", Quantity: 1}},
		}))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := svc.Confirm(context.Background(), owner, res.Order.ID); err != nil {
			t.Fatal(err)
		}
		refunded, err := svc.Refund(context.Background(), owner, res.Order.ID)
		if err != nil {
			t.Fatal(err)
		}
		if refunded.Status != domain.OrderStatusRefunded || pay.calls != 1 {
			t.Fatalf("status %s calls %d", refunded.Status, pay.calls)
		}
		again, err := svc.Refund(context.Background(), owner, res.Order.ID)
		if err != nil {
			t.Fatal(err)
		}
		if again.Status != domain.OrderStatusRefunded || pay.calls != 1 {
			t.Fatalf("second status %s calls %d", again.Status, pay.calls)
		}
	})
}

type gatePayment struct {
	payment.FakeProvider
	err error
}

func (g gatePayment) Name() domain.PaymentProvider { return domain.PaymentProviderStripe }

func (g gatePayment) Paid(context.Context, domain.Order) error { return g.err }

type refundPayment struct {
	payment.FakeProvider
	calls int
}

func (p *refundPayment) Name() domain.PaymentProvider { return domain.PaymentProviderStripe }

func (p *refundPayment) Paid(context.Context, domain.Order) error { return nil }

func (p *refundPayment) Refund(context.Context, domain.Order) error {
	p.calls++
	return nil
}

func TestListOrdersAndRate(t *testing.T) {
	orders := newMemOrders()
	orders.byID["o1"] = domain.Order{
		ID:     "o1",
		UserID: "u1",
		Status: domain.OrderStatusPaid,
		Items:  []domain.OrderItem{{ProductID: "p1"}},
	}
	svc := NewCheckoutService(
		memProducts{items: map[string]domain.Product{"p1": {ID: "p1", Name: "Lamp"}}},
		orders,
		payment.FakeProvider{FrontendBaseURL: "http://localhost"},
		nil,
		time.Minute,
		nil,
	)
	actor := domain.Actor{UserID: "u1", Email: "ada@example.com", Name: "Ada"}
	ctx := context.Background()

	if _, err := svc.ListOrders(ctx, domain.Actor{}); !errors.Is(err, commons.ErrLoginRequired) {
		t.Fatalf("guest list error = %v", err)
	}
	listed, err := svc.ListOrders(ctx, actor)
	if err != nil || len(listed) != 1 {
		t.Fatalf("list = %+v, %v", listed, err)
	}
	orders.listNil = true
	if got, err := svc.ListOrders(ctx, actor); err != nil || got == nil || len(got) != 0 {
		t.Fatalf("nil list = %#v, %v", got, err)
	}
	orders.listNil = false
	orders.listErr = errors.New("db")
	if _, err := svc.ListOrders(ctx, actor); err == nil {
		t.Fatal("expected list failure")
	}
	orders.listErr = nil

	if _, err := svc.Rate(ctx, actor, "o1", "p1", 0, ""); err == nil {
		t.Fatal("expected rating range failure")
	}
	if _, err := svc.Rate(ctx, actor, "o1", "missing", 4, ""); err == nil {
		t.Fatal("expected missing product failure")
	}
	if _, err := svc.Rate(ctx, actor, "o1", "p1", 4, "javascript:alert(1)"); err == nil {
		t.Fatal("expected comment failure")
	}
	if _, err := svc.Rate(ctx, actor, "o1", "p1", 5, " nice "); err != nil {
		t.Fatal(err)
	}
	again, err := svc.Rate(ctx, actor, "o1", "p1", 5, "again")
	if err != nil || len(again.RatedProductIDs) == 0 {
		t.Fatalf("second rate = %+v, %v", again, err)
	}

	orders.byID["o2"] = domain.Order{
		ID: "o2", UserID: "u1", Status: domain.OrderStatusPending,
		Items: []domain.OrderItem{{ProductID: "p1"}},
	}
	if _, err := svc.Rate(ctx, actor, "o2", "p1", 4, ""); err == nil {
		t.Fatal("expected unpaid rating failure")
	}
}

type gapProducts struct {
	items     map[string]domain.Product
	getErr    error
	reviewErr error
}

func (g gapProducts) Create(context.Context, domain.ProductInput) (domain.Product, error) {
	return domain.Product{}, nil
}
func (g gapProducts) GetByID(context.Context, string) (domain.Product, error) {
	return domain.Product{}, nil
}
func (g gapProducts) Update(context.Context, string, domain.ProductInput) (domain.Product, error) {
	return domain.Product{}, nil
}
func (g gapProducts) Delete(context.Context, string) error { return nil }
func (g gapProducts) List(context.Context, domain.ProductSearchParams) (domain.ProductSearchResult, error) {
	return domain.ProductSearchResult{}, nil
}
func (g gapProducts) Categories(context.Context) ([]string, error) { return nil, nil }
func (g gapProducts) GetByIDs(context.Context, []string) (map[string]domain.Product, error) {
	if g.getErr != nil {
		return nil, g.getErr
	}
	return g.items, nil
}
func (g gapProducts) AddReview(context.Context, string, domain.Review) error { return g.reviewErr }

type gapOrders struct {
	order      domain.Order
	replay     *domain.Order
	findErr    error
	getErr     error
	createErr  error
	sessionErr error
	paidErr    error
	refundErr  error
	cancelErr  error
	ratedErr   error
	releaseErr error
	listErr    error
	listNil    bool
}

func (g gapOrders) FindByIdempotencyKey(context.Context, string) (domain.Order, error) {
	if g.findErr != nil {
		return domain.Order{}, g.findErr
	}
	if g.replay != nil {
		return *g.replay, nil
	}
	return domain.Order{}, commons.ErrNotFound
}
func (g gapOrders) GetByID(context.Context, string) (domain.Order, error) {
	if g.getErr != nil {
		return domain.Order{}, g.getErr
	}
	if g.order.ID == "" {
		return domain.Order{}, commons.ErrNotFound
	}
	return g.order, nil
}
func (g gapOrders) ListByUser(context.Context, string) ([]domain.Order, error) {
	if g.listErr != nil {
		return nil, g.listErr
	}
	if g.listNil {
		return nil, nil
	}
	return []domain.Order{g.order}, nil
}
func (g gapOrders) CreatePendingWithReservation(context.Context, string, domain.PaymentProvider, string, string, []domain.ReservedLine, time.Time, domain.Shipment) (domain.Order, error) {
	if g.createErr != nil {
		return domain.Order{}, g.createErr
	}
	order := g.order
	if order.ID == "" {
		order.ID = "ord"
		order.Status = domain.OrderStatusPending
	}
	return order, nil
}
func (g gapOrders) SetPaymentSession(context.Context, string, string) error { return g.sessionErr }
func (g gapOrders) MarkPaid(context.Context, string) error                  { return g.paidErr }
func (g gapOrders) MarkRefunded(context.Context, string) error              { return g.refundErr }
func (g gapOrders) CancelPaid(context.Context, string) error                { return g.cancelErr }
func (g gapOrders) MarkRated(context.Context, string, string) error         { return g.ratedErr }
func (g gapOrders) ReleaseOrder(context.Context, string, domain.OrderStatus) error {
	return g.releaseErr
}
func (g gapOrders) ListExpiredPendingIDs(context.Context, time.Time) ([]string, error) {
	return nil, nil
}

type gapPay struct {
	name      domain.PaymentProvider
	createErr error
	paidErr   error
	refundErr error
}

func (g gapPay) Name() domain.PaymentProvider {
	if g.name == "" {
		return domain.PaymentProviderFake
	}
	return g.name
}
func (g gapPay) CreateCheckout(context.Context, domain.Order) (domain.CheckoutSession, error) {
	if g.createErr != nil {
		return domain.CheckoutSession{}, g.createErr
	}
	return domain.CheckoutSession{URL: "https://example.test/pay", SessionID: "cs"}, nil
}
func (g gapPay) Paid(context.Context, domain.Order) error { return g.paidErr }
func (g gapPay) Refund(context.Context, domain.Order) error {
	return g.refundErr
}
func (gapPay) Abandon(context.Context, string) {}

type gapNote struct{ called int }

func (n *gapNote) NotifyPaid(context.Context, domain.Order) { n.called++ }

func gapService(products gapProducts, orders gapOrders, pay gapPay, note portNote) *CheckoutService {
	return NewCheckoutService(products, orders, pay, note, time.Minute, nil)
}

type portNote interface {
	NotifyPaid(context.Context, domain.Order)
}

func TestCheckoutRejectedPaths(t *testing.T) {
	ctx := context.Background()
	actor := domain.Actor{UserID: "u1", Email: "ada@example.com", Name: "Ada", Role: domain.UserRoleCustomer}
	other := domain.Order{ID: "old", UserID: "other", Status: domain.OrderStatusPending}
	product := domain.Product{ID: "p1", SKU: "A", Name: "A", Price: 10, Stock: 4, WeightKg: 1}
	req := domain.CheckoutRequest{
		IdempotencyKey: "key",
		Items:          []domain.CheckoutItem{{ProductID: "p1", Quantity: 1}},
		DeliveryDays:   domain.DeliveryStandardDays,
		Address:        domain.Address{Line1: "1 Main", City: "Austin", PostalCode: "78701", Country: "US"},
	}
	products := gapProducts{items: map[string]domain.Product{"p1": product}}

	owned := gapService(products, gapOrders{replay: &other}, gapPay{}, nil)
	if _, err := owned.Checkout(ctx, actor, req); !errors.Is(err, commons.ErrForbidden) {
		t.Fatalf("replay error = %v", err)
	}
	lookup := gapService(products, gapOrders{findErr: errors.New("db")}, gapPay{}, nil)
	if _, err := lookup.Checkout(ctx, actor, req); err == nil {
		t.Fatal("expected idempotency lookup failure")
	}
	missingProducts := gapService(gapProducts{getErr: errors.New("db")}, gapOrders{}, gapPay{}, nil)
	if _, err := missingProducts.Checkout(ctx, actor, req); err == nil {
		t.Fatal("expected product lookup failure")
	}
	badAddress := req
	badAddress.Address = domain.Address{}
	if _, err := gapService(products, gapOrders{}, gapPay{}, nil).Checkout(ctx, actor, badAddress); !errors.Is(err, commons.ErrValidation) {
		t.Fatalf("address error = %v", err)
	}
	badDays := req
	badDays.DeliveryDays = 3
	if _, err := gapService(products, gapOrders{}, gapPay{}, nil).Checkout(ctx, actor, badDays); !errors.Is(err, commons.ErrValidation) {
		t.Fatalf("delivery error = %v", err)
	}
	if _, err := gapService(products, gapOrders{createErr: errors.New("db")}, gapPay{}, nil).Checkout(ctx, actor, req); err == nil {
		t.Fatal("expected reservation failure")
	}
	if _, err := gapService(products, gapOrders{}, gapPay{createErr: errors.New("stripe")}, nil).Checkout(ctx, actor, req); err == nil {
		t.Fatal("expected session failure")
	}
	if _, err := gapService(products, gapOrders{sessionErr: errors.New("db")}, gapPay{}, nil).Checkout(ctx, actor, req); err == nil {
		t.Fatal("expected session store failure")
	}
}

func TestCheckoutOrderActions(t *testing.T) {
	ctx := context.Background()
	actor := domain.Actor{UserID: "u1", Email: "ada@example.com", Name: "Ada", Role: domain.UserRoleCustomer}
	future := time.Now().Add(48 * time.Hour)
	pending := domain.Order{
		ID: "o1", UserID: "u1", Status: domain.OrderStatusPending, ArrivesAt: future,
		Items: []domain.OrderItem{{ProductID: "p1"}},
	}
	paid := pending
	paid.Status = domain.OrderStatusPaid
	paid.PaymentProvider = domain.PaymentProviderStripe
	paid.PaymentSessionID = "cs"

	if _, err := gapService(gapProducts{}, gapOrders{getErr: commons.ErrNotFound}, gapPay{}, nil).Confirm(ctx, actor, "o1"); !errors.Is(err, commons.ErrOrderNotFound) {
		t.Fatalf("missing confirm = %v", err)
	}
	if _, err := gapService(gapProducts{}, gapOrders{getErr: errors.New("db")}, gapPay{}, nil).GetOrder(ctx, actor, "o1"); err == nil {
		t.Fatal("expected lookup failure")
	}
	if _, err := gapService(gapProducts{}, gapOrders{order: domain.Order{ID: "o1", UserID: "other"}}, gapPay{}, nil).GetOrder(ctx, actor, "o1"); !errors.Is(err, commons.ErrForbidden) {
		t.Fatalf("forbidden = %v", err)
	}
	closed := pending
	closed.Status = domain.OrderStatusCancelled
	if _, err := gapService(gapProducts{}, gapOrders{order: closed}, gapPay{}, nil).Confirm(ctx, actor, "o1"); !errors.Is(err, commons.ErrValidation) {
		t.Fatalf("confirm status = %v", err)
	}
	note := &gapNote{}
	stripePending := pending
	stripePending.PaymentProvider = domain.PaymentProviderStripe
	stripePaid := gapService(gapProducts{}, gapOrders{order: stripePending}, gapPay{name: domain.PaymentProviderStripe, paidErr: errors.New("unpaid")}, note)
	if _, err := stripePaid.Confirm(ctx, actor, "o1"); err == nil {
		t.Fatal("expected unpaid confirmation")
	}
	if _, err := gapService(gapProducts{}, gapOrders{order: pending, paidErr: errors.New("db")}, gapPay{}, note).Confirm(ctx, actor, "o1"); err == nil {
		t.Fatal("expected mark paid failure")
	}
	confirmed, err := gapService(gapProducts{}, gapOrders{order: pending}, gapPay{}, note).Confirm(ctx, actor, "o1")
	if err != nil || confirmed.Status != domain.OrderStatusPaid {
		t.Fatalf("confirm = %+v, %v", confirmed, err)
	}

	if _, err := gapService(gapProducts{}, gapOrders{listErr: errors.New("db")}, gapPay{}, nil).ListOrders(ctx, actor); err == nil {
		t.Fatal("expected list failure")
	}
	if listed, err := gapService(gapProducts{}, gapOrders{listNil: true}, gapPay{}, nil).ListOrders(ctx, actor); err != nil || listed == nil {
		t.Fatalf("empty list = %v, %v", listed, err)
	}

	late := pending
	late.ArrivesAt = time.Time{}
	if _, err := gapService(gapProducts{}, gapOrders{order: late}, gapPay{}, nil).Cancel(ctx, actor, "o1"); !errors.Is(err, commons.ErrValidation) {
		t.Fatalf("late cancel = %v", err)
	}
	already := pending
	already.Status = domain.OrderStatusCancelled
	already.ArrivesAt = future
	if _, err := gapService(gapProducts{}, gapOrders{order: already}, gapPay{}, nil).Cancel(ctx, actor, "o1"); err != nil {
		t.Fatal(err)
	}
	if _, err := gapService(gapProducts{}, gapOrders{order: pending, releaseErr: errors.New("db")}, gapPay{}, nil).Cancel(ctx, actor, "o1"); err == nil {
		t.Fatal("expected pending cancel failure")
	}
	if _, err := gapService(gapProducts{}, gapOrders{order: paid}, gapPay{name: domain.PaymentProviderStripe, refundErr: errors.New("no")}, nil).Cancel(ctx, actor, "o1"); err == nil {
		t.Fatal("expected refund-before-cancel failure")
	}
	if _, err := gapService(gapProducts{}, gapOrders{order: paid, cancelErr: errors.New("db")}, gapPay{name: domain.PaymentProviderStripe}, nil).Cancel(ctx, actor, "o1"); err == nil {
		t.Fatal("expected cancel paid failure")
	}
	cancelled, err := gapService(gapProducts{}, gapOrders{order: paid}, gapPay{name: domain.PaymentProviderStripe}, nil).Cancel(ctx, actor, "o1")
	if err != nil || cancelled.Status != domain.OrderStatusCancelled {
		t.Fatalf("cancel = %+v, %v", cancelled, err)
	}

	if _, err := gapService(gapProducts{}, gapOrders{getErr: errors.New("db")}, gapPay{}, nil).Rate(ctx, actor, "o1", "p1", 5, "ok"); err == nil {
		t.Fatal("expected rate lookup failure")
	}
	if _, err := gapService(gapProducts{reviewErr: errors.New("db")}, gapOrders{order: paid}, gapPay{}, nil).Rate(ctx, actor, "o1", "p1", 5, "ok"); err == nil {
		t.Fatal("expected review failure")
	}
	if _, err := gapService(gapProducts{}, gapOrders{order: paid, ratedErr: errors.New("db")}, gapPay{}, nil).Rate(ctx, actor, "o1", "p1", 5, "ok"); err == nil {
		t.Fatal("expected mark rated failure")
	}

	if _, err := gapService(gapProducts{}, gapOrders{getErr: errors.New("db")}, gapPay{}, nil).Refund(ctx, actor, "o1"); err == nil {
		t.Fatal("expected refund lookup failure")
	}
	refunded := paid
	refunded.Status = domain.OrderStatusRefunded
	if _, err := gapService(gapProducts{}, gapOrders{order: refunded}, gapPay{name: domain.PaymentProviderStripe}, nil).Refund(ctx, actor, "o1"); err != nil {
		t.Fatal(err)
	}
	if _, err := gapService(gapProducts{}, gapOrders{order: pending}, gapPay{}, nil).Refund(ctx, actor, "o1"); !errors.Is(err, commons.ErrValidation) {
		t.Fatalf("refund status = %v", err)
	}
	if _, err := gapService(gapProducts{}, gapOrders{order: paid}, gapPay{name: domain.PaymentProviderStripe, refundErr: errors.New("no")}, nil).Refund(ctx, actor, "o1"); err == nil {
		t.Fatal("expected provider refund failure")
	}
	if _, err := gapService(gapProducts{}, gapOrders{order: paid, refundErr: errors.New("db")}, gapPay{name: domain.PaymentProviderStripe}, nil).Refund(ctx, actor, "o1"); err == nil {
		t.Fatal("expected mark refunded failure")
	}

	full := gapService(gapProducts{}, gapOrders{order: pending}, gapPay{}, note)
	full.notifySem = make(chan struct{}, 1)
	full.notifySem <- struct{}{}
	full.enqueuePaid(ctx, pending)
	if note.called == 0 {
		t.Fatal("expected inline notification")
	}
	silent := gapService(gapProducts{}, gapOrders{}, gapPay{}, nil)
	silent.enqueuePaid(ctx, pending)
}
