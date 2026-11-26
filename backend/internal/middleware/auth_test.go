package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dioeng/ecommerce-challenge/internal/auth"
	"github.com/dioeng/ecommerce-challenge/internal/domain"
)

func TestAuthenticateMissingToken(t *testing.T) {
	tokens := auth.NewTokenService("unit-test-secret-key", time.Hour)
	h := Authenticate(tokens)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 got %d", rec.Code)
	}
}

func TestAuthenticateValidToken(t *testing.T) {
	tokens := auth.NewTokenService("unit-test-secret-key", time.Hour)
	token, err := tokens.Issue(domain.User{ID: "u1", Email: "a@b.com", Role: domain.UserRoleCustomer})
	if err != nil {
		t.Fatal(err)
	}
	h := Authenticate(tokens)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, ok := ClaimsFromContext(r.Context())
		if !ok || claims.UserID != "u1" {
			t.Fatalf("claims missing")
		}
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 got %d", rec.Code)
	}
}

func TestRequireAdmin(t *testing.T) {
	next := RequireAdmin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	req := httptest.NewRequest(http.MethodPost, "/api/products", nil)
	req = req.WithContext(ContextWithClaims(req.Context(), auth.Claims{Role: domain.UserRoleCustomer}))
	rec := httptest.NewRecorder()
	next.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 got %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/products", nil)
	req = req.WithContext(ContextWithClaims(req.Context(), auth.Claims{Role: domain.UserRoleAdmin}))
	rec = httptest.NewRecorder()
	next.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 got %d", rec.Code)
	}
}

func TestAuthenticateRejectedToken(t *testing.T) {
	tokens := auth.NewTokenService("unit-test-secret-key", time.Hour)
	h := Authenticate(tokens)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	req := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	req.Header.Set("Authorization", "Bearer nope")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 got %d", rec.Code)
	}
}
