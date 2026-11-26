package usecase

import (
	"context"

	"github.com/dioeng/ecommerce-challenge/internal/domain"
)

type Product interface {
	Create(ctx context.Context, in domain.ProductInput) (domain.Product, error)
	Get(ctx context.Context, id string) (domain.Product, error)
	Update(ctx context.Context, id string, in domain.ProductInput) (domain.Product, error)
	Delete(ctx context.Context, id string) error
	Search(ctx context.Context, params domain.ProductSearchParams) (domain.ProductSearchResult, error)
	Categories(ctx context.Context) ([]string, error)
}
