package domain

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestValidateTank(t *testing.T) {
	ok := Tank{Name: "a", VolumeLiters: 10, OwnerID: "o", TankType: TankFreshwater}
	require.NoError(t, ValidateTank(ok))
	require.Error(t, ValidateTank(Tank{VolumeLiters: 10, OwnerID: "o", TankType: TankFreshwater}))
	require.Error(t, ValidateTank(Tank{Name: "a", OwnerID: "o", TankType: TankFreshwater}))
	require.Error(t, ValidateTank(Tank{Name: "a", VolumeLiters: 10, TankType: TankFreshwater}))
	require.Error(t, ValidateTank(Tank{Name: "a", VolumeLiters: 10, OwnerID: "o", TankType: "pond"}))
}

func TestValidateScheduleAndTask(t *testing.T) {
	now := time.Now()
	require.Error(t, ValidateSchedule(CareSchedule{Kind: KindFeeding, IntervalHours: 1, NextDueAt: now}))
	require.Error(t, ValidateSchedule(CareSchedule{TankID: "t", Kind: "x", IntervalHours: 1, NextDueAt: now}))
	require.Error(t, ValidateSchedule(CareSchedule{TankID: "t", Kind: KindFeeding, NextDueAt: now}))
	require.Error(t, ValidateSchedule(CareSchedule{TankID: "t", Kind: KindFeeding, IntervalHours: 1}))
	require.NoError(t, ValidateSchedule(CareSchedule{TankID: "t", Kind: KindFeeding, IntervalHours: 24, NextDueAt: now}))

	require.Error(t, ValidateTaskComplete(CareTask{}))
	require.Error(t, ValidateTaskComplete(CareTask{ID: "1", Status: TaskCompleted}))
	require.NoError(t, ValidateTaskComplete(CareTask{ID: "1", Status: TaskPending}))
}

func TestDefaultSchedulesAndNextDue(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	ds := DefaultSchedules("t", now)
	require.Len(t, ds, 2)
	kinds := map[string]bool{}
	for _, s := range ds {
		kinds[s.Kind] = true
		require.Equal(t, "t", s.TankID)
		require.True(t, s.Active)
	}
	require.True(t, kinds[KindFeeding] && kinds[KindWaterChange])
	require.Equal(t, now.Add(24*time.Hour), NextDue(now, 24))
	require.Equal(t, now.Add(24*time.Hour), NextDue(now, 0))
	require.Len(t, AllowedTankTypes(), 3)
	require.Len(t, AllowedKinds(), 2)
}
