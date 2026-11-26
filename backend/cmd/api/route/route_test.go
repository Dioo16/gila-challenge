package route

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dioeng/ecommerce-challenge/internal/auth"
	"github.com/dioeng/ecommerce-challenge/internal/handler"
	"github.com/dioeng/ecommerce-challenge/internal/service"
)

func TestNewRouterTableDriven(t *testing.T) {
	tokens := auth.NewTokenService("unit-test-secret-key", time.Hour)
	h := New(Dependencies{
		Log:      slog.New(slog.NewTextHandler(io.Discard, nil)),
		Origin:   "http://localhost",
		Tokens:   tokens,
		Auth:     handler.NewAuthHandler(service.NewAuthService(nil, tokens, nil)),
		Products: handler.NewProductHandler(nil),
		Checkout: handler.NewCheckoutHandler(nil, "fake"),
		Health:   handler.NewHealthHandler(nil),
	})

	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
	}{
		{name: "healthz", method: http.MethodGet, path: "/healthz", wantStatus: http.StatusOK},
		{name: "checkout config", method: http.MethodGet, path: "/api/checkout/config", wantStatus: http.StatusOK},
		{name: "checkout requires auth", method: http.MethodPost, path: "/api/checkout", wantStatus: http.StatusUnauthorized},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tt.wantStatus {
				t.Errorf("%s %s = %d; want %d", tt.method, tt.path, rec.Code, tt.wantStatus)
			}
		})
	}
}
