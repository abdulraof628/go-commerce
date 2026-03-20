package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"my-go-app/pkg/auth"
	"my-go-app/pkg/health"
	"my-go-app/pkg/logger"
	"my-go-app/services/api-gateway/config"
	"my-go-app/services/api-gateway/internal/middleware"
	"my-go-app/services/api-gateway/internal/proxy"

	"github.com/gorilla/mux"
	"go.uber.org/zap"
)

const version = "1.0.0"

func main() {
	log, err := logger.New("api-gateway")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to create logger: %v\n", err)
		os.Exit(1)
	}
	defer log.Sync()

	cfg := config.Load()

	jwtManager := auth.NewJWTManager(cfg.JWTSecret, 24*time.Hour)

	r := mux.NewRouter()

	// CORS
	r.Use(middleware.CORS([]string{"http://localhost:3000", "*"}))

	// Rate limiting
	rl := middleware.NewRateLimiter(100, time.Minute)
	r.Use(rl.Middleware)

	// Health check
	r.HandleFunc("/health", health.Handler("api-gateway", version))

	// Public routes (no auth required)
	r.PathPrefix("/api/v1/auth").Handler(proxy.NewReverseProxy(cfg.UserServiceURL, log))

	// Protected routes (auth required)
	protected := r.PathPrefix("/api/v1").Subrouter()
	protected.Use(middleware.Auth(jwtManager))
	protected.PathPrefix("/products").Handler(proxy.NewReverseProxy(cfg.ProductServiceURL, log))
	protected.PathPrefix("/orders").Handler(proxy.NewReverseProxy(cfg.OrderServiceURL, log))

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	go func() {
		log.Info("api gateway starting", zap.String("port", cfg.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("server failed", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
}
