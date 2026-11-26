package service

import (
	"context"

	"github.com/dioeng/ecommerce-challenge/internal/domain"
)

type Payment interface {
	Name() domain.PaymentProvider
	CreateCheckout(ctx context.Context, order domain.Order) (domain.CheckoutSession, error)
	Paid(ctx context.Context, order domain.Order) error
	Refund(ctx context.Context, order domain.Order) error
	Abandon(ctx context.Context, sessionID string)
}
