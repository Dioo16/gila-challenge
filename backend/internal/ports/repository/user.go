package repository

import (
	"context"

	"github.com/dioeng/ecommerce-challenge/internal/domain"
)

type User interface {
	FindByID(ctx context.Context, id string) (domain.User, error)
	FindByEmail(ctx context.Context, email string) (domain.User, error)
}
