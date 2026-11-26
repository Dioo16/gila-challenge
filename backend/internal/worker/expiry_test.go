package worker

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/dioeng/ecommerce-challenge/internal/commons"
	"github.com/dioeng/ecommerce-challenge/internal/domain"
)

type stubOrders struct {
	ids        []string
	released   []string
	listErr    error
	releaseErr error
	mu         sync.Mutex
}

func (s *stubOrders) FindByIdempotencyKey(context.Context, string) (domain.Order, error) {
	return domain.Order{}, commons.ErrNotFound
}
func (s *stubOrders) GetByID(context.Context, string) (domain.Order, error) {
	return domain.Order{}, commons.ErrNotFound
}
func (s *stubOrders) CreatePendingWithReservation(context.Context, string, domain.PaymentProvider, string, string, []domain.ReservedLine, time.Time, domain.Shipment) (domain.Order, error) {
	return domain.Order{}, nil
}
func (s *stubOrders) SetPaymentSession(context.Context, string, string) error { return nil }
func (s *stubOrders) MarkPaid(context.Context, string) error                  { return nil }
func (s *stubOrders) MarkRefunded(context.Context, string) error              { return nil }
func (s *stubOrders) CancelPaid(context.Context, string) error                { return nil }
func (s *stubOrders) MarkRated(context.Context, string, string) error         { return nil }
func (s *stubOrders) ReleaseOrder(_ context.Context, orderID string, _ domain.OrderStatus) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.released = append(s.released, orderID)
	return s.releaseErr
}
func (s *stubOrders) ListExpiredPendingIDs(context.Context, time.Time) ([]string, error) {
	if s.listErr != nil {
		return nil, s.listErr
	}
	return s.ids, nil
}
func (s *stubOrders) ListByUser(context.Context, string) ([]domain.Order, error) {
	return nil, nil
}

func TestExpiryWorkerRunOnceTableDriven(t *testing.T) {
	tests := []struct {
		name string
		ids  []string
		want int
	}{
		{name: "no expired", ids: nil, want: 0},
		{name: "multiple expired", ids: []string{"o1", "o2", "o3"}, want: 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			orders := &stubOrders{ids: tt.ids}
			w := ExpiryWorker{
				Orders:  orders,
				Log:     slog.New(slog.NewTextHandler(io.Discard, nil)),
				Workers: 2,
			}
			got, err := w.RunOnce(context.Background())
			if err != nil {
				t.Fatalf("RunOnce() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("RunOnce() = %d; want %d", got, tt.want)
			}
		})
	}
}

func TestExpiryWorkerStartStops(t *testing.T) {
	orders := &stubOrders{ids: []string{"o1"}}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	w := ExpiryWorker{Orders: orders, Log: log, Workers: 0}
	if n, err := w.RunOnce(context.Background()); err != nil || n != 1 {
		t.Fatalf("RunOnce() = %d, %v", n, err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	w.Start(ctx, time.Millisecond)
	time.Sleep(30 * time.Millisecond)
	cancel()

	orders.listErr = errors.New("list failed")
	ctx, cancel = context.WithCancel(context.Background())
	w.Start(ctx, time.Millisecond)
	time.Sleep(30 * time.Millisecond)
	cancel()
}

func TestExpiryReleaseErrorAndSilentNotifier(t *testing.T) {
	orders := &stubOrders{ids: []string{"o1"}, releaseErr: errors.New("no")}
	w := ExpiryWorker{Orders: orders, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	if _, err := w.RunOnce(context.Background()); err == nil {
		t.Fatal("expected release error")
	}
	w.Log = nil
	if _, err := w.RunOnce(context.Background()); err == nil {
		t.Fatal("expected release error without a log")
	}
	LogNotifier{}.NotifyPaid(context.Background(), domain.Order{ID: "o1"})
}
