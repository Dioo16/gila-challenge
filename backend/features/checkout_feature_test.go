package features_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/cucumber/godog"
	"github.com/dioeng/ecommerce-challenge/internal/domain"
)

func (a *apiWorld) aCheckoutProductExists() error {
	product, err := a.products.Create(context.Background(), domain.ProductInput{
		SKU: "CHK-001", Name: "Checkout Item", Description: "bdd", Category: "Tools", Price: 12, Stock: 5, WeightKg: 0.2,
	})
	if err != nil {
		return err
	}
	a.productID = product.ID
	return nil
}

func (a *apiWorld) theCustomerChecksOutTheProduct() error {
	err := a.do(http.MethodPost, "/api/checkout", map[string]any{
		"items":           []any{map[string]any{"product_id": a.productID, "quantity": 1}},
		"idempotency_key": "bdd-" + a.productID,
		"customer_email":  "spoof@example.com",
		"delivery_days":   5,
		"address": map[string]any{
			"line1": "1 Main St", "city": "Austin", "region": "TX", "postal_code": "78701", "country": "US",
		},
	}, true)
	if err != nil {
		return err
	}
	if order, ok := a.body["order"].(map[string]any); ok {
		if id, _ := order["id"].(string); id != "" {
			a.orderID = id
		}
	}
	return nil
}

func (a *apiWorld) theCustomerConfirmsTheOrder() error {
	return a.do(http.MethodPost, "/api/orders/"+a.orderID+"/confirm", nil, true)
}

func (a *apiWorld) anotherCustomerCancelsTheOrder(email string) error {
	if err := a.anAuthenticatedCustomerExists(email); err != nil {
		return err
	}
	return a.do(http.MethodPost, "/api/orders/"+a.orderID+"/cancel", nil, true)
}

func (a *apiWorld) theOrderStatusShouldBe(status string) error {
	if order, ok := a.body["order"].(map[string]any); ok {
		if order["status"] == status {
			return nil
		}
		return fmt.Errorf("order status = %v; want %s body=%s", order["status"], status, string(a.rawBody))
	}
	if a.body["status"] == status {
		return nil
	}
	return fmt.Errorf("status = %v; want %s body=%s", a.body["status"], status, string(a.rawBody))
}

func (a *apiWorld) theOrderEmailShouldBe(email string) error {
	order, _ := a.body["order"].(map[string]any)
	if order["customer_email"] != email {
		return fmt.Errorf("email = %v; want %s body=%s", order["customer_email"], email, string(a.rawBody))
	}
	return nil
}

func TestCheckoutFeature(t *testing.T) {
	runFeature(t, "checkout.feature", func(ctx *godog.ScenarioContext, w *apiWorld) {
		ctx.Step(`^an anonymous user tries to checkout$`, w.anAnonymousUserTriesToCheckout)
		ctx.Step(`^a checkout product exists$`, w.aCheckoutProductExists)
		ctx.Step(`^an authenticated customer exists with email "([^"]*)"$`, w.anAuthenticatedCustomerExists)
		ctx.Step(`^the customer checks out the product$`, w.theCustomerChecksOutTheProduct)
		ctx.Step(`^the customer confirms the order$`, w.theCustomerConfirmsTheOrder)
		ctx.Step(`^another customer "([^"]*)" cancels the order$`, w.anotherCustomerCancelsTheOrder)
		ctx.Step(`^the order status should be "([^"]*)"$`, w.theOrderStatusShouldBe)
		ctx.Step(`^the order email should be "([^"]*)"$`, w.theOrderEmailShouldBe)
	})
}
