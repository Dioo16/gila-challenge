package domain

import (
	"html"
	"regexp"
	"strings"
	"time"
)

var (
	tagPattern    = regexp.MustCompile(`(?i)<[^>]*>`)
	scriptPattern = regexp.MustCompile(`(?i)<\s*script|javascript:|onerror\s*=|onload\s*=`)
)

type Review struct {
	Author  string `json:"author" bson:"author"`
	Rating  int    `json:"rating" bson:"rating"`
	Comment string `json:"comment" bson:"comment"`
}

type Product struct {
	ID          string    `json:"id" bson:"_id"`
	SKU         string    `json:"sku" bson:"sku"`
	Name        string    `json:"name" bson:"name"`
	Description string    `json:"description" bson:"description"`
	Category    string    `json:"category" bson:"category"`
	Price       float64   `json:"price" bson:"price"`
	Stock       int       `json:"stock" bson:"stock"`
	WeightKg    float64   `json:"weight_kg" bson:"weight_kg"`
	ImageURL    string    `json:"image_url,omitempty" bson:"image_url,omitempty"`
	Reviews     []Review  `json:"reviews,omitempty" bson:"reviews,omitempty"`
	CreatedAt   time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" bson:"updated_at"`
}

type ProductInput struct {
	SKU         string  `json:"sku"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Category    string  `json:"category"`
	Price       float64 `json:"price"`
	Stock       int     `json:"stock"`
	WeightKg    float64 `json:"weight_kg"`
}

type ProductSearchParams struct {
	Query     string
	Category  string
	MinPrice  *float64
	MaxPrice  *float64
	MinWeight *float64
	MaxWeight *float64
	MinRating *int
	Page      int
	Limit     int
	InStock   *bool
}

type ProductSearchResult struct {
	Items      []Product `json:"items"`
	Total      int       `json:"total"`
	Page       int       `json:"page"`
	Limit      int       `json:"limit"`
	TotalPages int       `json:"total_pages"`
}

func ContainsDangerousMarkup(s string) bool {
	return scriptPattern.MatchString(s) || tagPattern.MatchString(s)
}

func CleanText(s string) string {
	cleaned := tagPattern.ReplaceAllString(s, "")
	cleaned = html.UnescapeString(cleaned)
	return strings.TrimSpace(cleaned)
}

func SanitizeProduct(in ProductInput) (ProductInput, error) {
	in.SKU = strings.TrimSpace(in.SKU)
	in.Name = CleanText(in.Name)
	in.Description = CleanText(in.Description)
	in.Category = CleanText(in.Category)
	if in.Category == "" {
		in.Category = DefaultCategory
	}
	if in.SKU == "" {
		return ProductInput{}, ErrSKURequired
	}
	if in.Name == "" {
		return ProductInput{}, ErrNameRequired
	}
	if ContainsDangerousMarkup(in.SKU) {
		return ProductInput{}, ErrSKUUnsafe
	}
	if in.Price < 0 {
		return ProductInput{}, ErrPriceInvalid
	}
	if in.Stock < 0 {
		return ProductInput{}, ErrStockInvalid
	}
	if in.WeightKg < 0 {
		return ProductInput{}, ErrWeightInvalid
	}
	return in, nil
}
