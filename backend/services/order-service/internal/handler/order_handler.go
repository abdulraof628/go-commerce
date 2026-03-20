package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"my-go-app/pkg/kafka"
	"my-go-app/pkg/response"
	"my-go-app/services/order-service/internal/event"
	"my-go-app/services/order-service/internal/model"
	"my-go-app/services/order-service/internal/repository"

	"github.com/gorilla/mux"
	"go.uber.org/zap"
)

type OrderHandler struct {
	repo     repository.OrderRepository
	producer *kafka.Producer
	logger   *zap.Logger
}

func NewOrderHandler(repo repository.OrderRepository, producer *kafka.Producer, logger *zap.Logger) *OrderHandler {
	return &OrderHandler{repo: repo, producer: producer, logger: logger}
}

func (h *OrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if errors := req.Validate(); len(errors) > 0 {
		response.JSON(w, http.StatusBadRequest, errors)
		return
	}

	order := &model.Order{
		CustomerID: req.CustomerID,
		Items:      req.Items,
	}

	if err := h.repo.Create(r.Context(), order); err != nil {
		h.logger.Error("failed to create order", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, "failed to create order")
		return
	}

	// Publish order created event
	evt := event.OrderCreatedEvent{
		OrderID:    order.ID,
		CustomerID: order.CustomerID,
		Total:      order.Total,
		Timestamp:  time.Now(),
	}
	if err := h.producer.Publish(event.TopicOrderCreated, order.ID, evt); err != nil {
		h.logger.Error("failed to publish order created event", zap.Error(err))
	}

	response.JSON(w, http.StatusCreated, order)
}

func (h *OrderHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	order, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		h.logger.Error("failed to get order", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, "failed to get order")
		return
	}
	if order == nil {
		response.Error(w, http.StatusNotFound, "order not found")
		return
	}

	response.JSON(w, http.StatusOK, order)
}

func (h *OrderHandler) ListByCustomer(w http.ResponseWriter, r *http.Request) {
	customerID := r.URL.Query().Get("customer_id")
	if customerID == "" {
		response.Error(w, http.StatusBadRequest, "customer_id is required")
		return
	}

	orders, err := h.repo.ListByCustomer(r.Context(), customerID)
	if err != nil {
		h.logger.Error("failed to list orders", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, "failed to list orders")
		return
	}

	response.JSON(w, http.StatusOK, orders)
}
