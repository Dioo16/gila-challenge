package repository

import (
	"context"

	"github.com/dioeng/ecommerce-challenge/internal/domain"
)

type Product interface {
	Create(ctx context.Context, in domain.ProductInput) (domain.Product, error)
	GetByID(ctx context.Context, id string) (domain.Product, error)
	Update(ctx context.Context, id string, in domain.ProductInput) (domain.Product, error)
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, params domain.ProductSearchParams) (domain.ProductSearchResult, error)
	Categories(ctx context.Context) ([]string, error)
	GetByIDs(ctx context.Context, ids []string) (map[string]domain.Product, error)
	AddReview(ctx context.Context, productID string, review domain.Review) error
}
