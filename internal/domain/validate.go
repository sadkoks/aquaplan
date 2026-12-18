package domain

import (
	"fmt"
	"strings"
	"time"
)

func ValidateTank(t Tank) error {
	if strings.TrimSpace(t.Name) == "" {
		return fmt.Errorf("name is required")
	}
	if t.VolumeLiters <= 0 {
		return fmt.Errorf("volume_liters must be > 0")
	}
	if strings.TrimSpace(t.OwnerID) == "" {
		return fmt.Errorf("owner_id is required")
	}
	if _, ok := AllowedTankTypes()[t.TankType]; !ok {
		return fmt.Errorf("invalid tank_type %q", t.TankType)
	}
	return nil
}

func ValidateInhabitant(in Inhabitant) error {
	if strings.TrimSpace(in.TankID) == "" {
		return fmt.Errorf("tank_id is required")
	}
	if strings.TrimSpace(in.Species) == "" {
		return fmt.Errorf("species is required")
	}
	if in.Count <= 0 {
		return fmt.Errorf("count must be > 0")
	}
	return nil
}

func ValidateParameters(p WaterParameters) error {
	if strings.TrimSpace(p.TankID) == "" {
		return fmt.Errorf("tank_id is required")
	}
	if p.MeasuredAt.IsZero() {
		return fmt.Errorf("measured_at is required")
	}
	if p.PH != nil && (*p.PH < 0 || *p.PH > 14) {
		return fmt.Errorf("invalid ph")
	}
	return nil
}

func ValidateSchedule(s CareSchedule) error {
	if strings.TrimSpace(s.TankID) == "" {
		return fmt.Errorf("tank_id is required")
	}
	if _, ok := AllowedKinds()[s.Kind]; !ok {
		return fmt.Errorf("invalid kind %q", s.Kind)
	}
	if s.IntervalHours <= 0 {
		return fmt.Errorf("interval_hours must be > 0")
	}
	if s.NextDueAt.IsZero() {
		return fmt.Errorf("next_due_at is required")
	}
	return nil
}

func ValidateTaskComplete(task CareTask) error {
	if task.ID == "" {
		return fmt.Errorf("task_id is required")
	}
	if task.Status == TaskCompleted {
		return fmt.Errorf("task already completed")
	}
	return nil
}

func DefaultSchedules(tankID string, now time.Time) []CareSchedule {
	templates := []struct {
		kind     string
		interval int
	}{
		{KindFeeding, 24},
		{KindWaterChange, 24 * 7},
		{KindTests, 24 * 7},
		{KindFilter, 24 * 30},
	}
	out := make([]CareSchedule, 0, len(templates))
	for _, t := range templates {
		out = append(out, CareSchedule{
			TankID:        tankID,
			Kind:          t.kind,
			IntervalHours: t.interval,
			NextDueAt:     now.Add(time.Duration(t.interval) * time.Hour),
			Active:        true,
			CreatedAt:     now,
		})
	}
	return out
}

func NextDue(from time.Time, intervalHours int) time.Time {
	if intervalHours <= 0 {
		intervalHours = 24
	}
	return from.UTC().Add(time.Duration(intervalHours) * time.Hour)
}
