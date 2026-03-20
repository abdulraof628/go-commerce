package notifier

import "go.uber.org/zap"

type Notifier interface {
	SendOrderConfirmation(orderID, customerID string, total float64) error
	SendOrderStatusUpdate(orderID, status string) error
}

type LogNotifier struct {
	logger *zap.Logger
}

func NewLogNotifier(logger *zap.Logger) *LogNotifier {
	return &LogNotifier{logger: logger}
}

func (n *LogNotifier) SendOrderConfirmation(orderID, customerID string, total float64) error {
	n.logger.Info("sending order confirmation",
		zap.String("order_id", orderID),
		zap.String("customer_id", customerID),
		zap.Float64("total", total),
	)
	return nil
}

func (n *LogNotifier) SendOrderStatusUpdate(orderID, status string) error {
	n.logger.Info("sending order status update",
		zap.String("order_id", orderID),
		zap.String("status", status),
	)
	return nil
}
