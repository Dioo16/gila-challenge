package repository_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/dioeng/ecommerce-challenge/internal/domain"
	"github.com/dioeng/ecommerce-challenge/internal/repository"
)

func TestProductRepoCRUDIntegration(t *testing.T) {
	uri := os.Getenv("TEST_MONGO_URI")
	if uri == "" {
		t.Skip("TEST_MONGO_URI not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	dbName := "ecommerce_test"
	mongoDB, err := repository.Connect(ctx, uri, dbName)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer func() {
		_ = mongoDB.Database.Drop(context.Background())
		_ = mongoDB.Close(context.Background())
	}()

	repo := repository.NewProductRepo(mongoDB.Database)
	created, err := repo.Create(ctx, domain.ProductInput{
		SKU: "IT-001", Name: "Integration Item", Category: "Tools", Price: 9.99, Stock: 3, WeightKg: 0.5,
	})
	if err != nil {
		t.Fatal(err)
	}

	got, err := repo.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.SKU != "IT-001" {
		t.Fatalf("unexpected sku %s", got.SKU)
	}

	res, err := repo.List(ctx, domain.ProductSearchParams{Query: "Integration", Page: 1, Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if res.Total != 1 {
		t.Fatalf("expected 1 item, got %d", res.Total)
	}
}
