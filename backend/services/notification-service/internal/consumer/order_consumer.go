package consumer

import (
	"encoding/json"
	"fmt"

	"my-go-app/services/notification-service/internal/notifier"

	"go.uber.org/zap"
)

type OrderEvent struct {
	OrderID    string  `json:"order_id"`
	CustomerID string  `json:"customer_id"`
	Total      float64 `json:"total"`
	Status     string  `json:"status"`
}

type OrderConsumer struct {
	notifier notifier.Notifier
	logger   *zap.Logger
}

func NewOrderConsumer(n notifier.Notifier, logger *zap.Logger) *OrderConsumer {
	return &OrderConsumer{notifier: n, logger: logger}
}

func (c *OrderConsumer) HandleMessage(key, value []byte) error {
	var evt OrderEvent
	if err := json.Unmarshal(value, &evt); err != nil {
		return fmt.Errorf("failed to unmarshal event: %w", err)
	}

	c.logger.Info("received order event", zap.String("order_id", evt.OrderID))

	if evt.CustomerID != "" {
		return c.notifier.SendOrderConfirmation(evt.OrderID, evt.CustomerID, evt.Total)
	}
	if evt.Status != "" {
		return c.notifier.SendOrderStatusUpdate(evt.OrderID, evt.Status)
	}

	return nil
}
