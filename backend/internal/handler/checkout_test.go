package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/dioeng/ecommerce-challenge/internal/auth"
	"github.com/dioeng/ecommerce-challenge/internal/commons"
	"github.com/dioeng/ecommerce-challenge/internal/domain"
	"github.com/dioeng/ecommerce-challenge/internal/middleware"
	"github.com/go-chi/chi/v5"
)

func TestCheckoutHandlerConfig(t *testing.T) {
	h := NewCheckoutHandler(nil, "fake")
	req := httptest.NewRequest(http.MethodGet, "/api/checkout/config", nil)
	rec := httptest.NewRecorder()
	h.Config(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 got %d", rec.Code)
	}
	if !bytes.Contains(rec.Body.Bytes(), []byte(`"provider":"fake"`)) {
		t.Fatalf("unexpected body %s", rec.Body.String())
	}
}

func TestCheckoutHandlerRequiresAuth(t *testing.T) {
	h := NewCheckoutHandler(nil, "fake")
	req := httptest.NewRequest(http.MethodPost, "/api/checkout", bytes.NewBufferString(`{}`))
	rec := httptest.NewRecorder()
	h.Checkout(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 got %d", rec.Code)
	}
	var body commons.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Error.Code != commons.CodeLoginRequired {
		t.Fatalf("code = %s; want %s", body.Error.Code, commons.CodeLoginRequired)
	}
}

type stubCheckout struct {
	err   error
	order domain.Order
}

func (s stubCheckout) Checkout(context.Context, domain.Actor, domain.CheckoutRequest) (domain.CheckoutResponse, error) {
	if s.err != nil {
		return domain.CheckoutResponse{}, s.err
	}
	return domain.CheckoutResponse{Order: s.order, Provider: "fake"}, nil
}
func (s stubCheckout) Confirm(context.Context, domain.Actor, string) (domain.Order, error) {
	return s.one()
}
func (s stubCheckout) GetOrder(context.Context, domain.Actor, string) (domain.Order, error) {
	return s.one()
}
func (s stubCheckout) ListOrders(context.Context, domain.Actor) ([]domain.Order, error) {
	if s.err != nil {
		return nil, s.err
	}
	return []domain.Order{s.order}, nil
}
func (s stubCheckout) Cancel(context.Context, domain.Actor, string) (domain.Order, error) {
	return s.one()
}
func (s stubCheckout) Refund(context.Context, domain.Actor, string) (domain.Order, error) {
	return s.one()
}
func (s stubCheckout) Rate(context.Context, domain.Actor, string, string, int, string) (domain.Order, error) {
	return s.one()
}
func (s stubCheckout) one() (domain.Order, error) {
	if s.err != nil {
		return domain.Order{}, s.err
	}
	return s.order, nil
}

func authed(req *http.Request) *http.Request {
	return req.WithContext(middleware.ContextWithClaims(req.Context(), auth.Claims{UserID: "u1", Email: "a@b.c"}))
}

