package repository

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func TestConnectInvalidURI(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, err := Connect(ctx, "mongodb://127.0.0.1:1", "x")
	if err == nil {
		t.Fatal("expected connection error")
	}
}

func TestConnectRejectsBadTargets(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if _, err := Connect(ctx, "mongodb://", "db"); err == nil {
		t.Fatal("expected invalid uri")
	}
	if _, err := Connect(ctx, "mongodb://127.0.0.1:1/?serverSelectionTimeoutMS=200", "db"); err == nil {
		t.Fatal("expected ping failure")
	}
}

func TestConnectRollsBackIndexFailure(t *testing.T) {
	uri := os.Getenv("TEST_MONGO_URI")
	if uri == "" {
		t.Skip("TEST_MONGO_URI not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	name := fmt.Sprintf("ecommerce_idx_%d", time.Now().UnixNano())
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.Database(name).Collection("products").Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "sku", Value: 1}},
		Options: options.Index().SetName("sku_1"),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := client.Disconnect(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := Connect(ctx, uri, name); err == nil {
		t.Fatal("expected the unique product index to conflict")
	}
	cleanup, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup.Disconnect(context.Background())
	if err := cleanup.Database(name).Drop(ctx); err != nil {
		t.Fatal(err)
	}
}
