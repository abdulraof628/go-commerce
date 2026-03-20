package kafka

import (
	"context"
	"fmt"

	"github.com/segmentio/kafka-go"
	"go.uber.org/zap"
)

type MessageHandler func(key, value []byte) error

type Consumer struct {
	readers []*kafka.Reader
	logger  *zap.Logger
}

func NewConsumer(brokers, groupID string, topics []string, logger *zap.Logger) (*Consumer, error) {
	var readers []*kafka.Reader
	for _, topic := range topics {
		r := kafka.NewReader(kafka.ReaderConfig{
			Brokers:  []string{brokers},
			GroupID:  groupID,
			Topic:    topic,
			MinBytes: 1,
			MaxBytes: 10e6,
		})
		readers = append(readers, r)
	}

	if len(readers) == 0 {
		return nil, fmt.Errorf("no topics provided")
	}

	return &Consumer{readers: readers, logger: logger}, nil
}

func (c *Consumer) Start(ctx context.Context, handler MessageHandler) error {
	errCh := make(chan error, len(c.readers))

	for _, reader := range c.readers {
		go func(r *kafka.Reader) {
			errCh <- c.consume(ctx, r, handler)
		}(reader)
	}

	// Wait for first error or context cancellation
	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		c.logger.Info("consumer shutting down")
		return nil
	}
}

func (c *Consumer) consume(ctx context.Context, reader *kafka.Reader, handler MessageHandler) error {
	for {
		msg, err := reader.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			c.logger.Error("failed to fetch message", zap.Error(err))
			continue
		}

		if err := handler(msg.Key, msg.Value); err != nil {
			c.logger.Error("failed to handle message",
				zap.String("topic", msg.Topic),
				zap.Error(err),
			)
			continue
		}

		if err := reader.CommitMessages(ctx, msg); err != nil {
			c.logger.Error("failed to commit message", zap.Error(err))
		}
	}
}

func (c *Consumer) Close() {
	for _, r := range c.readers {
		r.Close()
	}
}
