package kafka

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/segmentio/kafka-go"
)

type Producer struct {
	writers map[string]*kafka.Writer
	brokers []string
}

func NewProducer(brokers string) (*Producer, error) {
	return &Producer{
		writers: make(map[string]*kafka.Writer),
		brokers: []string{brokers},
	}, nil
}

func (p *Producer) getWriter(topic string) *kafka.Writer {
	if w, ok := p.writers[topic]; ok {
		return w
	}
	w := &kafka.Writer{
		Addr:         kafka.TCP(p.brokers...),
		Topic:        topic,
		Balancer:     &kafka.LeastBytes{},
		RequiredAcks: kafka.RequireAll,
		MaxAttempts:  3,
	}
	p.writers[topic] = w
	return w
}

func (p *Producer) Publish(topic string, key string, value interface{}) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	w := p.getWriter(topic)
	return w.WriteMessages(context.Background(), kafka.Message{
		Key:   []byte(key),
		Value: data,
	})
}

func (p *Producer) Close() {
	for _, w := range p.writers {
		w.Close()
	}
}
