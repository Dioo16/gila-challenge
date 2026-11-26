package handler

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dioeng/ecommerce-challenge/internal/commons"
	"github.com/dioeng/ecommerce-challenge/internal/domain"
	"github.com/go-chi/chi/v5"
)

func TestQueryInt(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/products?page=3&limit=abc", nil)
	if got := queryInt(req, "page", 1); got != 3 {
		t.Fatalf("page got %d", got)
	}
	if got := queryInt(req, "limit", 20); got != 20 {
		t.Fatalf("limit fallback got %d", got)
	}
	if got := queryInt(req, "missing", 7); got != 7 {
		t.Fatalf("missing fallback got %d", got)
	}
}

type stubCatalog struct {
	err     error
	product domain.Product
}

func (s stubCatalog) Create(context.Context, domain.ProductInput) (domain.Product, error) {
	if s.err != nil {
		return domain.Product{}, s.err
	}
	return s.product, nil
}
func (s stubCatalog) Get(context.Context, string) (domain.Product, error) {
	if s.err != nil {
		return domain.Product{}, s.err
	}
	return s.product, nil
}
func (s stubCatalog) Update(context.Context, string, domain.ProductInput) (domain.Product, error) {
	return s.Get(context.Background(), "")
}
func (s stubCatalog) Delete(context.Context, string) error { return s.err }
func (s stubCatalog) Search(context.Context, domain.ProductSearchParams) (domain.ProductSearchResult, error) {
	if s.err != nil {
		return domain.ProductSearchResult{}, s.err
	}
	return domain.ProductSearchResult{Items: []domain.Product{s.product}}, nil
}
func (s stubCatalog) Categories(context.Context) ([]string, error) {
	if s.err != nil {
		return nil, s.err
	}
	return nil, nil
}

func TestProductHandlerRoutes(t *testing.T) {
	h := NewProductHandler(stubCatalog{product: domain.Product{ID: "p1", Name: "Lamp"}})
	r := chi.NewRouter()
	r.Get("/api/products", h.List)
	r.Get("/api/products/categories", h.Categories)
	r.Post("/api/products", h.Create)
	r.Get("/api/products/{id}", h.Get)
	r.Put("/api/products/{id}", h.Update)
	r.Delete("/api/products/{id}", h.Delete)

	ok := []struct {
		method string
		path   string
		body   string
		want   int
	}{
		{http.MethodGet, "/api/products?q=a&category=b&min_price=no&max_price=2&min_weight=-1&max_weight=3&min_rating=9&in_stock=true&page=2&limit=5", "", http.StatusOK},
		{http.MethodGet, "/api/products/categories", "", http.StatusOK},
		{http.MethodPost, "/api/products", `{"sku":"A","name":"Lamp","price":1,"stock":1}`, http.StatusCreated},
		{http.MethodGet, "/api/products/p1", "", http.StatusOK},
		{http.MethodPut, "/api/products/p1", `{"sku":"A","name":"Lamp","price":1,"stock":1}`, http.StatusOK},
		{http.MethodDelete, "/api/products/p1", "", http.StatusNoContent},
	}
	for _, tt := range ok {
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.path, bytes.NewBufferString(tt.body)))
		if rec.Code != tt.want {
			t.Fatalf("%s %s status %d body %s", tt.method, tt.path, rec.Code, rec.Body.String())
		}
	}

	bad := NewProductHandler(stubCatalog{err: commons.ErrNotFound})
	r.Post("/broken", bad.Create)
	r.Get("/broken/{id}", bad.Get)
	r.Put("/broken/{id}", bad.Update)
	r.Delete("/broken/{id}", bad.Delete)
	r.Get("/broken-list", bad.List)
	r.Get("/broken-cats", bad.Categories)
	for _, path := range []string{"/broken", "/broken/p1", "/broken-list", "/broken-cats"} {
		method := http.MethodGet
		body := ""
		if path == "/broken" {
			method = http.MethodPost
			body = `{"sku":"A"}`
		}
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(method, path, bytes.NewBufferString(body)))
		if rec.Code == http.StatusOK || rec.Code == http.StatusCreated {
			t.Fatalf("%s returned %d", path, rec.Code)
		}
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/broken/p1", bytes.NewBufferString(`{"sku":"A"}`)))
	if rec.Code == http.StatusOK {
		t.Fatal("expected update failure")
	}
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/products", bytes.NewBufferString(`{`)))
	if rec.Code == http.StatusCreated {
		t.Fatal("expected bad json")
	}

	conflict := NewProductHandler(stubCatalog{err: commons.ErrConflict})
	r.Post("/conflict", conflict.Create)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/conflict", bytes.NewBufferString(`{"sku":"A"}`)))
	if rec.Code != http.StatusConflict && rec.Code != http.StatusBadRequest {
		t.Fatalf("conflict status %d", rec.Code)
	}
	other := NewProductHandler(stubCatalog{err: errors.New("db")})
	r.Get("/other/{id}", other.Get)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/other/p1", nil))
	if rec.Code < 400 {
		t.Fatalf("other status %d", rec.Code)
	}
}

func TestProductHandlerUpdateAndDeleteErrors(t *testing.T) {
	products := NewProductHandler(stubCatalog{product: domain.Product{ID: "p1"}})
	router := chi.NewRouter()
	router.Get("/api/products", products.List)
	router.Put("/api/products/{id}", products.Update)
	router.Delete("/api/products/{id}", products.Delete)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/products?min_price=1&min_weight=0.5&min_rating=4", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("list status %d", rec.Code)
	}
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/api/products/p1", bytes.NewBufferString(`{`)))
	if rec.Code < 400 {
		t.Fatal("expected bad update json")
	}

	missing := NewProductHandler(stubCatalog{err: commons.ErrNotFound})
	router.Put("/missing/{id}", missing.Update)
	router.Delete("/missing/{id}", missing.Delete)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/missing/p1", nil))
	if rec.Code == http.StatusNoContent {
		t.Fatal("expected missing delete")
	}
	conflict := NewProductHandler(stubCatalog{err: commons.ErrConflict})
	router.Put("/conflict/{id}", conflict.Update)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/conflict/p1", bytes.NewBufferString(`{"sku":"A","name":"A","price":1,"stock":1}`)))
	if rec.Code < 400 {
		t.Fatal("expected update conflict")
	}
	other := NewProductHandler(stubCatalog{err: errors.New("db")})
	router.Put("/other/{id}", other.Update)
	router.Delete("/other/{id}", other.Delete)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPut, "/other/p1", bytes.NewBufferString(`{"sku":"A","name":"A","price":1,"stock":1}`)))
	if rec.Code < 400 {
		t.Fatal("expected update failure")
	}
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/other/p1", nil))
	if rec.Code < 400 {
		t.Fatal("expected delete failure")
	}
}
