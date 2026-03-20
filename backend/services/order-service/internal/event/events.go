package event

import "time"

const (
	TopicOrderCreated = "order.created"
	TopicOrderUpdated = "order.updated"
	TopicPaymentCompleted = "payment.completed"
)

type OrderCreatedEvent struct {
	OrderID    string  `json:"order_id"`
	CustomerID string  `json:"customer_id"`
	Total      float64 `json:"total"`
	Timestamp  time.Time `json:"timestamp"`
}

type OrderUpdatedEvent struct {
	OrderID   string `json:"order_id"`
	Status    string `json:"status"`
	Timestamp time.Time `json:"timestamp"`
}
