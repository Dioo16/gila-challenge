package auth

import (
	"testing"
	"time"

	"github.com/dioeng/ecommerce-challenge/internal/domain"
)

func TestHashAndCheckPassword(t *testing.T) {
	hash, err := HashPassword("Secret123!")
	if err != nil {
		t.Fatal(err)
	}
	if !CheckPassword(hash, "Secret123!") {
		t.Fatal("expected password match")
	}
	if CheckPassword(hash, "wrong") {
		t.Fatal("expected password mismatch")
	}
}

func TestIssueAndParseToken(t *testing.T) {
	svc := NewTokenService("unit-test-secret-key", time.Hour)
	token, err := svc.Issue(domain.User{
		ID:    "u1",
		Email: "a@b.com",
		Role:  domain.UserRoleCustomer,
	})
	if err != nil {
		t.Fatal(err)
	}
	claims, err := svc.Parse(token)
	if err != nil {
		t.Fatal(err)
	}
	if claims.UserID != "u1" || claims.Email != "a@b.com" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}
