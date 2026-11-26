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

func (a *apiWorld) aProductExists(sku, name string) error {
	_, err := a.products.Create(context.Background(), domain.ProductInput{
		SKU: sku, Name: name, Description: "bdd", Category: "Tools", Price: 9.99, Stock: 5, WeightKg: 0.2,
	})
	return err
}

func (a *apiWorld) theClientListsProducts() error {
	return a.do(http.MethodGet, "/api/products?limit=50", nil, false)
}

func (a *apiWorld) theProductListShouldIncludeSKU(sku string) error {
	items, _ := a.body["items"].([]any)
	for _, item := range items {
		m, _ := item.(map[string]any)
		if m["sku"] == sku {
			return nil
		}
	}
	return fmt.Errorf("sku %s not found in %s", sku, string(a.rawBody))
}

func (a *apiWorld) authenticatedUserTriesToCreateProduct(sku string) error {
	return a.do(http.MethodPost, "/api/products", map[string]any{
		"sku": sku, "name": "Nope", "description": "x", "category": "Tools", "price": 1, "stock": 1, "weight_kg": 0.1,
	}, true)
}

func (a *apiWorld) anAuthenticatedAdminExists(email, password string) error {
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	user, err := a.users.Create(context.Background(), email, hash, "BDD Admin", domain.UserRoleAdmin)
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

func (a *apiWorld) theAdminCreatesAProduct(sku, name string) error {
	return a.do(http.MethodPost, "/api/products", map[string]any{
		"sku": sku, "name": name, "description": "admin", "category": "Tools", "price": 12.5, "stock": 3, "weight_kg": 0.4,
	}, true)
}

func TestProductsFeature(t *testing.T) {
	runFeature(t, "products.feature", func(ctx *godog.ScenarioContext, w *apiWorld) {
		ctx.Step(`^a product exists with sku "([^"]*)" and name "([^"]*)"$`, w.aProductExists)
		ctx.Step(`^the client lists products$`, w.theClientListsProducts)
		ctx.Step(`^the product list should include sku "([^"]*)"$`, w.theProductListShouldIncludeSKU)
		ctx.Step(`^an authenticated customer exists with email "([^"]*)"$`, w.anAuthenticatedCustomerExists)
		ctx.Step(`^the authenticated user tries to create a product with sku "([^"]*)"$`, w.authenticatedUserTriesToCreateProduct)
		ctx.Step(`^an authenticated admin exists with email "([^"]*)" and password "([^"]*)"$`, w.anAuthenticatedAdminExists)
		ctx.Step(`^the admin creates a product with sku "([^"]*)" and name "([^"]*)"$`, w.theAdminCreatesAProduct)
	})
}
