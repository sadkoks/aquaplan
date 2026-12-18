package kafka

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/aquariumcare/planner/internal/pkg/events"
	kafkago "github.com/segmentio/kafka-go"
)

type Publisher interface {
	Publish(ctx context.Context, env events.Envelope) error
	Close() error
}

type Writer interface {
	WriteMessages(ctx context.Context, msgs ...kafkago.Message) error
	Close() error
}

type KafkaPublisher struct {
	writers map[string]Writer
	mu      sync.Mutex
}

func NewPublisher(brokers []string) *KafkaPublisher {
	topics := []string{
		events.TopicTankCreated,
		events.TopicTaskDue,
		events.TopicTaskCompleted,
	}
	writers := make(map[string]Writer, len(topics))
	for _, topic := range topics {
		w := &kafkago.Writer{
			Addr:                   kafkago.TCP(brokers...),
			Topic:                  topic,
			Balancer:               &kafkago.Hash{},
			RequiredAcks:           kafkago.RequireOne,
			AllowAutoTopicCreation: true,
			WriteTimeout:           10 * time.Second,
			ReadTimeout:            10 * time.Second,
			BatchTimeout:           200 * time.Millisecond,
		}
		writers[topic] = w
	}
	return &KafkaPublisher{writers: writers}
}

func NewPublisherWithWriters(writers map[string]Writer) *KafkaPublisher {
	return &KafkaPublisher{writers: writers}
}

func (p *KafkaPublisher) Publish(ctx context.Context, env events.Envelope) error {
	topic, err := events.TopicFor(env.Type)
	if err != nil {
		return err
	}
	body, err := env.Bytes()
	if err != nil {
		return err
	}
	p.mu.Lock()
	w, ok := p.writers[topic]
	p.mu.Unlock()
	if !ok {
		return fmt.Errorf("no kafka writer for topic %s", topic)
	}
	return w.WriteMessages(ctx, kafkago.Message{
		Key:   []byte(env.AquariumID),
		Value: body,
	})
}

func (p *KafkaPublisher) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	var first error
	for _, w := range p.writers {
		if err := w.Close(); err != nil && first == nil {
			first = err
		}
	}
	return first
}

type MemoryPublisher struct {
	mu     sync.Mutex
	Events []events.Envelope
	Err    error
}

func (m *MemoryPublisher) Publish(_ context.Context, env events.Envelope) error {
	if m.Err != nil {
		return m.Err
	}
	if _, err := events.TopicFor(env.Type); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Events = append(m.Events, env)
	return nil
}

func (m *MemoryPublisher) Close() error { return nil }

func (m *MemoryPublisher) Snapshot() []events.Envelope {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]events.Envelope, len(m.Events))
	copy(out, m.Events)
	return out
}
