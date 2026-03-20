package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"my-go-app/pkg/health"
	"my-go-app/services/product-service/internal/model"
	"my-go-app/services/product-service/internal/repository"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

// Integration-style test that exercises the full HTTP routing stack
func setupProductRouter() (*mux.Router, *repository.MockProductRepository) {
	mockRepo := new(repository.MockProductRepository)
	logger, _ := zap.NewDevelopment()
	h := NewProductHandler(mockRepo, logger)

	r := mux.NewRouter()
	r.HandleFunc("/health", health.Handler("product-service", "test"))

	api := r.PathPrefix("/api/v1").Subrouter()
	api.HandleFunc("/products", h.Create).Methods("POST")
	api.HandleFunc("/products", h.List).Methods("GET")
	api.HandleFunc("/products/{id}", h.GetByID).Methods("GET")
	api.HandleFunc("/products/{id}", h.Update).Methods("PUT")
	api.HandleFunc("/products/{id}", h.Delete).Methods("DELETE")

	return r, mockRepo
}

func TestProductAPI_FullCRUDFlow(t *testing.T) {
	router, mockRepo := setupProductRouter()
	server := httptest.NewServer(router)
	defer server.Close()

	client := server.Client()

	// 1. Health check
	t.Run("health check", func(t *testing.T) {
		resp, err := client.Get(server.URL + "/health")
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)

		var status health.Status
		json.NewDecoder(resp.Body).Decode(&status)
		resp.Body.Close()
		assert.Equal(t, "healthy", status.Status)
	})

	// 2. Create product
	t.Run("create product", func(t *testing.T) {
		mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*model.Product")).
			Run(func(args mock.Arguments) {
				p := args.Get(1).(*model.Product)
				p.ID = "created-id"
			}).
			Return(nil).Once()

		body := `{"name":"Integration Widget","description":"Test product","price":29.99,"quantity":50}`
		resp, err := client.Post(
			server.URL+"/api/v1/products",
			"application/json",
			bytes.NewBufferString(body),
		)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)
		resp.Body.Close()
		mockRepo.AssertExpectations(t)
	})

	// 3. Get product by ID
	t.Run("get product by ID", func(t *testing.T) {
		product := &model.Product{
			ID:    "created-id",
			Name:  "Integration Widget",
			Price: 29.99,
		}
		mockRepo.On("GetByID", mock.Anything, "created-id").Return(product, nil).Once()

		resp, err := client.Get(server.URL + "/api/v1/products/created-id")
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		resp.Body.Close()
		mockRepo.AssertExpectations(t)
	})

	// 4. List products
	t.Run("list products", func(t *testing.T) {
		products := []model.Product{
			{ID: "1", Name: "Widget A", Price: 9.99},
			{ID: "2", Name: "Widget B", Price: 19.99},
		}
		mockRepo.On("List", mock.Anything, 20, 0).Return(products, nil).Once()

		resp, err := client.Get(server.URL + "/api/v1/products")
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		resp.Body.Close()
		mockRepo.AssertExpectations(t)
	})

	// 5. Update product
	t.Run("update product", func(t *testing.T) {
		mockRepo.On("Update", mock.Anything, mock.AnythingOfType("*model.Product")).Return(nil).Once()

		body := `{"name":"Updated Widget","description":"Updated","price":39.99,"quantity":100}`
		req, _ := http.NewRequest(http.MethodPut, server.URL+"/api/v1/products/created-id", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		resp.Body.Close()
		mockRepo.AssertExpectations(t)
	})

	// 6. Delete product
	t.Run("delete product", func(t *testing.T) {
		mockRepo.On("Delete", mock.Anything, "created-id").Return(nil).Once()

		req, _ := http.NewRequest(http.MethodDelete, server.URL+"/api/v1/products/created-id", nil)
		resp, err := client.Do(req)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusOK, resp.StatusCode)
		resp.Body.Close()
		mockRepo.AssertExpectations(t)
	})

	// 7. Get non-existent product
	t.Run("get non-existent product returns 404", func(t *testing.T) {
		mockRepo.On("GetByID", mock.Anything, "non-existent").Return(nil, nil).Once()

		resp, err := client.Get(server.URL + "/api/v1/products/non-existent")
		assert.NoError(t, err)
		assert.Equal(t, http.StatusNotFound, resp.StatusCode)
		resp.Body.Close()
	})

	// 8. Create product with invalid data
	t.Run("create product with invalid data returns 400", func(t *testing.T) {
		body := `{"description":"missing name and price"}`
		resp, err := client.Post(
			server.URL+"/api/v1/products",
			"application/json",
			bytes.NewBufferString(body),
		)
		assert.NoError(t, err)
		assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
		resp.Body.Close()
	})
}

func TestProductAPI_Pagination(t *testing.T) {
	router, mockRepo := setupProductRouter()
	server := httptest.NewServer(router)
	defer server.Close()

	products := []model.Product{
		{ID: "3", Name: "Widget C", Price: 5.99},
	}
	mockRepo.On("List", mock.Anything, 5, 10).Return(products, nil).Once()

	resp, err := server.Client().Get(fmt.Sprintf("%s/api/v1/products?limit=5&offset=10", server.URL))
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
	resp.Body.Close()
	mockRepo.AssertExpectations(t)
}
