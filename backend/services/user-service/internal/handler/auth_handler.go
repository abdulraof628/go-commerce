package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"my-go-app/pkg/auth"
	"my-go-app/pkg/response"
	"my-go-app/services/user-service/internal/model"
	"my-go-app/services/user-service/internal/repository"

	"go.uber.org/zap"
)

type AuthHandler struct {
	repo   repository.UserRepository
	jwt    *auth.JWTManager
	logger *zap.Logger
}

func NewAuthHandler(repo repository.UserRepository, jwtSecret string, logger *zap.Logger) *AuthHandler {
	return &AuthHandler{
		repo:   repo,
		jwt:    auth.NewJWTManager(jwtSecret, 24*time.Hour),
		logger: logger,
	}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req model.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if errors := req.Validate(); len(errors) > 0 {
		response.JSON(w, http.StatusBadRequest, errors)
		return
	}

	// Check if user already exists
	existing, err := h.repo.GetByEmail(r.Context(), req.Email)
	if err != nil {
		h.logger.Error("failed to check existing user", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	if existing != nil {
		response.Error(w, http.StatusConflict, "email already registered")
		return
	}

	// Hash password
	hash, salt, err := auth.HashPassword(req.Password)
	if err != nil {
		h.logger.Error("failed to hash password", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}

	user := &model.User{
		Email:        req.Email,
		Name:         req.Name,
		PasswordHash: hash,
		Salt:         salt,
	}

	if err := h.repo.Create(r.Context(), user); err != nil {
		h.logger.Error("failed to create user", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, "failed to create user")
		return
	}

	// Generate token
	token, err := h.jwt.Generate(user.ID, user.Email)
	if err != nil {
		h.logger.Error("failed to generate token", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}

	response.JSON(w, http.StatusCreated, model.AuthResponse{
		Token: token,
		User:  *user,
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req model.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if errors := req.Validate(); len(errors) > 0 {
		response.JSON(w, http.StatusBadRequest, errors)
		return
	}

	user, err := h.repo.GetByEmail(r.Context(), req.Email)
	if err != nil {
		h.logger.Error("failed to get user", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	if user == nil {
		response.Error(w, http.StatusUnauthorized, "invalid email or password")
		return
	}

	if !auth.VerifyPassword(req.Password, user.PasswordHash, user.Salt) {
		response.Error(w, http.StatusUnauthorized, "invalid email or password")
		return
	}

	token, err := h.jwt.Generate(user.ID, user.Email)
	if err != nil {
		h.logger.Error("failed to generate token", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}

	response.JSON(w, http.StatusOK, model.AuthResponse{
		Token: token,
		User:  *user,
	})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get("X-User-ID")
	if userID == "" {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	user, err := h.repo.GetByID(r.Context(), userID)
	if err != nil {
		h.logger.Error("failed to get user", zap.Error(err))
		response.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	if user == nil {
		response.Error(w, http.StatusNotFound, "user not found")
		return
	}

	response.JSON(w, http.StatusOK, user)
}
