package model

import "time"

type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "pending"
	OrderStatusConfirmed OrderStatus = "confirmed"
	OrderStatusPaid      OrderStatus = "paid"
	OrderStatusShipped   OrderStatus = "shipped"
	OrderStatusCancelled OrderStatus = "cancelled"
)

type Order struct {
	ID         string      `json:"id"`
	CustomerID string      `json:"customer_id"`
	Items      []OrderItem `json:"items"`
	Total      float64     `json:"total"`
	Status     OrderStatus `json:"status"`
	CreatedAt  time.Time   `json:"created_at"`
	UpdatedAt  time.Time   `json:"updated_at"`
}

type OrderItem struct {
	ProductID string  `json:"product_id"`
	Name      string  `json:"name"`
	Price     float64 `json:"price"`
	Quantity  int     `json:"quantity"`
}

type CreateOrderRequest struct {
	CustomerID string      `json:"customer_id"`
	Items      []OrderItem `json:"items"`
}

func (r *CreateOrderRequest) Validate() map[string]string {
	errors := make(map[string]string)
	if r.CustomerID == "" {
		errors["customer_id"] = "customer_id is required"
	}
	if len(r.Items) == 0 {
		errors["items"] = "at least one item is required"
	}
	for i, item := range r.Items {
		if item.ProductID == "" {
			errors["items"] = "product_id is required for all items"
		}
		if item.Quantity <= 0 {
			_ = i
			errors["items"] = "quantity must be greater than 0"
		}
	}
	return errors
}
