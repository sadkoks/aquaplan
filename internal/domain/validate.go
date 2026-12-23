package domain

import (
	"fmt"
	"strings"
	"time"
)

func ValidateTank(t Tank) error {
	if strings.TrimSpace(t.Name) == "" {
		return fmt.Errorf("укажите название")
	}
	if t.VolumeLiters <= 0 {
		return fmt.Errorf("объём должен быть больше 0")
	}
	if strings.TrimSpace(t.OwnerID) == "" {
		return fmt.Errorf("укажите владельца")
	}
	if _, ok := AllowedTankTypes()[t.TankType]; !ok {
		return fmt.Errorf("недопустимый тип аквариума %q", t.TankType)
	}
	return nil
}

func ValidateSchedule(s CareSchedule) error {
	if strings.TrimSpace(s.TankID) == "" {
		return fmt.Errorf("укажите идентификатор аквариума")
	}
	if _, ok := AllowedKinds()[s.Kind]; !ok {
		return fmt.Errorf("недопустимый вид ухода %q", s.Kind)
	}
	if s.IntervalHours <= 0 {
		return fmt.Errorf("интервал должен быть больше 0")
	}
	if s.NextDueAt.IsZero() {
		return fmt.Errorf("укажите дату следующего ухода")
	}
	return nil
}

func ValidateTaskComplete(task CareTask) error {
	if task.ID == "" {
		return fmt.Errorf("укажите идентификатор задачи")
	}
	if task.Status == TaskCompleted {
		return fmt.Errorf("задача уже выполнена")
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
