package usecase

import (
	"context"

	"github.com/dioeng/ecommerce-challenge/internal/domain"
)

type Checkout interface {
	Checkout(ctx context.Context, actor domain.Actor, req domain.CheckoutRequest) (domain.CheckoutResponse, error)
	Confirm(ctx context.Context, actor domain.Actor, orderID string) (domain.Order, error)
	GetOrder(ctx context.Context, actor domain.Actor, id string) (domain.Order, error)
	ListOrders(ctx context.Context, actor domain.Actor) ([]domain.Order, error)
	Cancel(ctx context.Context, actor domain.Actor, id string) (domain.Order, error)
	Refund(ctx context.Context, actor domain.Actor, id string) (domain.Order, error)
	Rate(ctx context.Context, actor domain.Actor, orderID, productID string, rating int, comment string) (domain.Order, error)
}
