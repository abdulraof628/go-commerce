package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"my-go-app/pkg/response"
	"my-go-app/services/product-service/internal/model"
	"my-go-app/services/product-service/internal/repository"

	"github.com/gorilla/mux"
	"go.uber.org/zap"
)

type ProductHandler struct {
	repo   repository.ProductRepository
	logger *zap.Logger
}

func NewProductHandler(repo repository.ProductRepository, logger *zap.Logger) *ProductHandler {
	return &ProductHandler{repo: repo, logger: logger}
}

func (h *ProductHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req model.CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if errors := req.Validate(); len(errors) > 0 {
		response.JSON(w, http.StatusBadRequest, errors)
		return
	}

	product := &model.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Quantity:    req.Quantity,
	}

	if err := h.repo.Create(r.Context(), product); err != nil {
		h.logger.Error("failed to create product", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, "failed to create product")
		return
	}

	response.JSON(w, http.StatusCreated, product)
}

func (h *ProductHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	product, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		h.logger.Error("failed to get product", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, "failed to get product")
		return
	}
	if product == nil {
		response.Error(w, http.StatusNotFound, "product not found")
		return
	}

	response.JSON(w, http.StatusOK, product)
}

func (h *ProductHandler) List(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if limit <= 0 {
		limit = 20
	}

	products, err := h.repo.List(r.Context(), limit, offset)
	if err != nil {
		h.logger.Error("failed to list products", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, "failed to list products")
		return
	}

	response.JSON(w, http.StatusOK, products)
}

func (h *ProductHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	var req model.CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	product := &model.Product{
		ID:          id,
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Quantity:    req.Quantity,
	}

	if err := h.repo.Update(r.Context(), product); err != nil {
		h.logger.Error("failed to update product", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, "failed to update product")
		return
	}

	response.JSON(w, http.StatusOK, product)
}

func (h *ProductHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	if err := h.repo.Delete(r.Context(), id); err != nil {
		h.logger.Error("failed to delete product", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, "failed to delete product")
		return
	}

	response.JSON(w, http.StatusOK, map[string]string{"message": "product deleted"})
}
