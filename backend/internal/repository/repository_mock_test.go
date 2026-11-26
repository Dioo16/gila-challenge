package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dioeng/ecommerce-challenge/internal/domain"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo/integration/mtest"
)

func TestRepositoryMockFailures(t *testing.T) {
	mt := mtest.New(t, mtest.NewOptions().ClientType(mtest.Mock))
	mt.Run("orders", func(mt *mtest.T) {
		repo := &OrderRepo{orders: mt.Coll, products: mt.DB.Collection("products")}
		ns := mt.Coll.Database().Name() + "." + mt.Coll.Name()
		ctx := context.Background()
		line := domain.ReservedLine{Product: domain.Product{ID: "p1", SKU: "A"}, Quantity: 1, UnitPrice: 2}
		shipment := domain.Shipment{DeliveryDays: 5}

		mt.AddMockResponses(cmdErr())
		if _, err := repo.FindByIdempotencyKey(ctx, "k"); err == nil {
			mt.Fatal("find key")
		}
		mt.AddMockResponses(cmdErr())
		if _, err := repo.GetByID(ctx, "o1"); err == nil {
			mt.Fatal("get")
		}
		mt.AddMockResponses(cmdErr())
		if _, err := repo.ListByUser(ctx, "u"); err == nil {
			mt.Fatal("list find")
		}
		mt.AddMockResponses(
			mtest.CreateCursorResponse(1, ns, mtest.FirstBatch, bson.D{{Key: "_id", Value: "o1"}}),
			cmdErr(),
		)
		if _, err := repo.ListByUser(ctx, "u"); err == nil {
			mt.Fatal("list all")
		}
		mt.AddMockResponses(mtest.CreateCursorResponse(0, ns, mtest.FirstBatch))
		listed, err := repo.ListByUser(ctx, "nobody")
		if err != nil || listed == nil || len(listed) != 0 {
			mt.Fatalf("empty list = %#v, %v", listed, err)
		}
		mt.AddMockResponses(cmdErr())
		if _, err := repo.ListExpiredPendingIDs(ctx, time.Now()); err == nil {
			mt.Fatal("expired find")
		}
		mt.AddMockResponses(mtest.CreateCursorResponse(0, ns, mtest.FirstBatch, bson.D{{Key: "_id", Value: bson.D{{Key: "bad", Value: 1}}}}))
		if _, err := repo.ListExpiredPendingIDs(ctx, time.Now()); err == nil {
			mt.Fatal("expired decode")
		}
		mt.AddMockResponses(
			mtest.CreateCursorResponse(1, ns, mtest.FirstBatch, bson.D{{Key: "_id", Value: "o1"}}),
			cmdErr(),
		)
		if _, err := repo.ListExpiredPendingIDs(ctx, time.Now()); err == nil {
			mt.Fatal("expired cursor")
		}

		mt.AddMockResponses(cmdErr())
		if _, err := repo.CreatePendingWithReservation(ctx, "u", domain.PaymentProviderFake, "a@b.c", "k", []domain.ReservedLine{line}, time.Now(), shipment); err == nil {
			mt.Fatal("decrement")
		}
		mt.AddMockResponses(updated(0))
		if _, err := repo.CreatePendingWithReservation(ctx, "u", domain.PaymentProviderFake, "a@b.c", "k", []domain.ReservedLine{line}, time.Now(), shipment); err == nil {
			mt.Fatal("no stock")
		}
		mt.AddMockResponses(updated(1), updated(0), updated(1))
		if _, err := repo.CreatePendingWithReservation(ctx, "u", domain.PaymentProviderFake, "a@b.c", "k", []domain.ReservedLine{line, line}, time.Now(), shipment); err == nil {
			mt.Fatal("second line")
		}
		mt.AddMockResponses(updated(1), cmdErr(), updated(1))
		if _, err := repo.CreatePendingWithReservation(ctx, "u", domain.PaymentProviderFake, "a@b.c", "k", []domain.ReservedLine{line}, time.Now(), shipment); err == nil {
			mt.Fatal("insert")
		}
		mt.AddMockResponses(updated(1), mtest.CreateWriteErrorsResponse(mtest.WriteError{Index: 0, Code: 11000, Message: "dup"}), updated(1))
		if _, err := repo.CreatePendingWithReservation(ctx, "u", domain.PaymentProviderFake, "a@b.c", "k", []domain.ReservedLine{line}, time.Now(), shipment); !errors.Is(err, ErrConflict) {
			mt.Fatalf("duplicate insert = %v", err)
		}

		mt.AddMockResponses(cmdErr())
		if err := repo.SetPaymentSession(ctx, "o1", "cs"); err == nil {
			mt.Fatal("session")
		}
		mt.AddMockResponses(updated(0))
		if err := repo.SetPaymentSession(ctx, "missing", "cs"); !errors.Is(err, ErrNotFound) {
			mt.Fatalf("session missing = %v", err)
		}
		mt.AddMockResponses(cmdErr())
		if err := repo.MarkPaid(ctx, "o1"); err == nil {
			mt.Fatal("paid")
		}
		mt.AddMockResponses(updated(0), mtest.CreateCursorResponse(0, ns, mtest.FirstBatch))
		if err := repo.MarkPaid(ctx, "missing"); !errors.Is(err, ErrNotFound) {
			mt.Fatalf("paid missing = %v", err)
		}
		mt.AddMockResponses(updated(0), findResponse(ns, orderDoc(domain.OrderStatusPaid, 0)))
		if err := repo.MarkPaid(ctx, "o1"); err != nil {
			mt.Fatal(err)
		}
		mt.AddMockResponses(updated(0), findResponse(ns, orderDoc(domain.OrderStatusCancelled, 0)))
		if err := repo.MarkPaid(ctx, "o1"); err == nil {
			mt.Fatal("expected wrong status")
		}

		mt.AddMockResponses(findResponse(ns, orderDoc(domain.OrderStatusPending, 0)))
		if err := repo.MarkRefunded(ctx, "o1"); err == nil {
			mt.Fatal("refund pending")
		}
		mt.AddMockResponses(cmdErr())
		if err := repo.MarkRefunded(ctx, "o1"); err == nil {
			mt.Fatal("refund find")
		}
		mt.AddMockResponses(findResponse(ns, orderDoc(domain.OrderStatusPaid, 1)), cmdErr())
		if err := repo.MarkRefunded(ctx, "o1"); err == nil {
			mt.Fatal("refund stock")
		}
		mt.AddMockResponses(findResponse(ns, orderDoc(domain.OrderStatusPaid, 2)), updated(1), cmdErr(), updated(1))
		if err := repo.MarkRefunded(ctx, "o1"); err == nil {
			mt.Fatal("refund second stock")
		}
		mt.AddMockResponses(findResponse(ns, orderDoc(domain.OrderStatusPaid, 1)), updated(1), cmdErr(), updated(1))
		if err := repo.MarkRefunded(ctx, "o1"); err == nil {
			mt.Fatal("refund update")
		}
		mt.AddMockResponses(findResponse(ns, orderDoc(domain.OrderStatusPaid, 1)), updated(1), updated(0), updated(1), findResponse(ns, orderDoc(domain.OrderStatusRefunded, 1)))
		if err := repo.MarkRefunded(ctx, "o1"); err != nil {
			mt.Fatal(err)
		}
		mt.AddMockResponses(findResponse(ns, orderDoc(domain.OrderStatusPaid, 1)), updated(1), updated(0), updated(1), findResponse(ns, orderDoc(domain.OrderStatusPaid, 1)))
		if err := repo.MarkRefunded(ctx, "o1"); err == nil {
			mt.Fatal("refund lost the race")
		}

		mt.AddMockResponses(mtest.CreateCursorResponse(0, ns, mtest.FirstBatch))
		if err := repo.CancelPaid(ctx, "missing"); !errors.Is(err, ErrNotFound) {
			mt.Fatalf("cancel missing = %v", err)
		}
		mt.AddMockResponses(findResponse(ns, orderDoc(domain.OrderStatusPending, 0)))
		if err := repo.CancelPaid(ctx, "o1"); err == nil {
			mt.Fatal("cancel pending")
		}
		mt.AddMockResponses(cmdErr())
		if err := repo.CancelPaid(ctx, "o1"); err == nil {
			mt.Fatal("cancel find")
		}
		mt.AddMockResponses(findResponse(ns, orderDoc(domain.OrderStatusPaid, 2)), updated(1), cmdErr(), updated(1))
		if err := repo.CancelPaid(ctx, "o1"); err == nil {
			mt.Fatal("cancel stock")
		}
		mt.AddMockResponses(findResponse(ns, orderDoc(domain.OrderStatusPaid, 1)), updated(1), cmdErr(), updated(1))
		if err := repo.CancelPaid(ctx, "o1"); err == nil {
			mt.Fatal("cancel update")
		}
		mt.AddMockResponses(findResponse(ns, orderDoc(domain.OrderStatusPaid, 1)), updated(1), updated(0), updated(1), findResponse(ns, orderDoc(domain.OrderStatusCancelled, 1)))
		if err := repo.CancelPaid(ctx, "o1"); err != nil {
			mt.Fatal(err)
		}
		mt.AddMockResponses(findResponse(ns, orderDoc(domain.OrderStatusPaid, 1)), updated(1), updated(0), updated(1), findResponse(ns, orderDoc(domain.OrderStatusPaid, 1)))
		if err := repo.CancelPaid(ctx, "o1"); err == nil {
			mt.Fatal("cancel lost the race")
		}
		mt.AddMockResponses(findResponse(ns, orderDoc(domain.OrderStatusCancelled, 0)))
		if err := repo.CancelPaid(ctx, "o1"); err != nil {
			mt.Fatal(err)
		}

		mt.AddMockResponses(cmdErr())
		if err := repo.ReleaseOrder(ctx, "o1", domain.OrderStatusExpired); err == nil {
			mt.Fatal("release find")
		}
		mt.AddMockResponses(mtest.CreateCursorResponse(0, ns, mtest.FirstBatch))
		if err := repo.ReleaseOrder(ctx, "missing", domain.OrderStatusExpired); !errors.Is(err, ErrNotFound) {
			mt.Fatalf("release missing = %v", err)
		}
		mt.AddMockResponses(findResponse(ns, orderDoc(domain.OrderStatusPaid, 0)))
		if err := repo.ReleaseOrder(ctx, "o1", domain.OrderStatusCancelled); err != nil {
			mt.Fatal(err)
		}
		mt.AddMockResponses(findResponse(ns, orderDoc(domain.OrderStatusPending, 2)), updated(1), cmdErr(), updated(1))
		if err := repo.ReleaseOrder(ctx, "o1", domain.OrderStatusExpired); err == nil {
			mt.Fatal("release stock")
		}
		mt.AddMockResponses(findResponse(ns, orderDoc(domain.OrderStatusPending, 1)), updated(1), cmdErr(), updated(1))
		if err := repo.ReleaseOrder(ctx, "o1", domain.OrderStatusExpired); err == nil {
			mt.Fatal("release update")
		}
		mt.AddMockResponses(findResponse(ns, orderDoc(domain.OrderStatusPending, 1)), updated(1), updated(0), updated(1))
		if err := repo.ReleaseOrder(ctx, "o1", domain.OrderStatusExpired); err != nil {
			mt.Fatal(err)
		}

		mt.AddMockResponses(cmdErr())
		if err := repo.MarkRated(ctx, "o1", "p1"); err == nil {
			mt.Fatal("rated")
		}
		mt.AddMockResponses(updated(0), cmdErr())
		if err := repo.MarkRated(ctx, "o1", "p1"); err == nil {
			mt.Fatal("rated lookup")
		}
		mt.AddMockResponses(updated(0), findResponse(ns, bson.D{{Key: "_id", Value: "o1"}, {Key: "rated_product_ids", Value: bson.A{}}}))
		if err := repo.MarkRated(ctx, "o1", "p1"); !errors.Is(err, ErrNotFound) {
			mt.Fatalf("rated missing product = %v", err)
		}
	})

	mt.Run("products and users", func(mt *mtest.T) {
		products := &ProductRepo{col: mt.Coll}
		users := &UserRepo{col: mt.Coll}
		ns := mt.Coll.Database().Name() + "." + mt.Coll.Name()
		ctx := context.Background()

		mt.AddMockResponses(cmdErr())
		if _, err := products.Create(ctx, domain.ProductInput{SKU: "A", Name: "A"}); err == nil {
			mt.Fatal("create")
		}
		mt.AddMockResponses(mtest.CreateWriteErrorsResponse(mtest.WriteError{Code: 11000, Message: "dup"}))
		if _, err := products.Create(ctx, domain.ProductInput{SKU: "A", Name: "A"}); !errors.Is(err, ErrConflict) {
			mt.Fatalf("duplicate sku = %v", err)
		}
		mt.AddMockResponses(cmdErr())
		if err := products.UpsertBySKU(ctx, domain.ProductInput{SKU: "A"}); err == nil {
			mt.Fatal("upsert")
		}
		mt.AddMockResponses(cmdErr())
		if _, err := products.GetByID(ctx, "p"); err == nil {
			mt.Fatal("get")
		}
		mt.AddMockResponses(cmdErr())
		if _, err := products.Update(ctx, "p", domain.ProductInput{SKU: "A"}); err == nil {
			mt.Fatal("update")
		}
		mt.AddMockResponses(mtest.CreateCursorResponse(0, ns, mtest.FirstBatch))
		if _, err := products.Update(ctx, "missing", domain.ProductInput{}); !errors.Is(err, ErrNotFound) {
			mt.Fatalf("update missing = %v", err)
		}
		mt.AddMockResponses(mtest.CreateWriteErrorsResponse(mtest.WriteError{Code: 11000, Message: "dup"}))
		if _, err := products.Update(ctx, "p", domain.ProductInput{SKU: "A"}); !errors.Is(err, ErrConflict) {
			mt.Fatalf("update duplicate = %v", err)
		}
		mt.AddMockResponses(cmdErr())
		if err := products.Delete(ctx, "p"); err == nil {
			mt.Fatal("delete")
		}
		mt.AddMockResponses(cmdErr())
		if _, err := products.List(ctx, domain.ProductSearchParams{}); err == nil {
			mt.Fatal("count")
		}
		mt.AddMockResponses(countResponse(ns, 1), cmdErr())
		if _, err := products.List(ctx, domain.ProductSearchParams{Page: 0, Limit: 0}); err == nil {
			mt.Fatal("find")
		}
		mt.AddMockResponses(
			countResponse(ns, 1),
			mtest.CreateCursorResponse(1, ns, mtest.FirstBatch, bson.D{{Key: "_id", Value: "p1"}, {Key: "name", Value: "A"}}),
			cmdErr(),
		)
		if _, err := products.List(ctx, domain.ProductSearchParams{Page: 1, Limit: 200}); err == nil {
			mt.Fatal("all")
		}
		mt.AddMockResponses(cmdErr())
		if _, err := products.Categories(ctx); err == nil {
			mt.Fatal("categories")
		}
		if _, err := products.GetByIDs(ctx, nil); err != nil {
			mt.Fatal(err)
		}
		mt.AddMockResponses(cmdErr())
		if _, err := products.GetByIDs(ctx, []string{"p"}); err == nil {
			mt.Fatal("ids find")
		}
		mt.AddMockResponses(
			mtest.CreateCursorResponse(1, ns, mtest.FirstBatch, bson.D{{Key: "_id", Value: "p1"}}),
			cmdErr(),
		)
		if _, err := products.GetByIDs(ctx, []string{"p1"}); err == nil {
			mt.Fatal("ids all")
		}
		mt.AddMockResponses(cmdErr())
		if err := products.DecrementStock(ctx, "p", 1); err == nil {
			mt.Fatal("decrement")
		}
		mt.AddMockResponses(cmdErr())
		if err := products.IncrementStock(ctx, "p", 1); err == nil {
			mt.Fatal("increment")
		}
		mt.AddMockResponses(cmdErr())
		if err := products.AddReview(ctx, "p", domain.Review{Rating: 5}); err == nil {
			mt.Fatal("review")
		}

		mt.AddMockResponses(cmdErr())
		if _, err := users.FindByEmail(ctx, "a@b.c"); err == nil {
			mt.Fatal("email")
		}
		mt.AddMockResponses(cmdErr())
		if _, err := users.FindByID(ctx, "u"); err == nil {
			mt.Fatal("id")
		}
		mt.AddMockResponses(cmdErr())
		if _, err := users.Count(ctx); err == nil {
			mt.Fatal("count users")
		}
		mt.AddMockResponses(cmdErr())
		if err := users.SetRole(ctx, "u", domain.UserRoleAdmin); err == nil {
			mt.Fatal("role")
		}
	})

	mt.Run("indexes", func(mt *mtest.T) {
		db := &Mongo{Client: mt.Client, Database: mt.DB}
		ctx := context.Background()
		mt.AddMockResponses(cmdErr())
		if err := db.EnsureIndexes(ctx); err == nil {
			mt.Fatal("products index")
		}
		mt.AddMockResponses(mtest.CreateSuccessResponse(), cmdErr())
		if err := db.EnsureIndexes(ctx); err == nil {
			mt.Fatal("users index")
		}
		mt.AddMockResponses(mtest.CreateSuccessResponse(), mtest.CreateSuccessResponse(), cmdErr())
		if err := db.EnsureIndexes(ctx); err == nil {
			mt.Fatal("orders index")
		}
	})
}

func orderDoc(status domain.OrderStatus, items int) bson.D {
	arr := bson.A{}
	for i := 0; i < items; i++ {
		arr = append(arr, bson.D{{Key: "product_id", Value: "p1"}, {Key: "quantity", Value: 1}})
	}
	return bson.D{{Key: "_id", Value: "o1"}, {Key: "status", Value: string(status)}, {Key: "items", Value: arr}}
}

func findResponse(ns string, doc bson.D) bson.D {
	return mtest.CreateCursorResponse(0, ns, mtest.FirstBatch, doc)
}

func updated(n int32) bson.D {
	return mtest.CreateSuccessResponse(bson.E{Key: "n", Value: n}, bson.E{Key: "nModified", Value: n})
}

func countResponse(ns string, n int32) bson.D {
	return mtest.CreateCursorResponse(0, ns, mtest.FirstBatch, bson.D{{Key: "n", Value: n}})
}

func cmdErr() bson.D {
	return mtest.CreateCommandErrorResponse(mtest.CommandError{Code: 1, Message: "boom", Name: "error"})
}
