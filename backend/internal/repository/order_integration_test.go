package repository_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/dioeng/ecommerce-challenge/internal/commons"
	"github.com/dioeng/ecommerce-challenge/internal/domain"
	"github.com/dioeng/ecommerce-challenge/internal/repository"
)

func TestOrderReserveStockIsConditional(t *testing.T) {
	uri := os.Getenv("TEST_MONGO_URI")
	if uri == "" {
		t.Skip("TEST_MONGO_URI not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	dbName := fmt.Sprintf("ecommerce_order_%d", time.Now().UnixNano())
	mongoDB, err := repository.Connect(ctx, uri, dbName)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer func() {
		_ = mongoDB.Database.Drop(context.Background())
		_ = mongoDB.Close(context.Background())
	}()

	products := repository.NewProductRepo(mongoDB.Database)
	created, err := products.Create(ctx, domain.ProductInput{
		SKU: "STK-1", Name: "Stock Item", Category: "Tools", Price: 5, Stock: 1, WeightKg: 0.1,
	})
	if err != nil {
		t.Fatal(err)
	}

	orders := repository.NewOrderRepo(mongoDB)
	line := []domain.ReservedLine{{Product: created, Quantity: 1, UnitPrice: created.Price}}
	if _, err := orders.CreatePendingWithReservation(ctx, "u1", domain.PaymentProviderFake, "a@b.c", "key-1", line, time.Now().Add(time.Minute), domain.Shipment{}); err != nil {
		t.Fatal(err)
	}
	_, err = orders.CreatePendingWithReservation(ctx, "u2", domain.PaymentProviderFake, "c@d.e", "key-2", line, time.Now().Add(time.Minute), domain.Shipment{})
	if !errors.Is(err, commons.ErrInsufficientStock) {
		t.Fatalf("second reserve error = %v; want insufficient stock", err)
	}

	got, err := products.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Stock != 0 {
		t.Fatalf("stock = %d; want 0", got.Stock)
	}
}
