package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/dioeng/ecommerce-challenge/internal/commons"
	"github.com/dioeng/ecommerce-challenge/internal/domain"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type OrderRepo struct {
	orders   *mongo.Collection
	products *mongo.Collection
}

func NewOrderRepo(m *Mongo) *OrderRepo {
	return &OrderRepo{
		orders:   m.Database.Collection("orders"),
		products: m.Database.Collection("products"),
	}
}

func (r *OrderRepo) FindByIdempotencyKey(ctx context.Context, key string) (domain.Order, error) {
	var o domain.Order
	err := r.orders.FindOne(ctx, bson.M{"idempotency_key": key}).Decode(&o)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return domain.Order{}, ErrNotFound
	}
	return o, err
}

func (r *OrderRepo) ListByUser(ctx context.Context, userID string) ([]domain.Order, error) {
	cur, err := r.orders.Find(ctx, bson.M{"user_id": userID}, options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var orders []domain.Order
	if err := cur.All(ctx, &orders); err != nil {
		return nil, err
	}
	if orders == nil {
		orders = []domain.Order{}
	}
	return orders, nil
}

func (r *OrderRepo) GetByID(ctx context.Context, id string) (domain.Order, error) {
	var o domain.Order
	err := r.orders.FindOne(ctx, bson.M{"_id": id}).Decode(&o)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return domain.Order{}, ErrNotFound
	}
	return o, err
}

func (r *OrderRepo) CreatePendingWithReservation(
	ctx context.Context,
	userID string,
	provider domain.PaymentProvider,
	email string,
	idempotencyKey string,
	lines []domain.ReservedLine,
	expiresAt time.Time,
	shipment domain.Shipment,
) (domain.Order, error) {
	decremented := make([]domain.ReservedLine, 0, len(lines))
	rollback := func() {
		for _, line := range decremented {
			_, _ = r.products.UpdateOne(ctx,
				bson.M{"_id": line.Product.ID},
				bson.M{"$inc": bson.M{"stock": line.Quantity}, "$set": bson.M{"updated_at": time.Now().UTC()}},
			)
		}
	}

	var total float64
	items := make([]domain.OrderItem, 0, len(lines))
	for _, line := range lines {
		res, err := r.products.UpdateOne(ctx,
			bson.M{"_id": line.Product.ID, "stock": bson.M{"$gte": line.Quantity}},
			bson.M{"$inc": bson.M{"stock": -line.Quantity}, "$set": bson.M{"updated_at": time.Now().UTC()}},
		)
		if err != nil {
			rollback()
			return domain.Order{}, err
		}
		if res.MatchedCount == 0 {
			rollback()
			return domain.Order{}, commons.WithMessagef(commons.ErrInsufficientStock, "insufficient stock for sku %s", line.Product.SKU)
		}
		decremented = append(decremented, line)
		total += line.UnitPrice * float64(line.Quantity)
		items = append(items, domain.OrderItem{
			ID:        uuid.NewString(),
			ProductID: line.Product.ID,
			SKU:       line.Product.SKU,
			Name:      line.Product.Name,
			Quantity:  line.Quantity,
			UnitPrice: line.UnitPrice,
		})
	}

	now := time.Now().UTC()
	order := domain.Order{
		ID:              uuid.NewString(),
		UserID:          userID,
		Status:          domain.OrderStatusPending,
		PaymentProvider: provider,
		IdempotencyKey:  idempotencyKey,
		Subtotal:        domain.RoundMoney(total),
		Shipping:        shipment.Shipping,
		ShippingTax:     shipment.ShippingTax,
		Total:           domain.RoundMoney(total + shipment.Shipping + shipment.ShippingTax),
		DeliveryDays:    shipment.DeliveryDays,
		ArrivesAt:       shipment.ArrivesAt,
		Address:         shipment.Address,
		CustomerEmail:   email,
		Items:           items,
		ExpiresAt:       expiresAt,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	_, err := r.orders.InsertOne(ctx, order)
	if err != nil {
		rollback()
		if mongo.IsDuplicateKeyError(err) {
			return domain.Order{}, ErrConflict
		}
		return domain.Order{}, err
	}
	return order, nil
}

func (r *OrderRepo) SetPaymentSession(ctx context.Context, orderID, sessionID string) error {
	res, err := r.orders.UpdateOne(ctx,
		bson.M{"_id": orderID},
		bson.M{"$set": bson.M{"payment_session_id": sessionID, "updated_at": time.Now().UTC()}},
	)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *OrderRepo) MarkPaid(ctx context.Context, orderID string) error {
	res, err := r.orders.UpdateOne(ctx,
		bson.M{"_id": orderID, "status": domain.OrderStatusPending},
		bson.M{"$set": bson.M{"status": domain.OrderStatusPaid, "updated_at": time.Now().UTC()}},
	)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		var existing domain.Order
		if err := r.orders.FindOne(ctx, bson.M{"_id": orderID}).Decode(&existing); err != nil {
			return ErrNotFound
		}
		if existing.Status == domain.OrderStatusPaid {
			return nil
		}
		return fmt.Errorf("cannot mark order %s as paid from status %s", orderID, existing.Status)
	}
	return nil
}

