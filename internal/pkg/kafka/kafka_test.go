package kafka

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/aquariumcare/planner/internal/pkg/events"
	kafkago "github.com/segmentio/kafka-go"
	"github.com/stretchr/testify/require"
)

type fakeWriter struct {
	msgs []kafkago.Message
	err  error
}

func (f *fakeWriter) WriteMessages(_ context.Context, msgs ...kafkago.Message) error {
	if f.err != nil {
		return f.err
	}
	f.msgs = append(f.msgs, msgs...)
	return nil
}
func (f *fakeWriter) Close() error { return nil }

type errCloser struct{ fakeWriter }

func (e *errCloser) Close() error { return errors.New("close") }

func TestKafkaPublisher(t *testing.T) {
	w := &fakeWriter{}
	p := NewPublisherWithWriters(map[string]Writer{events.TopicTankCreated: w})
	env, err := events.NewEnvelope("e", events.TypeTankCreated, "t1", time.Now(), events.TankCreatedPayload{TankID: "t1"})
	require.NoError(t, err)
	require.NoError(t, p.Publish(context.Background(), env))
	require.Len(t, w.msgs, 1)
	require.Equal(t, []byte("t1"), w.msgs[0].Key)
	require.NoError(t, p.Close())

	require.Error(t, p.Publish(context.Background(), events.Envelope{Type: "nope", AquariumID: "x"}))
	p2 := NewPublisherWithWriters(map[string]Writer{})
	require.Error(t, p2.Publish(context.Background(), env))

	bad := NewPublisherWithWriters(map[string]Writer{events.TopicTankCreated: &errCloser{}})
	require.Error(t, bad.Close())
}

func TestNewPublisherAndConsumerConstruct(t *testing.T) {
	p := NewPublisher([]string{"localhost:9092"})
	require.NotNil(t, p)
	require.NoError(t, p.Close())
	c := NewConsumer([]string{"localhost:9092"}, "g", events.TopicTaskCompleted, func(context.Context, events.Envelope) error { return nil }, nil)
	require.NoError(t, c.Close())
}

func TestMemoryPublisher(t *testing.T) {
	m := &MemoryPublisher{}
	env, _ := events.NewEnvelope("e", events.TypeTaskCompleted, "t", time.Now(), events.TaskCompletedPayload{TaskID: "1"})
	require.NoError(t, m.Publish(context.Background(), env))
	require.Len(t, m.Snapshot(), 1)
	require.NoError(t, m.Close())
	m.Err = errors.New("fail")
	require.Error(t, m.Publish(context.Background(), env))
	require.Error(t, m.Publish(context.Background(), events.Envelope{Type: "x"}))
}

type fakeReader struct {
	msgs []kafkago.Message
	i    int
}

func (f *fakeReader) ReadMessage(ctx context.Context) (kafkago.Message, error) {
	if f.i >= len(f.msgs) {
		<-ctx.Done()
		return kafkago.Message{}, ctx.Err()
	}
	m := f.msgs[f.i]
	f.i++
	return m, nil
}
func (f *fakeReader) Close() error { return nil }

func TestConsumerRun(t *testing.T) {
	env, _ := events.NewEnvelope("e", events.TypeTankCreated, "t", time.Now(), events.TankCreatedPayload{})
	b, _ := env.Bytes()
	r := &fakeReader{msgs: []kafkago.Message{
		{Value: []byte(`{`)},
		{Value: b},
	}}
	var handled []events.Envelope
	c := NewConsumerWithReader(r, func(_ context.Context, e events.Envelope) error {
		handled = append(handled, e)
		return errors.New("handled")
	}, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	err := c.Run(ctx)
	require.Error(t, err)
	require.Len(t, handled, 1)
	require.NoError(t, c.Close())
	require.NoError(t, NewConsumerWithReader(nil, nil, nil).Close())
}

func TestConsumerReadErrorContinues(t *testing.T) {
	r := &errReader{}
	c := NewConsumerWithReader(r, func(context.Context, events.Envelope) error { return nil }, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_ = c.Run(ctx)
}

type errReader struct{}

func (e *errReader) ReadMessage(ctx context.Context) (kafkago.Message, error) {
	select {
	case <-ctx.Done():
		return kafkago.Message{}, ctx.Err()
	case <-time.After(5 * time.Millisecond):
		return kafkago.Message{}, io.EOF
	}
}
func (e *errReader) Close() error { return nil }
