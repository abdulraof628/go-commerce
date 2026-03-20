package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"my-go-app/pkg/health"
	"my-go-app/pkg/logger"
	"my-go-app/services/product-service/config"
	"my-go-app/services/product-service/internal/handler"
	"my-go-app/services/product-service/internal/middleware"
	"my-go-app/services/product-service/internal/repository"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
	"go.uber.org/zap"
)

const version = "1.0.0"

func main() {
	log, err := logger.New("product-service")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to create logger: %v\n", err)
		os.Exit(1)
	}
	defer log.Sync()

	cfg := config.Load()

	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		log.Fatal("failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		log.Fatal("failed to ping database", zap.Error(err))
	}

	repo := repository.NewPostgresProductRepo(db)
	h := handler.NewProductHandler(repo, log)

	r := mux.NewRouter()
	r.Use(middleware.Logging(log))

	r.HandleFunc("/health", health.Handler("product-service", version))

	api := r.PathPrefix("/api/v1").Subrouter()
	api.HandleFunc("/products", h.Create).Methods("POST")
	api.HandleFunc("/products", h.List).Methods("GET")
	api.HandleFunc("/products/{id}", h.GetByID).Methods("GET")
	api.HandleFunc("/products/{id}", h.Update).Methods("PUT")
	api.HandleFunc("/products/{id}", h.Delete).Methods("DELETE")

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		log.Info("product service starting", zap.String("port", cfg.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("server failed", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down server")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("server forced to shutdown", zap.Error(err))
	}
	log.Info("server stopped")
}
