package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/dioeng/ecommerce-challenge/internal/domain"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type ProductRepo struct {
	col *mongo.Collection
}

func NewProductRepo(db *mongo.Database) *ProductRepo {
	return &ProductRepo{col: db.Collection("products")}
}

func (r *ProductRepo) Count(ctx context.Context) (int64, error) {
	return r.col.CountDocuments(ctx, bson.M{})
}

func (r *ProductRepo) Create(ctx context.Context, in domain.ProductInput) (domain.Product, error) {
	now := time.Now().UTC()
	p := domain.Product{
		ID:          uuid.NewString(),
		SKU:         in.SKU,
		Name:        in.Name,
		Description: in.Description,
		Category:    in.Category,
		Price:       in.Price,
		Stock:       in.Stock,
		WeightKg:    in.WeightKg,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	_, err := r.col.InsertOne(ctx, p)
	if mongo.IsDuplicateKeyError(err) {
		return domain.Product{}, ErrConflict
	}
	return p, err
}

func (r *ProductRepo) UpsertBySKU(ctx context.Context, in domain.ProductInput) error {
	now := time.Now().UTC()
	_, err := r.col.UpdateOne(ctx,
		bson.M{"sku": in.SKU},
		bson.M{
			"$set": bson.M{
				"name":        in.Name,
				"description": in.Description,
				"category":    in.Category,
				"price":       in.Price,
				"stock":       in.Stock,
				"weight_kg":   in.WeightKg,
				"updated_at":  now,
			},
			"$setOnInsert": bson.M{
				"_id":        uuid.NewString(),
				"sku":        in.SKU,
				"created_at": now,
			},
		},
		options.Update().SetUpsert(true),
	)
	return err
}

func (r *ProductRepo) GetByID(ctx context.Context, id string) (domain.Product, error) {
	var p domain.Product
	err := r.col.FindOne(ctx, bson.M{"_id": id}).Decode(&p)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return domain.Product{}, ErrNotFound
	}
	return p, err
}

func (r *ProductRepo) Update(ctx context.Context, id string, in domain.ProductInput) (domain.Product, error) {
	res := r.col.FindOneAndUpdate(ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{
			"sku":         in.SKU,
			"name":        in.Name,
			"description": in.Description,
			"category":    in.Category,
			"price":       in.Price,
			"stock":       in.Stock,
			"weight_kg":   in.WeightKg,
			"updated_at":  time.Now().UTC(),
		}},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	)
	var p domain.Product
	if err := res.Decode(&p); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return domain.Product{}, ErrNotFound
		}
		if mongo.IsDuplicateKeyError(err) {
			return domain.Product{}, ErrConflict
		}
		return domain.Product{}, err
	}
	return p, nil
}

func (r *ProductRepo) Delete(ctx context.Context, id string) error {
	res, err := r.col.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return err
	}
	if res.DeletedCount == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *ProductRepo) List(ctx context.Context, params domain.ProductSearchParams) (domain.ProductSearchResult, error) {
	if params.Page < 1 {
		params.Page = 1
	}
	if params.Limit < 1 || params.Limit > 100 {
		params.Limit = 20
	}

	filter := bson.M{}
	and := []bson.M{}
	if q := strings.TrimSpace(params.Query); q != "" {
		and = append(and, bson.M{"$or": []bson.M{
			{"name": bson.M{"$regex": q, "$options": "i"}},
			{"description": bson.M{"$regex": q, "$options": "i"}},
			{"sku": bson.M{"$regex": q, "$options": "i"}},
		}})
	}
	if c := strings.TrimSpace(params.Category); c != "" {
		and = append(and, bson.M{"category": c})
	}
	if params.MinPrice != nil {
		and = append(and, bson.M{"price": bson.M{"$gte": *params.MinPrice}})
	}
	if params.MaxPrice != nil {
		and = append(and, bson.M{"price": bson.M{"$lte": *params.MaxPrice}})
	}
	if params.MinWeight != nil {
		and = append(and, bson.M{"weight_kg": bson.M{"$gte": *params.MinWeight}})
	}
	if params.MaxWeight != nil {
		and = append(and, bson.M{"weight_kg": bson.M{"$lte": *params.MaxWeight}})
	}
	if params.MinRating != nil {
		and = append(and, bson.M{"$expr": bson.M{"$gte": bson.A{bson.M{"$avg": "$reviews.rating"}, *params.MinRating}}})
	}
	if params.InStock != nil && *params.InStock {
		and = append(and, bson.M{"stock": bson.M{"$gt": 0}})
	}
	if len(and) > 0 {
		filter["$and"] = and
	}

	total, err := r.col.CountDocuments(ctx, filter)
	if err != nil {
		return domain.ProductSearchResult{}, err
	}

	opts := options.Find().
		SetSort(bson.D{{Key: "name", Value: 1}}).
		SetSkip(int64((params.Page - 1) * params.Limit)).
		SetLimit(int64(params.Limit))

	cur, err := r.col.Find(ctx, filter, opts)
	if err != nil {
		return domain.ProductSearchResult{}, err
	}
	defer cur.Close(ctx)

	items := []domain.Product{}
	if err := cur.All(ctx, &items); err != nil {
		return domain.ProductSearchResult{}, err
	}

	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(params.Limit) - 1) / int64(params.Limit))
	}
	return domain.ProductSearchResult{
		Items:      items,
		Total:      int(total),
		Page:       params.Page,
		Limit:      params.Limit,
		TotalPages: totalPages,
	}, nil
}

func (r *ProductRepo) Categories(ctx context.Context) ([]string, error) {
	vals, err := r.col.Distinct(ctx, "category", bson.M{})
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(vals))
	for _, v := range vals {
		if s, ok := v.(string); ok && s != "" {
			out = append(out, s)
		}
	}
	return out, nil
}

func (r *ProductRepo) GetByIDs(ctx context.Context, ids []string) (map[string]domain.Product, error) {
	result := map[string]domain.Product{}
	if len(ids) == 0 {
		return result, nil
	}
	cur, err := r.col.Find(ctx, bson.M{"_id": bson.M{"$in": ids}})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var items []domain.Product
	if err := cur.All(ctx, &items); err != nil {
		return nil, err
	}
	for _, p := range items {
		result[p.ID] = p
	}
	return result, nil
}

func (r *ProductRepo) DecrementStock(ctx context.Context, id string, qty int) error {
	res, err := r.col.UpdateOne(ctx,
		bson.M{"_id": id, "stock": bson.M{"$gte": qty}},
		bson.M{"$inc": bson.M{"stock": -qty}, "$set": bson.M{"updated_at": time.Now().UTC()}},
	)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return fmtInsufficientStock(id)
	}
	return nil
}

func (r *ProductRepo) IncrementStock(ctx context.Context, id string, qty int) error {
	_, err := r.col.UpdateOne(ctx,
		bson.M{"_id": id},
		bson.M{"$inc": bson.M{"stock": qty}, "$set": bson.M{"updated_at": time.Now().UTC()}},
	)
	return err
}

func (r *ProductRepo) AddReview(ctx context.Context, productID string, review domain.Review) error {
	res, err := r.col.UpdateOne(ctx,
		bson.M{"_id": productID},
		bson.M{"$push": bson.M{"reviews": review}, "$set": bson.M{"updated_at": time.Now().UTC()}},
	)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrNotFound
	}
	return nil
}

func fmtInsufficientStock(id string) error {
	return errors.New("insufficient stock for product " + id)
}
