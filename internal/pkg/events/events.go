package events

import (
	"encoding/json"
	"fmt"
	"time"
)

const (
	TypeTankCreated   = "tank.created"
	TypeTaskDue       = "task.due"
	TypeTaskCompleted = "task.completed"

	TopicTankCreated   = "aquarium.tank.created"
	TopicTaskDue       = "aquarium.task.due"
	TopicTaskCompleted = "aquarium.task.completed"
)

func TopicFor(eventType string) (string, error) {
	switch eventType {
	case TypeTankCreated:
		return TopicTankCreated, nil
	case TypeTaskDue:
		return TopicTaskDue, nil
	case TypeTaskCompleted:
		return TopicTaskCompleted, nil
	default:
		return "", fmt.Errorf("unknown event type %q", eventType)
	}
}

type Envelope struct {
	EventID    string          `json:"event_id"`
	Type       string          `json:"type"`
	AquariumID string          `json:"aquarium_id"`
	OccurredAt time.Time       `json:"occurred_at"`
	Payload    json.RawMessage `json:"payload"`
}

func NewEnvelope(eventID, eventType, aquariumID string, occurredAt time.Time, payload any) (Envelope, error) {
	if eventID == "" {
		return Envelope{}, fmt.Errorf("event_id is required")
	}
	if eventType == "" {
		return Envelope{}, fmt.Errorf("event type is required")
	}
	if aquariumID == "" {
		return Envelope{}, fmt.Errorf("aquarium_id is required")
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return Envelope{}, fmt.Errorf("marshal payload: %w", err)
	}
	return Envelope{
		EventID:    eventID,
		Type:       eventType,
		AquariumID: aquariumID,
		OccurredAt: occurredAt.UTC(),
		Payload:    raw,
	}, nil
}

func (e Envelope) Bytes() ([]byte, error) {
	return json.Marshal(e)
}

func Parse(data []byte) (Envelope, error) {
	var e Envelope
	if err := json.Unmarshal(data, &e); err != nil {
		return Envelope{}, fmt.Errorf("parse event: %w", err)
	}
	if e.Type == "" || e.AquariumID == "" {
		return Envelope{}, fmt.Errorf("event type and aquarium_id are required")
	}
	return e, nil
}

func DecodePayload[T any](e Envelope) (T, error) {
	var v T
	if err := json.Unmarshal(e.Payload, &v); err != nil {
		return v, fmt.Errorf("decode payload: %w", err)
	}
	return v, nil
}

type TankCreatedPayload struct {
	TankID       string  `json:"tank_id"`
	OwnerID      string  `json:"owner_id"`
	Name         string  `json:"name"`
	VolumeLiters float64 `json:"volume_liters"`
	TankType     string  `json:"tank_type"`
	ShardIndex   int     `json:"shard_index"`
}

type TaskDuePayload struct {
	TaskID     string `json:"task_id"`
	ScheduleID string `json:"schedule_id"`
	Kind       string `json:"kind"`
	DueAt      string `json:"due_at"`
	ShardIndex int    `json:"shard_index"`
}

type TaskCompletedPayload struct {
	TaskID      string `json:"task_id"`
	ScheduleID  string `json:"schedule_id"`
	Kind        string `json:"kind"`
	CompletedAt string `json:"completed_at"`
	Notes       string `json:"notes"`
	ShardIndex  int    `json:"shard_index"`
}
