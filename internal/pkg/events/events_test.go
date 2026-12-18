package events

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestEnvelopeRoundTrip(t *testing.T) {
	env, err := NewEnvelope("e1", TypeTankCreated, "tank-1", time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), TankCreatedPayload{
		TankID: "tank-1", Name: "reef", ShardIndex: 1,
	})
	require.NoError(t, err)
	b, err := env.Bytes()
	require.NoError(t, err)
	got, err := Parse(b)
	require.NoError(t, err)
	require.Equal(t, env.Type, got.Type)
	p, err := DecodePayload[TankCreatedPayload](got)
	require.NoError(t, err)
	require.Equal(t, "reef", p.Name)
	topic, err := TopicFor(got.Type)
	require.NoError(t, err)
	require.Equal(t, TopicTankCreated, topic)
}

func TestNewEnvelopeValidation(t *testing.T) {
	_, err := NewEnvelope("", TypeTankCreated, "a", time.Now(), map[string]string{})
	require.Error(t, err)
	_, err = NewEnvelope("e", "", "a", time.Now(), map[string]string{})
	require.Error(t, err)
	_, err = NewEnvelope("e", TypeTaskDue, "", time.Now(), map[string]string{})
	require.Error(t, err)
}

func TestParseAndTopicErrors(t *testing.T) {
	_, err := Parse([]byte(`{`))
	require.Error(t, err)
	_, err = Parse([]byte(`{"type":"","aquarium_id":""}`))
	require.Error(t, err)
	_, err = TopicFor("nope")
	require.Error(t, err)
	topic, err := TopicFor(TypeTaskDue)
	require.NoError(t, err)
	require.Equal(t, TopicTaskDue, topic)
	topic, err = TopicFor(TypeTaskCompleted)
	require.NoError(t, err)
	require.Equal(t, TopicTaskCompleted, topic)
}

func TestDecodePayloadError(t *testing.T) {
	env := Envelope{Payload: []byte(`"x"`)}
	_, err := DecodePayload[TankCreatedPayload](env)
	require.Error(t, err)
}
