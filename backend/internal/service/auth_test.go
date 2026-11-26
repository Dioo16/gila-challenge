package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dioeng/ecommerce-challenge/internal/auth"
	"github.com/dioeng/ecommerce-challenge/internal/commons"
	"github.com/dioeng/ecommerce-challenge/internal/domain"
	"github.com/golang-jwt/jwt/v5"
)

type stubUsers struct {
	byID    map[string]domain.User
	byEmail map[string]domain.User
}

func (s stubUsers) FindByID(_ context.Context, id string) (domain.User, error) {
	u, ok := s.byID[id]
	if !ok {
		return domain.User{}, commons.ErrNotFound
	}
	return u, nil
}

func (s stubUsers) FindByEmail(_ context.Context, email string) (domain.User, error) {
	u, ok := s.byEmail[email]
	if !ok {
		return domain.User{}, commons.ErrNotFound
	}
	return u, nil
}

func TestAuthVerifyTableDriven(t *testing.T) {
	user := domain.User{
		ID:    "u-1",
		Email: "shopper@example.com",
		Name:  "Shopper",
		Role:  domain.UserRoleCustomer,
	}
	tokens := auth.NewTokenService("unit-test-secret-key", time.Hour)
	validToken, err := tokens.Issue(user)
	if err != nil {
		t.Fatal(err)
	}
	svc := NewAuthService(stubUsers{byID: map[string]domain.User{user.ID: user}}, tokens, nil)

	tests := []struct {
		name    string
		token   string
		wantErr bool
	}{
		{name: "valid token", token: validToken},
		{name: "empty token", token: "", wantErr: true},
		{name: "invalid token", token: "not-a-jwt", wantErr: true},
		{name: "unknown user token", token: mustIssue(t, tokens, domain.User{ID: "missing", Email: "x@y.z", Role: domain.UserRoleCustomer}), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := svc.Verify(context.Background(), tt.token)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.ID != user.ID {
				t.Errorf("ID = %q; want %q", got.ID, user.ID)
			}
		})
	}
}

func TestAuthLoginTableDriven(t *testing.T) {
	hash, err := auth.HashPassword("Password123!")
	if err != nil {
		t.Fatal(err)
	}
	user := domain.User{
		ID:           "u-1",
		Email:        "shopper@example.com",
		PasswordHash: hash,
		Name:         "Shopper",
		Role:         domain.UserRoleCustomer,
	}
	tokens := auth.NewTokenService("unit-test-secret-key", time.Hour)
	svc := NewAuthService(stubUsers{byEmail: map[string]domain.User{user.Email: user}}, tokens, nil)

	tests := []struct {
		name     string
		email    string
		password string
		wantErr  bool
	}{
		{name: "valid credentials", email: user.Email, password: "Password123!"},
		{name: "wrong password", email: user.Email, password: "nope", wantErr: true},
		{name: "unknown email", email: "missing@example.com", password: "Password123!", wantErr: true},
		{name: "empty password", email: user.Email, password: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, token, err := svc.Login(context.Background(), tt.email, tt.password)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.ID != user.ID || token == "" {
				t.Fatalf("user %q token %q", got.ID, token)
			}
		})
	}
}

type stubTokens struct {
	claims auth.Claims
}

func (s stubTokens) Issue(domain.User) (string, error) { return "token", nil }

func (s stubTokens) Parse(string) (auth.Claims, error) { return s.claims, nil }

func TestVerifyFirebaseAccountIsNotStored(t *testing.T) {
	svc := NewAuthService(stubUsers{}, stubTokens{claims: auth.Claims{
		UserID: "firebase-uid",
		Email:  "shopper@example.com",
		Name:   "Shopper",
		Role:   domain.UserRoleCustomer,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: "https://securetoken.google.com/testegila",
		},
	}}, nil)

	got, err := svc.Verify(context.Background(), "firebase-id-token")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "firebase-uid" || got.Email != "shopper@example.com" {
		t.Fatalf("user = %+v", got)
	}
}

func mustIssue(t *testing.T, tokens *auth.TokenService, user domain.User) string {
	t.Helper()
	token, err := tokens.Issue(user)
	if err != nil {
		t.Fatal(err)
	}
	return token
}

type gapUsers struct {
	user     domain.User
	emailErr error
	idErr    error
}

func (g gapUsers) FindByEmail(context.Context, string) (domain.User, error) {
	if g.emailErr != nil {
		return domain.User{}, g.emailErr
	}
	return g.user, nil
}

func (g gapUsers) FindByID(context.Context, string) (domain.User, error) {
	if g.idErr != nil {
		return domain.User{}, g.idErr
	}
	return g.user, nil
}

type gapTokens struct {
	claims   auth.Claims
	issueErr error
	parseErr error
}

func (g gapTokens) Issue(domain.User) (string, error) {
	if g.issueErr != nil {
		return "", g.issueErr
	}
	return "token", nil
}

func (g gapTokens) Parse(string) (auth.Claims, error) {
	if g.parseErr != nil {
		return auth.Claims{}, g.parseErr
	}
	return g.claims, nil
}

func TestAuthLookupAndFirebaseName(t *testing.T) {
	ctx := context.Background()
	hash, err := auth.HashPassword("secret")
	if err != nil {
		t.Fatal(err)
	}
	user := domain.User{ID: "u1", Email: "ada@example.com", PasswordHash: hash, Role: domain.UserRoleCustomer}

	lookup := NewAuthService(gapUsers{emailErr: errors.New("db")}, gapTokens{}, nil)
	if _, _, err := lookup.Login(ctx, "ada@example.com", "secret"); err == nil {
		t.Fatal("expected lookup failure")
	}

	issued := NewAuthService(gapUsers{user: user}, gapTokens{issueErr: errors.New("no")}, nil)
	if _, _, err := issued.Login(ctx, "ada@example.com", "secret"); !errors.Is(err, commons.ErrInternal) {
		t.Fatalf("issue error = %v", err)
	}

	firebase := auth.Claims{
		UserID: "uid",
		Email:  "ada@example.com",
		Role:   domain.UserRoleCustomer,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: "https://securetoken.google.com/demo",
		},
	}
	named := NewAuthService(gapUsers{idErr: commons.ErrNotFound}, gapTokens{claims: firebase}, nil)
	got, err := named.Verify(ctx, "token")
	if err != nil || got.Name != "ada" {
		t.Fatalf("firebase user = %+v, %v", got, err)
	}

	firebase.Email = ""
	guest := NewAuthService(gapUsers{idErr: commons.ErrNotFound}, gapTokens{claims: firebase}, nil)
	got, err = guest.Verify(ctx, "token")
	if err != nil || got.Name != "Guest" {
		t.Fatalf("guest = %+v, %v", got, err)
	}

	down := NewAuthService(gapUsers{idErr: errors.New("db")}, gapTokens{claims: firebase}, nil)
	if _, err := down.Verify(ctx, "token"); err == nil {
		t.Fatal("expected verify lookup failure")
	}
}