func TestCheckoutHandlerAuthenticated(t *testing.T) {
	h := NewCheckoutHandler(stubCheckout{order: domain.Order{ID: "o1"}}, "fake")
	r := chi.NewRouter()
	r.Post("/api/checkout", h.Checkout)
	r.Post("/api/orders/{id}/confirm", h.Confirm)
	r.Post("/api/orders/{id}/refund", h.Refund)
	r.Post("/api/orders/{id}/cancel", h.Cancel)
	r.Post("/api/orders/{id}/rate", h.Rate)
	r.Get("/api/orders", h.ListOrders)
	r.Get("/api/orders/{id}", h.GetOrder)

	cases := []struct {
		method string
		path   string
		body   string
		origin string
	}{
		{http.MethodPost, "/api/checkout", `{"idempotency_key":"k"}`, "http://localhost:5173"},
		{http.MethodPost, "/api/checkout", `{}`, "http://127.0.0.1:5174"},
		{http.MethodPost, "/api/checkout", `{}`, "https://localhost:5173"},
		{http.MethodPost, "/api/checkout", `{}`, "http://example.com:5173"},
		{http.MethodPost, "/api/checkout", `{}`, "http://localhost:9999"},
		{http.MethodPost, "/api/orders/o1/confirm", ``, ""},
		{http.MethodPost, "/api/orders/o1/refund", ``, ""},
		{http.MethodPost, "/api/orders/o1/cancel", ``, ""},
		{http.MethodPost, "/api/orders/o1/rate", `{"product_id":"p1","rating":5,"comment":"Nice"}`, ""},
		{http.MethodGet, "/api/orders", ``, ""},
		{http.MethodGet, "/api/orders/o1", ``, ""},
	}
	for _, tt := range cases {
		req := authed(httptest.NewRequest(tt.method, tt.path, bytes.NewBufferString(tt.body)))
		if tt.origin != "" {
			req.Header.Set("Origin", tt.origin)
		}
		if tt.path == "/api/checkout" && tt.body == `{}` {
			req.Header.Set(commons.HeaderIdempotencyKey, "from-header")
		}
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s %s status %d body %s", tt.method, tt.path, rec.Code, rec.Body.String())
		}
	}

	for _, path := range []string{"/api/orders", "/api/orders/o1/confirm"} {
		method := http.MethodGet
		if path != "/api/orders" {
			method = http.MethodPost
		}
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("guest %s status %d", path, rec.Code)
		}
	}

	missing := NewCheckoutHandler(stubCheckout{err: commons.ErrNotFound}, "fake")
	r.Post("/missing", missing.Checkout)
	req := authed(httptest.NewRequest(http.MethodPost, "/missing", bytes.NewBufferString(`{"idempotency_key":"k"}`)))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code < 400 {
		t.Fatalf("not found status %d", rec.Code)
	}
	failed := NewCheckoutHandler(stubCheckout{err: errors.New("db")}, "fake")
	r.Post("/failed", failed.Checkout)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, authed(httptest.NewRequest(http.MethodPost, "/failed", bytes.NewBufferString(`{"idempotency_key":"k"}`))))
	if rec.Code < 400 {
		t.Fatal("expected checkout failure")
	}
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, authed(httptest.NewRequest(http.MethodPost, "/api/orders/o1/rate", bytes.NewBufferString(`{`))))
	if rec.Code < 400 {
		t.Fatal("expected bad rate json")
	}
}

func TestCheckoutHandlerGuestAndServiceErrors(t *testing.T) {
	guest := NewCheckoutHandler(stubCheckout{}, "fake")
	failed := NewCheckoutHandler(stubCheckout{err: errors.New("db")}, "fake")
	routes := chi.NewRouter()
	routes.Post("/api/orders", guest.Checkout)
	routes.Post("/api/orders/{id}/confirm", guest.Confirm)
	routes.Post("/api/orders/{id}/refund", guest.Refund)
	routes.Post("/api/orders/{id}/rate", guest.Rate)
	routes.Get("/api/orders", guest.ListOrders)
	routes.Get("/api/orders/{id}", guest.GetOrder)
	routes.Post("/api/orders/{id}/cancel", guest.Cancel)
	routes.Post("/failed/{id}/confirm", failed.Confirm)
	routes.Post("/failed/{id}/refund", failed.Refund)
	routes.Post("/failed/{id}/rate", failed.Rate)
	routes.Get("/failed", failed.ListOrders)
	routes.Get("/failed/{id}", failed.GetOrder)
	routes.Post("/failed/{id}/cancel", failed.Cancel)
	for _, path := range []string{
		"/api/orders",
		"/api/orders/o1/confirm",
		"/api/orders/o1/refund",
		"/api/orders/o1/rate",
		"/api/orders/o1",
		"/api/orders/o1/cancel",
	} {
		method := http.MethodPost
		if path == "/api/orders" || path == "/api/orders/o1" {
			method = http.MethodGet
		}
		rec := httptest.NewRecorder()
		routes.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s status %d", path, rec.Code)
		}
	}
	for _, call := range []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/failed/o1/confirm"},
		{http.MethodPost, "/failed/o1/refund"},
		{http.MethodPost, "/failed/o1/rate"},
		{http.MethodGet, "/failed"},
		{http.MethodGet, "/failed/o1"},
		{http.MethodPost, "/failed/o1/cancel"},
	} {
		body := ""
		if call.path == "/failed/o1/rate" {
			body = `{"product_id":"p1","rating":5}`
		}
		rec := httptest.NewRecorder()
		routes.ServeHTTP(rec, authed(httptest.NewRequest(call.method, call.path, bytes.NewBufferString(body))))
		if rec.Code < 400 {
			t.Fatalf("%s status %d", call.path, rec.Code)
		}
	}
	rec := httptest.NewRecorder()
	routes.ServeHTTP(rec, authed(httptest.NewRequest(http.MethodPost, "/api/orders", bytes.NewBufferString(`{`))))
	if rec.Code < 400 {
		t.Fatal("expected bad checkout json")
	}
}
