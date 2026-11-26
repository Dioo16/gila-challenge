package repository

import (
	"context"
	"time"

	"github.com/dioeng/ecommerce-challenge/internal/domain"
)

type Order interface {
	FindByIdempotencyKey(ctx context.Context, key string) (domain.Order, error)
	GetByID(ctx context.Context, id string) (domain.Order, error)
	ListByUser(ctx context.Context, userID string) ([]domain.Order, error)
	CreatePendingWithReservation(ctx context.Context, userID string, provider domain.PaymentProvider, email, idempotencyKey string, lines []domain.ReservedLine, expiresAt time.Time, shipment domain.Shipment) (domain.Order, error)
	SetPaymentSession(ctx context.Context, orderID, sessionID string) error
	MarkPaid(ctx context.Context, orderID string) error
	MarkRefunded(ctx context.Context, orderID string) error
	CancelPaid(ctx context.Context, orderID string) error
	MarkRated(ctx context.Context, orderID, productID string) error
	ReleaseOrder(ctx context.Context, orderID string, newStatus domain.OrderStatus) error
	ListExpiredPendingIDs(ctx context.Context, now time.Time) ([]string, error)
}
