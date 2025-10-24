package example

import "time"

// OrderItem represents the order_items table.
type OrderItem struct {
	ID           int64  `json:"id"`
	OrderId      int64  `json:"order_id"`
	SKU          string `json:"sku"`
	InternalNote string
}

// ApiKey represents the api_keys table.
type ApiKey struct {
	ApiKey string `json:"api_key"`
}

// Product represents the products table.
type Product struct {
	ID          string
	Name        string
	Price       float64
	IsAvailable bool
	CreatedAt   time.Time
}
