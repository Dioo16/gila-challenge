package domain

import "time"

type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "pending"
	OrderStatusPaid      OrderStatus = "paid"
	OrderStatusCancelled OrderStatus = "cancelled"
	OrderStatusExpired   OrderStatus = "expired"
	OrderStatusRefunded  OrderStatus = "refunded"
)

type PaymentProvider string

const (
	PaymentProviderFake   PaymentProvider = "fake"
	PaymentProviderStripe PaymentProvider = "stripe"
)

type CheckoutItem struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
}

type CheckoutRequest struct {
	Items          []CheckoutItem `json:"items"`
	CustomerEmail  string         `json:"customer_email"`
	IdempotencyKey string         `json:"idempotency_key"`
	DeliveryDays   int            `json:"delivery_days"`
	Address        Address        `json:"address"`
}

type OrderItem struct {
	ID        string  `json:"id" bson:"id"`
	ProductID string  `json:"product_id" bson:"product_id"`
	SKU       string  `json:"sku" bson:"sku"`
	Name      string  `json:"name" bson:"name"`
	Quantity  int     `json:"quantity" bson:"quantity"`
	UnitPrice float64 `json:"unit_price" bson:"unit_price"`
}

type Order struct {
	ID               string          `json:"id" bson:"_id"`
	UserID           string          `json:"user_id" bson:"user_id"`
	Status           OrderStatus     `json:"status" bson:"status"`
	PaymentProvider  PaymentProvider `json:"payment_provider" bson:"payment_provider"`
	PaymentSessionID string          `json:"payment_session_id,omitempty" bson:"payment_session_id,omitempty"`
	IdempotencyKey   string          `json:"idempotency_key" bson:"idempotency_key"`
	Subtotal         float64         `json:"subtotal" bson:"subtotal"`
	Shipping         float64         `json:"shipping" bson:"shipping"`
	ShippingTax      float64         `json:"shipping_tax" bson:"shipping_tax"`
	Total            float64         `json:"total" bson:"total"`
	DeliveryDays     int             `json:"delivery_days" bson:"delivery_days"`
	ArrivesAt        time.Time       `json:"arrives_at" bson:"arrives_at"`
	Address          Address         `json:"address" bson:"address"`
	RatedProductIDs  []string        `json:"rated_product_ids,omitempty" bson:"rated_product_ids,omitempty"`
	CustomerEmail    string          `json:"customer_email" bson:"customer_email"`
	Items            []OrderItem     `json:"items" bson:"items"`
	ExpiresAt        time.Time       `json:"expires_at" bson:"expires_at"`
	CreatedAt        time.Time       `json:"created_at" bson:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at" bson:"updated_at"`
}

type CheckoutResponse struct {
	Order       Order   `json:"order"`
	CheckoutURL *string `json:"checkout_url,omitempty"`
	Provider    string  `json:"provider"`
}

type CheckoutSession struct {
	URL       string
	SessionID string
}

type ReservedLine struct {
	Product   Product
	Quantity  int
	UnitPrice float64
}
