package domain

import "errors"

const DefaultCategory = "Uncategorized"

var (
	ErrSKURequired     = errors.New("sku is required")
	ErrNameRequired    = errors.New("name is required")
	ErrSKUUnsafe       = errors.New("sku contains unsafe content")
	ErrPriceInvalid    = errors.New("price must be >= 0")
	ErrStockInvalid    = errors.New("stock must be >= 0")
	ErrWeightInvalid   = errors.New("weight_kg must be >= 0")
	ErrAddressRequired = errors.New("address is required")
	ErrDeliveryInvalid = errors.New("delivery time is not available")
)
