package service

import (
	"context"
	"errors"
	"testing"

	"github.com/dioeng/ecommerce-challenge/internal/commons"
	"github.com/dioeng/ecommerce-challenge/internal/domain"
)

type fakeProducts struct {
	created domain.ProductInput
	err     error
}

func (f *fakeProducts) Create(_ context.Context, in domain.ProductInput) (domain.Product, error) {
	if f.err != nil {
		return domain.Product{}, f.err
	}
	f.created = in
	return domain.Product{ID: "p1", SKU: in.SKU, Name: in.Name, Category: in.Category}, nil
}
func (f *fakeProducts) GetByID(context.Context, string) (domain.Product, error) {
	return domain.Product{}, commons.ErrNotFound
}
func (f *fakeProducts) Update(_ context.Context, id string, in domain.ProductInput) (domain.Product, error) {
	if f.err != nil {
		return domain.Product{}, f.err
	}
	return domain.Product{ID: id, SKU: in.SKU, Name: in.Name}, nil
}
func (f *fakeProducts) Delete(context.Context, string) error { return f.err }
func (f *fakeProducts) List(context.Context, domain.ProductSearchParams) (domain.ProductSearchResult, error) {
	if f.err != nil {
		return domain.ProductSearchResult{}, f.err
	}
	return domain.ProductSearchResult{Items: []domain.Product{{ID: "p1"}}}, nil
}
func (f *fakeProducts) Categories(context.Context) ([]string, error) {
	if f.err != nil {
		return nil, f.err
	}
	return []string{"Home"}, nil
}
func (f *fakeProducts) GetByIDs(context.Context, []string) (map[string]domain.Product, error) {
	return nil, nil
}
func (f *fakeProducts) AddReview(context.Context, string, domain.Review) error { return nil }

func TestProductServiceCreateTableDriven(t *testing.T) {
	tests := []struct {
		name     string
		in       domain.ProductInput
		wantErr  error
		wantName string
	}{
		{
			name:     "strips markup before persist",
			in:       domain.ProductInput{SKU: "SKU-1", Name: "<b>Shoes</b>", Price: 10, Stock: 1},
			wantName: "Shoes",
		},
		{
			name:    "missing sku",
			in:      domain.ProductInput{Name: "Name", Price: 1, Stock: 1},
			wantErr: commons.ErrSKURequired,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeProducts{}
			svc := NewProductService(repo, nil)
			got, err := svc.Create(context.Background(), tt.in)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("error = %v; want %v", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Name != tt.wantName || repo.created.Name != tt.wantName {
				t.Fatalf("name = %q stored %q; want %q", got.Name, repo.created.Name, tt.wantName)
			}
		})
	}
}

func TestProductServiceRemainingMethods(t *testing.T) {
	ctx := context.Background()
	repo := &fakeProducts{}
	svc := NewProductService(repo, nil)
	if _, err := svc.Get(ctx, "missing"); !errors.Is(err, commons.ErrNotFound) {
		t.Fatalf("get error = %v", err)
	}
	updated, err := svc.Update(ctx, "p1", domain.ProductInput{SKU: "SKU-1", Name: "Lamp", Price: 1, Stock: 1})
	if err != nil || updated.ID != "p1" {
		t.Fatalf("update = %+v, %v", updated, err)
	}
	if err := svc.Delete(ctx, "p1"); err != nil {
		t.Fatal(err)
	}
	found, err := svc.Search(ctx, domain.ProductSearchParams{})
	if err != nil || len(found.Items) != 1 {
		t.Fatalf("search = %+v, %v", found, err)
	}
	cats, err := svc.Categories(ctx)
	if err != nil || len(cats) != 1 {
		t.Fatalf("categories = %v, %v", cats, err)
	}

	repo.err = errors.New("db down")
	if _, err := svc.Create(ctx, domain.ProductInput{SKU: "SKU-1", Name: "Lamp", Price: 1, Stock: 1}); err == nil {
		t.Fatal("expected create failure")
	}
	if _, err := svc.Update(ctx, "p1", domain.ProductInput{SKU: "SKU-1", Name: "Lamp", Price: 1, Stock: 1}); err == nil {
		t.Fatal("expected update failure")
	}
	if err := svc.Delete(ctx, "p1"); err == nil {
		t.Fatal("expected delete failure")
	}

	cases := []error{
		domain.ErrNameRequired,
		domain.ErrSKUUnsafe,
		domain.ErrPriceInvalid,
		domain.ErrStockInvalid,
		domain.ErrWeightInvalid,
		errors.New("other"),
	}
	for _, cause := range cases {
		if mapProductError(cause) == nil {
			t.Fatalf("mapped %v to nil", cause)
		}
	}
	if _, err := svc.Update(ctx, "p1", domain.ProductInput{}); err == nil {
		t.Fatal("expected invalid product")
	}
}
