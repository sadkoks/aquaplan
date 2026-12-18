package kafka

import (
	"context"
	"log/slog"
	"time"

	"github.com/aquariumcare/planner/internal/pkg/events"
	kafkago "github.com/segmentio/kafka-go"
)

type Handler func(ctx context.Context, env events.Envelope) error

type Reader interface {
	ReadMessage(ctx context.Context) (kafkago.Message, error)
	Close() error
}

type Consumer struct {
	reader  Reader
	handler Handler
	log     *slog.Logger
}

func NewConsumer(brokers []string, group, topic string, handler Handler, log *slog.Logger) *Consumer {
	r := kafkago.NewReader(kafkago.ReaderConfig{
		Brokers:          brokers,
		GroupID:          group,
		Topic:            topic,
		MinBytes:         1,
		MaxBytes:         10e6,
		HeartbeatInterval: 3 * time.Second,
		SessionTimeout:    30 * time.Second,
		StartOffset:      kafkago.FirstOffset,
	})
	return NewConsumerWithReader(r, handler, log)
}

func NewConsumerWithReader(reader Reader, handler Handler, log *slog.Logger) *Consumer {
	if log == nil {
		log = slog.Default()
	}
	return &Consumer{reader: reader, handler: handler, log: log}
}

func (c *Consumer) Run(ctx context.Context) error {
	for {
		msg, err := c.reader.ReadMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			c.log.Error("kafka read", "error", err)
			continue
		}
		env, err := events.Parse(msg.Value)
		if err != nil {
			c.log.Error("kafka parse", "error", err)
			continue
		}
		if err := c.handler(ctx, env); err != nil {
			c.log.Error("kafka handle", "error", err, "type", env.Type, "aquarium_id", env.AquariumID)
		}
	}
}

func (c *Consumer) Close() error {
	if c.reader == nil {
		return nil
	}
	return c.reader.Close()
}
