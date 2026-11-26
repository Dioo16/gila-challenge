package repository

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/dioeng/ecommerce-challenge/internal/commons"
	"github.com/dioeng/ecommerce-challenge/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
)

func TestRepositoryPathsAgainstMongo(t *testing.T) {
	uri := os.Getenv("TEST_MONGO_URI")
	if uri == "" {
		t.Skip("TEST_MONGO_URI not set")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	dbName := fmt.Sprintf("ecommerce_cover_%d", time.Now().UnixNano())
	mongoDB, err := Connect(ctx, uri, dbName)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer func() {
		_ = mongoDB.Database.Drop(context.Background())
		_ = mongoDB.Close(context.Background())
	}()

	products := NewProductRepo(mongoDB.Database)
	orders := NewOrderRepo(mongoDB)
	users := NewUserRepo(mongoDB.Database)

	created, err := products.Create(ctx, domain.ProductInput{
		SKU: "COV-1", Name: "Coverage Item", Description: "A stock item", Category: "Tools", Price: 5, Stock: 20, WeightKg: 0.4,
	})
	if err != nil {
		t.Fatal(err)
	}
	user, err := users.Create(ctx, "Ada@Example.com", "hash", " Ada ", domain.UserRoleCustomer)
	if err != nil {
		t.Fatal(err)
	}
	foundUser, err := users.FindByEmail(ctx, "ada@example.com")
	if err != nil || foundUser.ID != user.ID || foundUser.Name != "Ada" {
		t.Fatalf("user = %+v, %v", foundUser, err)
	}
	if n, err := users.Count(ctx); err != nil || n != 1 {
		t.Fatalf("count = %d, %v", n, err)
	}
	if err := users.SetRole(ctx, user.ID, domain.UserRoleAdmin); err != nil {
		t.Fatal(err)
	}
	if err := users.SetRole(ctx, "missing", domain.UserRoleAdmin); !errors.Is(err, commons.ErrNotFound) {
		t.Fatalf("missing role error = %v", err)
	}
	if _, err := users.FindByEmail(ctx, "nobody@example.com"); !errors.Is(err, commons.ErrNotFound) {
		t.Fatalf("missing email error = %v", err)
	}
	if _, err := users.Create(ctx, "ada@example.com", "hash", "Ada", domain.UserRoleCustomer); !errors.Is(err, commons.ErrConflict) {
		t.Fatalf("duplicate user error = %v", err)
	}

	line := []domain.ReservedLine{{Product: created, Quantity: 1, UnitPrice: created.Price}}
	shipment := domain.Shipment{Shipping: 4, ShippingTax: 0.32, DeliveryDays: 5, ArrivesAt: time.Now().Add(48 * time.Hour)}
	first, err := orders.CreatePendingWithReservation(ctx, user.ID, domain.PaymentProviderFake, user.Email, "key-1", line, time.Now().Add(-time.Minute), shipment)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := orders.CreatePendingWithReservation(ctx, user.ID, domain.PaymentProviderFake, user.Email, "key-1", line, time.Now().Add(time.Minute), shipment); !errors.Is(err, commons.ErrConflict) {
		t.Fatalf("duplicate key error = %v", err)
	}
	byKey, err := orders.FindByIdempotencyKey(ctx, "key-1")
	if err != nil || byKey.ID != first.ID {
		t.Fatalf("idempotency = %+v, %v", byKey, err)
	}
	listed, err := orders.ListByUser(ctx, user.ID)
	if err != nil || len(listed) != 1 {
		t.Fatalf("list = %d, %v", len(listed), err)
	}
	expired, err := orders.ListExpiredPendingIDs(ctx, time.Now().Add(time.Hour))
	if err != nil || len(expired) == 0 {
		t.Fatalf("expired = %v, %v", expired, err)
	}
	if err := orders.SetPaymentSession(ctx, first.ID, "sess-1"); err != nil {
		t.Fatal(err)
	}
	if err := orders.MarkPaid(ctx, first.ID); err != nil {
		t.Fatal(err)
	}
	if err := orders.MarkPaid(ctx, first.ID); err != nil {
		t.Fatal(err)
	}
	if err := orders.MarkRated(ctx, first.ID, created.ID); err != nil {
		t.Fatal(err)
	}
	if err := orders.MarkRated(ctx, first.ID, created.ID); !errors.Is(err, commons.ErrConflict) {
		t.Fatalf("second rating error = %v", err)
	}
	if err := products.AddReview(ctx, created.ID, domain.Review{Author: "Ada", Rating: 5, Comment: "Good"}); err != nil {
		t.Fatal(err)
	}

	paid, err := orders.CreatePendingWithReservation(ctx, user.ID, domain.PaymentProviderStripe, user.Email, "key-2", line, time.Now().Add(time.Minute), shipment)
	if err != nil {
		t.Fatal(err)
	}
	if err := orders.MarkPaid(ctx, paid.ID); err != nil {
		t.Fatal(err)
	}
	if err := orders.MarkRefunded(ctx, paid.ID); err != nil {
		t.Fatal(err)
	}
	if err := orders.MarkRefunded(ctx, paid.ID); err != nil {
		t.Fatal(err)
	}

	cancelled, err := orders.CreatePendingWithReservation(ctx, user.ID, domain.PaymentProviderStripe, user.Email, "key-3", line, time.Now().Add(time.Minute), shipment)
	if err != nil {
		t.Fatal(err)
	}
	if err := orders.MarkPaid(ctx, cancelled.ID); err != nil {
		t.Fatal(err)
	}
	if err := orders.CancelPaid(ctx, cancelled.ID); err != nil {
		t.Fatal(err)
	}

	release, err := orders.CreatePendingWithReservation(ctx, user.ID, domain.PaymentProviderFake, user.Email, "key-4", line, time.Now().Add(time.Minute), shipment)
	if err != nil {
		t.Fatal(err)
	}
	if err := orders.ReleaseOrder(ctx, release.ID, domain.OrderStatusCancelled); err != nil {
		t.Fatal(err)
	}
	if err := orders.ReleaseOrder(ctx, release.ID, domain.OrderStatusCancelled); err != nil {
		t.Fatal(err)
	}

	if _, err := orders.GetByID(ctx, "missing"); !errors.Is(err, commons.ErrNotFound) {
		t.Fatalf("missing order error = %v", err)
	}
	if err := orders.MarkRefunded(ctx, "missing"); !errors.Is(err, commons.ErrNotFound) {
		t.Fatalf("missing refund error = %v", err)
	}
	if err := orders.MarkRated(ctx, "missing", created.ID); !errors.Is(err, commons.ErrNotFound) {
		t.Fatalf("missing rating error = %v", err)
	}

	minPrice, maxPrice := 1.0, 100.0
	minWeight, maxWeight := 0.0, 10.0
	minRating := 1
	inStock := true
	if _, err := products.List(ctx, domain.ProductSearchParams{
		Query: "Coverage", Category: "Tools",
		MinPrice: &minPrice, MaxPrice: &maxPrice,
		MinWeight: &minWeight, MaxWeight: &maxWeight,
		MinRating: &minRating, InStock: &inStock,
		Page: 1, Limit: 10,
	}); err != nil {
		t.Fatal(err)
	}
	if n, err := products.Count(ctx); err != nil || n < 1 {
		t.Fatalf("product count = %d, %v", n, err)
	}
	if cats, err := products.Categories(ctx); err != nil || len(cats) == 0 {
		t.Fatalf("categories = %v, %v", cats, err)
	}
	if _, err := products.Update(ctx, created.ID, domain.ProductInput{
		SKU: created.SKU, Name: "Renamed", Category: "Tools", Price: 6, Stock: 8, WeightKg: 0.5,
	}); err != nil {
		t.Fatal(err)
	}
	if err := products.UpsertBySKU(ctx, domain.ProductInput{
		SKU: "UPSERT-1", Name: "Upserted", Category: "Tools", Price: 1, Stock: 2, WeightKg: 0.1,
	}); err != nil {
		t.Fatal(err)
	}
	if err := products.DecrementStock(ctx, created.ID, 1); err != nil {
		t.Fatal(err)
	}
	if err := products.DecrementStock(ctx, created.ID, 100000); err == nil {
		t.Fatal("expected insufficient stock")
	}
	if err := products.IncrementStock(ctx, created.ID, 1); err != nil {
		t.Fatal(err)
	}
	extra, err := products.Create(ctx, domain.ProductInput{
		SKU: "COV-2", Name: "Extra", Price: 1, Stock: 1, WeightKg: 0.1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := products.Delete(ctx, extra.ID); err != nil {
		t.Fatal(err)
	}
	if err := products.Delete(ctx, extra.ID); !errors.Is(err, commons.ErrNotFound) {
		t.Fatalf("second delete error = %v", err)
	}
	if _, err := products.GetByID(ctx, "missing"); !errors.Is(err, commons.ErrNotFound) {
		t.Fatalf("missing product error = %v", err)
	}
	if err := products.AddReview(ctx, "missing", domain.Review{Author: "Ada", Rating: 1}); !errors.Is(err, commons.ErrNotFound) {
		t.Fatalf("missing review error = %v", err)
	}
}

func TestRepositoryLiveBranches(t *testing.T) {
	uri := os.Getenv("TEST_MONGO_URI")
	if uri == "" {
		t.Skip("TEST_MONGO_URI not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	dbName := fmt.Sprintf("ecommerce_extra_%d", time.Now().UnixNano())
	mongoDB, err := Connect(ctx, uri, dbName)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = mongoDB.Database.Drop(context.Background())
		_ = mongoDB.Close(context.Background())
	})
	products := NewProductRepo(mongoDB.Database)
	orders := NewOrderRepo(mongoDB)
	users := NewUserRepo(mongoDB.Database)

	created, err := products.Create(ctx, domain.ProductInput{SKU: "EX-1", Name: "One", Category: "Tools", Price: 3, Stock: 5, WeightKg: 0.2})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := products.Create(ctx, domain.ProductInput{SKU: "EX-1", Name: "Dup", Price: 1, Stock: 1}); !errors.Is(err, ErrConflict) {
		t.Fatalf("duplicate create = %v", err)
	}
	other, err := products.Create(ctx, domain.ProductInput{SKU: "EX-2", Name: "Two", Category: "Tools", Price: 3, Stock: 1, WeightKg: 0.2})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := products.Update(ctx, "missing", domain.ProductInput{SKU: "EX-3", Name: "No"}); !errors.Is(err, ErrNotFound) {
		t.Fatalf("update missing = %v", err)
	}
	if _, err := products.Update(ctx, other.ID, domain.ProductInput{SKU: created.SKU, Name: "Two", Price: 3, Stock: 1, WeightKg: 0.2}); !errors.Is(err, ErrConflict) {
		t.Fatalf("update duplicate = %v", err)
	}
	if _, err := products.List(ctx, domain.ProductSearchParams{Page: 0, Limit: 0}); err != nil {
		t.Fatal(err)
	}
	if _, err := products.List(ctx, domain.ProductSearchParams{Page: 1, Limit: 200}); err != nil {
		t.Fatal(err)
	}
	if got, err := products.GetByIDs(ctx, nil); err != nil || len(got) != 0 {
		t.Fatalf("empty ids = %v, %v", got, err)
	}
	if _, err := products.col.InsertOne(ctx, bson.M{"_id": "raw-cat", "category": 7}); err != nil {
		t.Fatal(err)
	}
	if _, err := products.Categories(ctx); err != nil {
		t.Fatal(err)
	}

	user, err := users.Create(ctx, "extra@example.com", "hash", "Extra", domain.UserRoleCustomer)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := users.FindByID(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("missing user = %v", err)
	}
	if listed, err := orders.ListByUser(ctx, "nobody"); err != nil || len(listed) != 0 {
		t.Fatalf("empty orders = %v, %v", listed, err)
	}

	low := domain.ReservedLine{Product: other, Quantity: 1, UnitPrice: 1}
	shipment := domain.Shipment{Shipping: 4, ShippingTax: 0.32, DeliveryDays: 5, ArrivesAt: time.Now().Add(48 * time.Hour)}
	if _, err := orders.CreatePendingWithReservation(ctx, user.ID, domain.PaymentProviderFake, user.Email, "low", []domain.ReservedLine{low, low}, time.Now().Add(time.Minute), shipment); err == nil {
		t.Fatal("expected the second unit to miss")
	}
	line := []domain.ReservedLine{{Product: created, Quantity: 1, UnitPrice: created.Price}}
	pending, err := orders.CreatePendingWithReservation(ctx, user.ID, domain.PaymentProviderFake, user.Email, "pending", line, time.Now().Add(time.Minute), shipment)
	if err != nil {
		t.Fatal(err)
	}
	if err := orders.MarkRefunded(ctx, pending.ID); err == nil {
		t.Fatal("expected pending refund to fail")
	}
	if err := orders.CancelPaid(ctx, pending.ID); err == nil {
		t.Fatal("expected pending cancel to fail")
	}
	if err := orders.SetPaymentSession(ctx, "missing", "cs"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("session = %v", err)
	}
	if err := orders.ReleaseOrder(ctx, "missing", domain.OrderStatusCancelled); !errors.Is(err, ErrNotFound) {
		t.Fatalf("release = %v", err)
	}
	if err := orders.ReleaseOrder(ctx, pending.ID, domain.OrderStatusCancelled); err != nil {
		t.Fatal(err)
	}
	if err := orders.MarkPaid(ctx, pending.ID); err == nil {
		t.Fatal("expected paid transition to fail")
	}
	stillPaid, err := orders.CreatePendingWithReservation(ctx, user.ID, domain.PaymentProviderFake, user.Email, "still-paid", line, time.Now().Add(time.Minute), shipment)
	if err != nil {
		t.Fatal(err)
	}
	if err := orders.MarkPaid(ctx, stillPaid.ID); err != nil {
		t.Fatal(err)
	}
	if err := orders.ReleaseOrder(ctx, stillPaid.ID, domain.OrderStatusCancelled); err != nil {
		t.Fatal(err)
	}
	paid, err := orders.CreatePendingWithReservation(ctx, user.ID, domain.PaymentProviderStripe, user.Email, "paid", line, time.Now().Add(time.Minute), shipment)
	if err != nil {
		t.Fatal(err)
	}
	if err := orders.MarkPaid(ctx, paid.ID); err != nil {
		t.Fatal(err)
	}
	if err := orders.CancelPaid(ctx, paid.ID); err != nil {
		t.Fatal(err)
	}
	if err := orders.CancelPaid(ctx, paid.ID); err != nil {
		t.Fatal(err)
	}
	orders.undoRestore(ctx, paid.Items)

	dead, stop := context.WithCancel(context.Background())
	stop()
	if _, err := products.List(dead, domain.ProductSearchParams{}); err == nil {
		t.Fatal("expected cancelled list")
	}
	if _, err := products.Categories(dead); err == nil {
		t.Fatal("expected cancelled categories")
	}
	if _, err := products.GetByIDs(dead, []string{created.ID}); err == nil {
		t.Fatal("expected cancelled ids")
	}
	if err := products.Delete(dead, created.ID); err == nil {
		t.Fatal("expected cancelled delete")
	}
	if err := products.DecrementStock(dead, created.ID, 1); err == nil {
		t.Fatal("expected cancelled decrement")
	}
	if err := products.AddReview(dead, created.ID, domain.Review{Author: "A", Rating: 1}); err == nil {
		t.Fatal("expected cancelled review")
	}
	if _, err := users.FindByID(dead, user.ID); err == nil {
		t.Fatal("expected cancelled user")
	}
	if err := users.SetRole(dead, user.ID, domain.UserRoleAdmin); err == nil {
		t.Fatal("expected cancelled role")
	}
	if _, err := orders.ListByUser(dead, user.ID); err == nil {
		t.Fatal("expected cancelled orders")
	}
	if err := orders.MarkPaid(dead, paid.ID); err == nil {
		t.Fatal("expected cancelled mark")
	}
	if err := mongoDB.EnsureIndexes(dead); err == nil {
		t.Fatal("expected cancelled indexes")
	}
}
