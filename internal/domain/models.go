package domain

import "time"

const (
	TankFreshwater = "freshwater"
	TankMarine     = "marine"
	TankBrackish   = "brackish"

	KindWaterChange = "water_change"
	KindFeeding     = "feeding"
	KindFilter      = "filter"
	KindTests       = "tests"

	TaskPending      = "pending"
	TaskDueNotified  = "due_notified"
	TaskCompleted    = "completed"
	TaskSkipped      = "skipped"
)

type Tank struct {
	ID           string        `json:"id"`
	OwnerID      string        `json:"owner_id"`
	Name         string        `json:"name"`
	VolumeLiters float64       `json:"volume_liters"`
	TankType     string        `json:"tank_type"`
	ShardIndex   int           `json:"shard_index"`
	CreatedAt    time.Time     `json:"created_at"`
	Inhabitants  []Inhabitant  `json:"inhabitants,omitempty"`
}

type Inhabitant struct {
	ID      string `json:"id"`
	TankID  string `json:"tank_id"`
	Species string `json:"species"`
	Count   int    `json:"count"`
	Notes   string `json:"notes,omitempty"`
}

type WaterParameters struct {
	ID            string    `json:"id"`
	TankID        string    `json:"tank_id"`
	MeasuredAt    time.Time `json:"measured_at"`
	PH            *float64  `json:"ph,omitempty"`
	TemperatureC  *float64  `json:"temperature_c,omitempty"`
	Ammonia       *float64  `json:"ammonia,omitempty"`
	Nitrite       *float64  `json:"nitrite,omitempty"`
	Nitrate       *float64  `json:"nitrate,omitempty"`
	KH            *float64  `json:"kh,omitempty"`
	GH            *float64  `json:"gh,omitempty"`
}

type CareSchedule struct {
	ID            string    `json:"id"`
	TankID        string    `json:"tank_id"`
	Kind          string    `json:"kind"`
	IntervalHours int       `json:"interval_hours"`
	NextDueAt     time.Time `json:"next_due_at"`
	Active        bool      `json:"active"`
	CreatedAt     time.Time `json:"created_at"`
	ShardIndex    int       `json:"shard_index"`
}

type CareTask struct {
	ID          string     `json:"id"`
	ScheduleID  string     `json:"schedule_id"`
	TankID      string     `json:"tank_id"`
	Kind        string     `json:"kind"`
	DueAt       time.Time  `json:"due_at"`
	Status      string     `json:"status"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	Notes       string     `json:"notes,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	ShardIndex  int        `json:"shard_index"`
}

func AllowedTankTypes() map[string]struct{} {
	return map[string]struct{}{
		TankFreshwater: {},
		TankMarine:     {},
		TankBrackish:   {},
	}
}

func AllowedKinds() map[string]struct{} {
	return map[string]struct{}{
		KindWaterChange: {},
		KindFeeding:     {},
		KindFilter:      {},
		KindTests:       {},
	}
}
