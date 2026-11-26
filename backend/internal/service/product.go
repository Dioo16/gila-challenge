package service

import (
	"context"
	"errors"
	"log/slog"

	"github.com/dioeng/ecommerce-challenge/internal/commons"
	"github.com/dioeng/ecommerce-challenge/internal/domain"
	portsrepo "github.com/dioeng/ecommerce-challenge/internal/ports/repository"
)

type ProductService struct {
	repo portsrepo.Product
	log  *slog.Logger
}

func NewProductService(repo portsrepo.Product, log *slog.Logger) *ProductService {
	return &ProductService{repo: repo, log: log}
}

func (s *ProductService) Create(ctx context.Context, in domain.ProductInput) (domain.Product, error) {
	normalized, err := domain.SanitizeProduct(in)
	if err != nil {
		err = mapProductError(err)
		commons.Warn(s.log, ctx, commons.LogEventProductRejected, err, commons.LogAttrSKU, in.SKU)
		return domain.Product{}, err
	}
	created, err := s.repo.Create(ctx, normalized)
	if err != nil {
		commons.Error(s.log, ctx, commons.LogEventProductRejected, err, commons.LogAttrSKU, normalized.SKU)
		return domain.Product{}, err
	}
	commons.Info(s.log, ctx, commons.LogEventProductCreated, commons.LogAttrProductID, created.ID, commons.LogAttrSKU, created.SKU)
	return created, nil
}

func (s *ProductService) Get(ctx context.Context, id string) (domain.Product, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *ProductService) Update(ctx context.Context, id string, in domain.ProductInput) (domain.Product, error) {
	normalized, err := domain.SanitizeProduct(in)
	if err != nil {
		err = mapProductError(err)
		commons.Warn(s.log, ctx, commons.LogEventProductRejected, err, commons.LogAttrProductID, id, commons.LogAttrSKU, in.SKU)
		return domain.Product{}, err
	}
	updated, err := s.repo.Update(ctx, id, normalized)
	if err != nil {
		commons.Error(s.log, ctx, commons.LogEventProductRejected, err, commons.LogAttrProductID, id, commons.LogAttrSKU, normalized.SKU)
		return domain.Product{}, err
	}
	commons.Info(s.log, ctx, commons.LogEventProductUpdated, commons.LogAttrProductID, updated.ID, commons.LogAttrSKU, updated.SKU)
	return updated, nil
}

func (s *ProductService) Delete(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		commons.Error(s.log, ctx, commons.LogEventProductRejected, err, commons.LogAttrProductID, id)
		return err
	}
	commons.Info(s.log, ctx, commons.LogEventProductDeleted, commons.LogAttrProductID, id)
	return nil
}

func (s *ProductService) Search(ctx context.Context, params domain.ProductSearchParams) (domain.ProductSearchResult, error) {
	return s.repo.List(ctx, params)
}

func (s *ProductService) Categories(ctx context.Context) ([]string, error) {
	return s.repo.Categories(ctx)
}

func mapProductError(err error) error {
	switch {
	case errors.Is(err, domain.ErrSKURequired):
		return commons.ErrSKURequired
	case errors.Is(err, domain.ErrNameRequired):
		return commons.ErrNameRequired
	case errors.Is(err, domain.ErrSKUUnsafe):
		return commons.ErrSKUUnsafe
	case errors.Is(err, domain.ErrPriceInvalid):
		return commons.ErrPriceInvalid
	case errors.Is(err, domain.ErrStockInvalid):
		return commons.ErrStockInvalid
	case errors.Is(err, domain.ErrWeightInvalid):
		return commons.ErrWeightInvalid
	default:
		return err
	}
}
