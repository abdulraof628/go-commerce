package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	appkafka "my-go-app/pkg/kafka"
	"my-go-app/pkg/logger"
	"my-go-app/services/notification-service/config"
	"my-go-app/services/notification-service/internal/consumer"
	"my-go-app/services/notification-service/internal/notifier"

	"go.uber.org/zap"
)

func main() {
	log, err := logger.New("notification-service")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to create logger: %v\n", err)
		os.Exit(1)
	}
	defer log.Sync()

	cfg := config.Load()

	n := notifier.NewLogNotifier(log)
	orderConsumer := consumer.NewOrderConsumer(n, log)

	topics := []string{"order.created", "order.updated"}
	kafkaConsumer, err := appkafka.NewConsumer(cfg.KafkaBrokers, cfg.KafkaGroupID, topics, log)
	if err != nil {
		log.Fatal("failed to create kafka consumer", zap.Error(err))
	}
	defer kafkaConsumer.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
		<-quit
		log.Info("shutting down notification service")
		cancel()
	}()

	log.Info("notification service starting")
	if err := kafkaConsumer.Start(ctx, orderConsumer.HandleMessage); err != nil {
		log.Fatal("consumer failed", zap.Error(err))
	}
}
