package usecase

import (
	"context"

	"github.com/dioeng/ecommerce-challenge/internal/domain"
)

type Auth interface {
	Login(ctx context.Context, email, password string) (domain.User, string, error)
	Verify(ctx context.Context, token string) (domain.User, error)
}
