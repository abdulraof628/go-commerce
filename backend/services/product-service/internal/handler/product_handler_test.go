package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"my-go-app/pkg/response"
	"my-go-app/services/product-service/internal/model"
	"my-go-app/services/product-service/internal/repository"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

func newTestHandler() (*ProductHandler, *repository.MockProductRepository) {
	mockRepo := new(repository.MockProductRepository)
	logger, _ := zap.NewDevelopment()
	handler := NewProductHandler(mockRepo, logger)
	return handler, mockRepo
}

func TestProductHandler_Create(t *testing.T) {
	h, mockRepo := newTestHandler()

	t.Run("successful creation", func(t *testing.T) {
		mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*model.Product")).
			Return(nil).Once()

		body := `{"name":"Widget","description":"A nice widget","price":9.99,"quantity":10}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/products", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()

		h.Create(rr, req)

		assert.Equal(t, http.StatusCreated, rr.Code)

		var resp response.APIResponse
		json.Unmarshal(rr.Body.Bytes(), &resp)
		assert.True(t, resp.Success)
		mockRepo.AssertExpectations(t)
	})

	t.Run("invalid body", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/products", bytes.NewBufferString("invalid"))
		rr := httptest.NewRecorder()

		h.Create(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})

	t.Run("validation error - missing name", func(t *testing.T) {
		body := `{"price":9.99,"quantity":10}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/products", bytes.NewBufferString(body))
		rr := httptest.NewRecorder()

		h.Create(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})
}

func TestProductHandler_GetByID(t *testing.T) {
	h, mockRepo := newTestHandler()

	t.Run("product found", func(t *testing.T) {
		product := &model.Product{
			ID:    "test-id",
			Name:  "Widget",
			Price: 9.99,
		}
		mockRepo.On("GetByID", mock.Anything, "test-id").Return(product, nil).Once()

		req := httptest.NewRequest(http.MethodGet, "/api/v1/products/test-id", nil)
		req = mux.SetURLVars(req, map[string]string{"id": "test-id"})
		rr := httptest.NewRecorder()

		h.GetByID(rr, req)

		assert.Equal(t, http.StatusOK, rr.Code)
		mockRepo.AssertExpectations(t)
	})

	t.Run("product not found", func(t *testing.T) {
		mockRepo.On("GetByID", mock.Anything, "missing-id").Return(nil, nil).Once()

		req := httptest.NewRequest(http.MethodGet, "/api/v1/products/missing-id", nil)
		req = mux.SetURLVars(req, map[string]string{"id": "missing-id"})
		rr := httptest.NewRecorder()

		h.GetByID(rr, req)

		assert.Equal(t, http.StatusNotFound, rr.Code)
		mockRepo.AssertExpectations(t)
	})
}

func TestProductHandler_List(t *testing.T) {
	h, mockRepo := newTestHandler()

	products := []model.Product{
		{ID: "1", Name: "Widget", Price: 9.99, CreatedAt: time.Now()},
		{ID: "2", Name: "Gadget", Price: 19.99, CreatedAt: time.Now()},
	}
	mockRepo.On("List", mock.Anything, 20, 0).Return(products, nil).Once()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/products", nil)
	rr := httptest.NewRecorder()

	h.List(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	mockRepo.AssertExpectations(t)
}

func TestProductHandler_Delete(t *testing.T) {
	h, mockRepo := newTestHandler()

	mockRepo.On("Delete", mock.Anything, "test-id").Return(nil).Once()

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/products/test-id", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "test-id"})
	rr := httptest.NewRecorder()

	h.Delete(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)
	mockRepo.AssertExpectations(t)
}
