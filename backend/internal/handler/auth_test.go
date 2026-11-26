package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dioeng/ecommerce-challenge/internal/auth"
	"github.com/dioeng/ecommerce-challenge/internal/commons"
	"github.com/dioeng/ecommerce-challenge/internal/domain"
	"github.com/dioeng/ecommerce-challenge/internal/service"
)

type stubUsers struct {
	byID map[string]domain.User
}

func (s stubUsers) FindByID(_ context.Context, id string) (domain.User, error) {
	u, ok := s.byID[id]
	if !ok {
		return domain.User{}, commons.ErrNotFound
	}
	return u, nil
}

func (s stubUsers) FindByEmail(context.Context, string) (domain.User, error) {
	return domain.User{}, commons.ErrNotFound
}

func TestAuthHandlerMeTableDriven(t *testing.T) {
	user := domain.User{ID: "u-1", Email: "a@b.c", Name: "A", Role: domain.UserRoleCustomer}
	tokens := auth.NewTokenService("unit-test-secret-key", time.Hour)
	valid, err := tokens.Issue(user)
	if err != nil {
		t.Fatal(err)
	}
	h := NewAuthHandler(service.NewAuthService(stubUsers{byID: map[string]domain.User{user.ID: user}}, tokens, nil))

	tests := []struct {
		name       string
		authHeader string
		wantStatus int
		wantCode   string
	}{
		{name: "missing bearer", wantStatus: http.StatusUnauthorized, wantCode: commons.CodeMissingBearer},
		{name: "invalid token", authHeader: "Bearer nope", wantStatus: http.StatusUnauthorized, wantCode: commons.CodeInvalidToken},
		{name: "valid token", authHeader: "Bearer " + valid, wantStatus: http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
			if tt.authHeader != "" {
				req.Header.Set("Authorization", tt.authHeader)
			}
			rec := httptest.NewRecorder()
			h.Me(rec, req)
			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d; want %d body=%s", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if tt.wantCode == "" {
				return
			}
			var body commons.ErrorResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body.Error.Code != tt.wantCode {
				t.Errorf("code = %s; want %s", body.Error.Code, tt.wantCode)
			}
		})
	}
}

type stubLogin struct {
	err error
}

func (s stubLogin) Login(context.Context, string, string) (domain.User, string, error) {
	if s.err != nil {
		return domain.User{}, "", s.err
	}
	return domain.User{ID: "u1", Email: "a@b.c"}, "token", nil
}
func (s stubLogin) Verify(context.Context, string) (domain.User, error) {
	return domain.User{}, commons.ErrUnauthorized
}

func TestAuthHandlerLogin(t *testing.T) {
	h := NewAuthHandler(stubLogin{})
	rec := httptest.NewRecorder()
	h.Login(rec, httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(`{"email":"a@b.c","password":"secret"}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("login status %d body %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.Login(rec, httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(`{`)))
	if rec.Code < 400 {
		t.Fatal("expected bad login json")
	}
	h = NewAuthHandler(stubLogin{err: commons.ErrUnauthorized})
	rec = httptest.NewRecorder()
	h.Login(rec, httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(`{"email":"a@b.c","password":"nope"}`)))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("rejected login status %d", rec.Code)
	}
}
