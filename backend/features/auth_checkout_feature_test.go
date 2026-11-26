package features_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/cucumber/godog"
	"github.com/dioeng/ecommerce-challenge/internal/auth"
	"github.com/dioeng/ecommerce-challenge/internal/domain"
)

func (a *apiWorld) anAnonymousUserTriesToCheckout() error {
	return a.do(http.MethodPost, "/api/checkout", map[string]any{
		"items":           []any{},
		"idempotency_key": "x",
	}, false)
}

func (a *apiWorld) anAuthenticatedCustomerExists(email string) error {
	hash, err := auth.HashPassword("Password123!")
	if err != nil {
		return err
	}
	user, err := a.users.Create(context.Background(), email, hash, "BDD User", domain.UserRoleCustomer)
	if err != nil {
		return err
	}
	token, err := a.tokens.Issue(user)
	if err != nil {
		return err
	}
	a.token = token
	return nil
}

func (a *apiWorld) theClientVerifiesTheCurrentToken() error {
	return a.do(http.MethodGet, "/api/auth/me", nil, true)
}

func (a *apiWorld) theUserRequestsTheirProfile() error {
	return a.do(http.MethodGet, "/api/auth/me", nil, true)
}

func (a *apiWorld) theResponseEmailShouldBe(email string) error {
	if got, _ := a.body["email"].(string); got != email {
		return fmt.Errorf("expected email %s got %v body=%s", email, a.body["email"], string(a.rawBody))
	}
	return nil
}

func TestAuthCheckoutFeature(t *testing.T) {
	runFeature(t, "auth_checkout.feature", func(ctx *godog.ScenarioContext, w *apiWorld) {
		ctx.Step(`^an anonymous user tries to checkout$`, w.anAnonymousUserTriesToCheckout)
		ctx.Step(`^an authenticated customer exists with email "([^"]*)"$`, w.anAuthenticatedCustomerExists)
		ctx.Step(`^the client verifies the current token$`, w.theClientVerifiesTheCurrentToken)
		ctx.Step(`^the user requests their profile$`, w.theUserRequestsTheirProfile)
		ctx.Step(`^the response email should be "([^"]*)"$`, w.theResponseEmailShouldBe)
	})
}