func (r *OrderRepo) MarkRefunded(ctx context.Context, orderID string) error {
	var order domain.Order
	err := r.orders.FindOne(ctx, bson.M{"_id": orderID}).Decode(&order)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if order.Status == domain.OrderStatusRefunded {
		return nil
	}
	if order.Status != domain.OrderStatusPaid {
		return commons.WithMessage(commons.ErrValidation, "only a paid order can be refunded")
	}

	restored := make([]domain.OrderItem, 0, len(order.Items))
	for _, item := range order.Items {
		_, err := r.products.UpdateOne(ctx,
			bson.M{"_id": item.ProductID},
			bson.M{"$inc": bson.M{"stock": item.Quantity}, "$set": bson.M{"updated_at": time.Now().UTC()}},
		)
		if err != nil {
			r.undoRestore(ctx, restored)
			return err
		}
		restored = append(restored, item)
	}

	res, err := r.orders.UpdateOne(ctx,
		bson.M{"_id": orderID, "status": domain.OrderStatusPaid},
		bson.M{"$set": bson.M{"status": domain.OrderStatusRefunded, "updated_at": time.Now().UTC()}},
	)
	if err != nil {
		r.undoRestore(ctx, restored)
		return err
	}
	if res.MatchedCount == 0 {
		r.undoRestore(ctx, restored)
		current, findErr := r.GetByID(ctx, orderID)
		if findErr == nil && current.Status == domain.OrderStatusRefunded {
			return nil
		}
		return commons.WithMessage(commons.ErrValidation, "only a paid order can be refunded")
	}
	return nil
}

func (r *OrderRepo) CancelPaid(ctx context.Context, orderID string) error {
	return r.movePaid(ctx, orderID, domain.OrderStatusCancelled)
}

func (r *OrderRepo) movePaid(ctx context.Context, orderID string, next domain.OrderStatus) error {
	var order domain.Order
	err := r.orders.FindOne(ctx, bson.M{"_id": orderID}).Decode(&order)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if order.Status == next {
		return nil
	}
	if order.Status != domain.OrderStatusPaid {
		return commons.WithMessage(commons.ErrValidation, "only a paid order can be cancelled")
	}

	restored := make([]domain.OrderItem, 0, len(order.Items))
	for _, item := range order.Items {
		_, err := r.products.UpdateOne(ctx,
			bson.M{"_id": item.ProductID},
			bson.M{"$inc": bson.M{"stock": item.Quantity}, "$set": bson.M{"updated_at": time.Now().UTC()}},
		)
		if err != nil {
			r.undoRestore(ctx, restored)
			return err
		}
		restored = append(restored, item)
	}

	res, err := r.orders.UpdateOne(ctx,
		bson.M{"_id": orderID, "status": domain.OrderStatusPaid},
		bson.M{"$set": bson.M{"status": next, "updated_at": time.Now().UTC()}},
	)
	if err != nil {
		r.undoRestore(ctx, restored)
		return err
	}
	if res.MatchedCount == 0 {
		r.undoRestore(ctx, restored)
		current, findErr := r.GetByID(ctx, orderID)
		if findErr == nil && current.Status == next {
			return nil
		}
		return commons.WithMessage(commons.ErrValidation, "only a paid order can be cancelled")
	}
	return nil
}

func (r *OrderRepo) ReleaseOrder(ctx context.Context, orderID string, newStatus domain.OrderStatus) error {
	var order domain.Order
	err := r.orders.FindOne(ctx, bson.M{"_id": orderID}).Decode(&order)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if order.Status != domain.OrderStatusPending {
		return nil
	}

	restored := make([]domain.OrderItem, 0, len(order.Items))
	for _, item := range order.Items {
		_, err := r.products.UpdateOne(ctx,
			bson.M{"_id": item.ProductID},
			bson.M{"$inc": bson.M{"stock": item.Quantity}, "$set": bson.M{"updated_at": time.Now().UTC()}},
		)
		if err != nil {
			r.undoRestore(ctx, restored)
			return err
		}
		restored = append(restored, item)
	}

	res, err := r.orders.UpdateOne(ctx,
		bson.M{"_id": orderID, "status": domain.OrderStatusPending},
		bson.M{"$set": bson.M{"status": newStatus, "updated_at": time.Now().UTC()}},
	)
	if err != nil {
		r.undoRestore(ctx, restored)
		return err
	}
	if res.MatchedCount == 0 {
		r.undoRestore(ctx, restored)
		return nil
	}
	return nil
}

func (r *OrderRepo) MarkRated(ctx context.Context, orderID, productID string) error {
	res, err := r.orders.UpdateOne(ctx,
		bson.M{"_id": orderID, "rated_product_ids": bson.M{"$ne": productID}},
		bson.M{"$addToSet": bson.M{"rated_product_ids": productID}, "$set": bson.M{"updated_at": time.Now().UTC()}},
	)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		current, findErr := r.GetByID(ctx, orderID)
		if findErr != nil {
			return findErr
		}
		for _, id := range current.RatedProductIDs {
			if id == productID {
				return commons.WithMessage(commons.ErrConflict, "this product was already rated")
			}
		}
		return ErrNotFound
	}
	return nil
}

func (r *OrderRepo) undoRestore(ctx context.Context, items []domain.OrderItem) {
	for _, item := range items {
		_, _ = r.products.UpdateOne(ctx,
			bson.M{"_id": item.ProductID},
			bson.M{"$inc": bson.M{"stock": -item.Quantity}, "$set": bson.M{"updated_at": time.Now().UTC()}},
		)
	}
}

func (r *OrderRepo) ListExpiredPendingIDs(ctx context.Context, now time.Time) ([]string, error) {
	cur, err := r.orders.Find(ctx, bson.M{
		"status":     domain.OrderStatusPending,
		"expires_at": bson.M{"$lt": now},
	}, options.Find().SetProjection(bson.M{"_id": 1}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	ids := []string{}
	for cur.Next(ctx) {
		var row struct {
			ID string `bson:"_id"`
		}
		if err := cur.Decode(&row); err != nil {
			return nil, err
		}
		ids = append(ids, row.ID)
	}
	return ids, cur.Err()
}
