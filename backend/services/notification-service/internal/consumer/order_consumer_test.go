package consumer

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

type MockNotifier struct {
	mock.Mock
}

func (m *MockNotifier) SendOrderConfirmation(orderID, customerID string, total float64) error {
	args := m.Called(orderID, customerID, total)
	return args.Error(0)
}

func (m *MockNotifier) SendOrderStatusUpdate(orderID, status string) error {
	args := m.Called(orderID, status)
	return args.Error(0)
}

func TestOrderConsumer_HandleMessage_OrderCreated(t *testing.T) {
	mockNotifier := new(MockNotifier)
	logger, _ := zap.NewDevelopment()
	c := NewOrderConsumer(mockNotifier, logger)

	evt := OrderEvent{
		OrderID:    "order-1",
		CustomerID: "cust-1",
		Total:      29.99,
	}
	data, _ := json.Marshal(evt)

	mockNotifier.On("SendOrderConfirmation", "order-1", "cust-1", 29.99).Return(nil)

	err := c.HandleMessage([]byte("order-1"), data)

	assert.NoError(t, err)
	mockNotifier.AssertExpectations(t)
}

func TestOrderConsumer_HandleMessage_StatusUpdate(t *testing.T) {
	mockNotifier := new(MockNotifier)
	logger, _ := zap.NewDevelopment()
	c := NewOrderConsumer(mockNotifier, logger)

	evt := OrderEvent{
		OrderID: "order-1",
		Status:  "shipped",
	}
	data, _ := json.Marshal(evt)

	mockNotifier.On("SendOrderStatusUpdate", "order-1", "shipped").Return(nil)

	err := c.HandleMessage([]byte("order-1"), data)

	assert.NoError(t, err)
	mockNotifier.AssertExpectations(t)
}

func TestOrderConsumer_HandleMessage_InvalidJSON(t *testing.T) {
	mockNotifier := new(MockNotifier)
	logger, _ := zap.NewDevelopment()
	c := NewOrderConsumer(mockNotifier, logger)

	err := c.HandleMessage([]byte("key"), []byte("invalid json"))

	assert.Error(t, err)
}
