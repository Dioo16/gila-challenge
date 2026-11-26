package service

import (
	"context"

	"github.com/dioeng/ecommerce-challenge/internal/domain"
)

type OrderNotifier interface {
	NotifyPaid(ctx context.Context, order domain.Order)
}
