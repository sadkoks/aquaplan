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

func TestValidateInhabitantAndParams(t *testing.T) {
	require.Error(t, ValidateInhabitant(Inhabitant{Species: "x", Count: 1}))
	require.Error(t, ValidateInhabitant(Inhabitant{TankID: "t", Count: 1}))
	require.Error(t, ValidateInhabitant(Inhabitant{TankID: "t", Species: "x"}))
	require.NoError(t, ValidateInhabitant(Inhabitant{TankID: "t", Species: "x", Count: 1}))

	badPH := 15.0
	require.Error(t, ValidateParameters(WaterParameters{TankID: "t", MeasuredAt: time.Now(), PH: &badPH}))
	require.Error(t, ValidateParameters(WaterParameters{MeasuredAt: time.Now()}))
	require.Error(t, ValidateParameters(WaterParameters{TankID: "t"}))
	ph := 7.0
	require.NoError(t, ValidateParameters(WaterParameters{TankID: "t", MeasuredAt: time.Now(), PH: &ph}))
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
	require.Len(t, ds, 4)
	kinds := map[string]bool{}
	for _, s := range ds {
		kinds[s.Kind] = true
		require.Equal(t, "t", s.TankID)
		require.True(t, s.Active)
	}
	require.True(t, kinds[KindFeeding] && kinds[KindWaterChange] && kinds[KindFilter] && kinds[KindTests])
	require.Equal(t, now.Add(24*time.Hour), NextDue(now, 24))
	require.Equal(t, now.Add(24*time.Hour), NextDue(now, 0))
	require.Len(t, AllowedTankTypes(), 3)
	require.Len(t, AllowedKinds(), 4)
}
