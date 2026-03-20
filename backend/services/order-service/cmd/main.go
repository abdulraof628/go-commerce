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
	appkafka "my-go-app/pkg/kafka"
	"my-go-app/pkg/logger"
	"my-go-app/services/order-service/config"
	"my-go-app/services/order-service/internal/handler"
	"my-go-app/services/order-service/internal/repository"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
	"go.uber.org/zap"
)

const version = "1.0.0"

func main() {
	log, err := logger.New("order-service")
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

	if err := db.Ping(); err != nil {
		log.Fatal("failed to ping database", zap.Error(err))
	}

	producer, err := appkafka.NewProducer(cfg.KafkaBrokers)
	if err != nil {
		log.Fatal("failed to create kafka producer", zap.Error(err))
	}
	defer producer.Close()

	repo := repository.NewPostgresOrderRepo(db)
	h := handler.NewOrderHandler(repo, producer, log)

	r := mux.NewRouter()
	r.HandleFunc("/health", health.Handler("order-service", version))

	api := r.PathPrefix("/api/v1").Subrouter()
	api.HandleFunc("/orders", h.Create).Methods("POST")
	api.HandleFunc("/orders", h.ListByCustomer).Methods("GET")
	api.HandleFunc("/orders/{id}", h.GetByID).Methods("GET")

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	go func() {
		log.Info("order service starting", zap.String("port", cfg.Port))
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
}
