package schedule

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/aquariumcare/planner/internal/domain"
	"github.com/aquariumcare/planner/internal/pkg/cache"
	"github.com/aquariumcare/planner/internal/pkg/clock"
	"github.com/aquariumcare/planner/internal/pkg/events"
	kafkax "github.com/aquariumcare/planner/internal/pkg/kafka"
	"github.com/aquariumcare/planner/internal/pkg/shard"
	"github.com/stretchr/testify/require"
)

func setup(t *testing.T) (*Service, *MemoryRepository, *kafkax.MemoryPublisher, string) {
	t.Helper()
	r := shard.MustRouter(2)
	tankID := "tank-aaaa-0000-4000-8000-000000000000"
	for i := 0; i < 1000 && r.Index(tankID) != 0; i++ {
		tankID = "tank-" + string(rune('a'+i%26)) + "-0000-4000-8000-000000000000"
	}
	repo := NewMemoryRepository(r)
	pub := &kafkax.MemoryPublisher{}
	now := time.Date(2026, 3, 1, 8, 0, 0, 0, time.UTC)
	tanks := MemoryTankClient{Tanks: map[string]domain.Tank{
		tankID: {ID: tankID, Name: "Nano", OwnerID: "demo", VolumeLiters: 40, TankType: domain.TankFreshwater},
	}}
	svc := NewService(repo, tanks, KafkaTaskPublisher{Pub: pub, IDs: func() string { return "e" }, Now: func() time.Time { return now }}, r, clock.Fixed{T: now}, nil, time.Minute)
	return svc, repo, pub, tankID
}

func TestCreateScheduleCallsGRPCAndShards(t *testing.T) {
	svc, _, _, tankID := setup(t)
	ctx := context.Background()
	s, err := svc.CreateSchedule(ctx, domain.CareSchedule{TankID: tankID, Kind: domain.KindFeeding, IntervalHours: 24})
	require.NoError(t, err)
	require.Equal(t, 0, s.ShardIndex)
	list, err := svc.ListSchedules(ctx, tankID)
	require.NoError(t, err)
	require.Len(t, list, 1)
	tasks, err := svc.ListTasks(ctx, tankID, nil)
	require.NoError(t, err)
	require.Len(t, tasks, 1)
}

func TestCreateScheduleMissingTank(t *testing.T) {
	svc, _, _, _ := setup(t)
	_, err := svc.CreateSchedule(context.Background(), domain.CareSchedule{TankID: "missing", Kind: domain.KindFeeding, IntervalHours: 24, NextDueAt: time.Now()})
	require.Error(t, err)
}

func TestHandleTankCreatedDefaults(t *testing.T) {
	svc, _, _, tankID := setup(t)
	require.NoError(t, svc.HandleTankCreated(context.Background(), tankID))
	list, err := svc.ListSchedules(context.Background(), tankID)
	require.NoError(t, err)
	require.Len(t, list, 4)
	require.NoError(t, svc.HandleTankCreated(context.Background(), tankID))
	list, err = svc.ListSchedules(context.Background(), tankID)
	require.NoError(t, err)
	require.Len(t, list, 4)
	require.Error(t, svc.HandleTankCreated(context.Background(), ""))
}

func TestCompleteAndHistoryAndReminders(t *testing.T) {
	svc, repo, pub, tankID := setup(t)
	ctx := context.Background()
	now := time.Date(2026, 3, 1, 8, 0, 0, 0, time.UTC)
	s, err := svc.CreateSchedule(ctx, domain.CareSchedule{
		TankID: tankID, Kind: domain.KindTests, IntervalHours: 1, NextDueAt: now.Add(-time.Hour),
	})
	require.NoError(t, err)
	_ = s
	tasks, err := svc.ListTasks(ctx, tankID, []string{domain.TaskPending})
	require.NoError(t, err)
	require.Len(t, tasks, 1)
	due, err := svc.Reminders(ctx, tankID)
	require.NoError(t, err)
	require.Len(t, due, 1)
	allDue, err := svc.Reminders(ctx, "")
	require.NoError(t, err)
	require.NotEmpty(t, allDue)

	notified, err := svc.ScanDue(ctx)
	require.NoError(t, err)
	require.Len(t, notified, 1)
	require.Equal(t, events.TypeTaskDue, pub.Snapshot()[0].Type)

	done, err := svc.CompleteTask(ctx, tankID, tasks[0].ID, "сделано")
	require.NoError(t, err)
	require.Equal(t, domain.TaskCompleted, done.Status)
	hist, err := svc.History(ctx, tankID)
	require.NoError(t, err)
	require.Len(t, hist, 1)
	got, err := svc.GetTask(ctx, tankID, tasks[0].ID)
	require.NoError(t, err)
	require.Equal(t, domain.TaskCompleted, got.Status)

	_, err = svc.CompleteTask(ctx, tankID, tasks[0].ID, "")
	require.Error(t, err)
	_, err = svc.CompleteTask(ctx, tankID, "", "")
	require.Error(t, err)
	_, err = svc.ListSchedules(ctx, "")
	require.Error(t, err)
	_, err = svc.ListTasks(ctx, "", nil)
	require.Error(t, err)
	_, err = svc.History(ctx, "")
	require.Error(t, err)
	_ = repo
}

func TestScanDuePublishError(t *testing.T) {
	r := shard.MustRouter(2)
	repo := NewMemoryRepository(r)
	pub := &kafkax.MemoryPublisher{Err: errors.New("down")}
	now := time.Now().UTC()
	svc := NewService(repo, MemoryTankClient{Tanks: map[string]domain.Tank{"t": {ID: "t"}}}, KafkaTaskPublisher{Pub: pub}, r, clock.Fixed{T: now}, nil, time.Minute)
	require.NoError(t, repo.CreateTask(context.Background(), domain.CareTask{
		ID: "1", TankID: "t", ScheduleID: "s", Kind: domain.KindFeeding, DueAt: now.Add(-time.Minute), Status: domain.TaskPending, CreatedAt: now,
	}))
	_, err := svc.ScanDue(context.Background())
	require.Error(t, err)
}

func TestParseStatusesAndPublisher(t *testing.T) {
	require.Nil(t, ParseStatuses(" "))
	require.Equal(t, []string{"a", "b"}, ParseStatuses("a, b"))
	pub := &kafkax.MemoryPublisher{}
	p := KafkaTaskPublisher{Pub: pub}
	now := time.Now()
	task := domain.CareTask{ID: "1", TankID: "t", ScheduleID: "s", Kind: domain.KindFilter, DueAt: now, CompletedAt: &now, ShardIndex: 1}
	require.NoError(t, p.PublishTaskDue(context.Background(), task))
	require.NoError(t, p.PublishTaskCompleted(context.Background(), task))
	require.Len(t, pub.Snapshot(), 2)
}

func TestMemRepoLookups(t *testing.T) {
	r := shard.MustRouter(2)
	repo := NewMemoryRepository(r)
	ctx := context.Background()
	id := "zzzzzz-0000-4000-8000-000000000000"
	require.NoError(t, repo.CreateSchedule(ctx, domain.CareSchedule{ID: "s1", TankID: id, Kind: domain.KindFilter, IntervalHours: 10, NextDueAt: time.Now(), Active: true}))
	s, err := repo.GetSchedule(ctx, id, "s1")
	require.NoError(t, err)
	s.IntervalHours = 20
	require.NoError(t, repo.UpdateSchedule(ctx, s))
	_, err = repo.GetSchedule(ctx, id, "missing")
	require.Error(t, err)
	require.Error(t, repo.UpdateSchedule(ctx, domain.CareSchedule{ID: "x", TankID: id}))
	ok, err := repo.HasScheduleKind(ctx, id, domain.KindFilter)
	require.NoError(t, err)
	require.True(t, ok)
	ok, err = repo.HasScheduleKind(ctx, id, domain.KindFeeding)
	require.NoError(t, err)
	require.False(t, ok)
	require.NoError(t, repo.CreateTask(ctx, domain.CareTask{ID: "task", TankID: id, Status: domain.TaskPending, DueAt: time.Now()}))
	got, err := repo.GetTask(ctx, "", "task")
	require.NoError(t, err)
	require.Equal(t, "task", got.ID)
	_, err = repo.GetTask(ctx, "", "no")
	require.Error(t, err)
	require.Error(t, repo.UpdateTask(ctx, domain.CareTask{ID: "no", TankID: id}))
}

func TestMemoryTankClient(t *testing.T) {
	c := MemoryTankClient{Err: errors.New("boom")}
	_, err := c.GetTank(context.Background(), "x")
	require.Error(t, err)
	c = MemoryTankClient{Tanks: map[string]domain.Tank{}}
	_, err = c.GetTank(context.Background(), "x")
	require.Error(t, err)
	okc := MemoryTankClient{Tanks: map[string]domain.Tank{"t": {ID: "t", OwnerID: "demo"}}}
	list, err := okc.ListTanks(context.Background(), "demo")
	require.NoError(t, err)
	require.Len(t, list, 1)
}

func TestHandleEnvelope(t *testing.T) {
	svc, _, _, tankID := setup(t)
	h := HandleEnvelope(svc, nil)
	env, err := events.NewEnvelope("1", events.TypeTankCreated, tankID, time.Now(), events.TankCreatedPayload{TankID: tankID})
	require.NoError(t, err)
	require.NoError(t, h(context.Background(), env))
	due, _ := events.NewEnvelope("2", events.TypeTaskDue, tankID, time.Now(), events.TaskDuePayload{})
	require.NoError(t, h(context.Background(), due))
	done, _ := events.NewEnvelope("3", events.TypeTaskCompleted, tankID, time.Now(), events.TaskCompletedPayload{})
	require.NoError(t, h(context.Background(), done))
	unk, _ := events.NewEnvelope("4", events.TypeTankCreated, tankID, time.Now(), events.TankCreatedPayload{})
	unk.Type = "other"
	require.NoError(t, h(context.Background(), unk))
}

type countTaskRepo struct {
	Repository
	lists int
}

func (c *countTaskRepo) ListTasks(ctx context.Context, tankID string, statuses []string) ([]domain.CareTask, error) {
	c.lists++
	return c.Repository.ListTasks(ctx, tankID, statuses)
}

func TestTaskListCacheAsideAndKafkaInvalidate(t *testing.T) {
	r := shard.MustRouter(2)
	tankID := "tank-cache-0000-4000-8000-000000000000"
	inner := NewMemoryRepository(r)
	counted := &countTaskRepo{Repository: inner}
	mem := cache.NewMemory()
	now := time.Date(2026, 3, 1, 8, 0, 0, 0, time.UTC)
	tanks := MemoryTankClient{Tanks: map[string]domain.Tank{
		tankID: {ID: tankID, Name: "Nano", OwnerID: "demo", VolumeLiters: 40, TankType: domain.TankFreshwater},
	}}
	svc := NewService(counted, tanks, nil, r, clock.Fixed{T: now}, mem, time.Minute)
	ctx := context.Background()

	_, err := svc.CreateSchedule(ctx, domain.CareSchedule{TankID: tankID, Kind: domain.KindFeeding, IntervalHours: 24})
	require.NoError(t, err)

	_, err = svc.ListTasks(ctx, tankID, nil)
	require.NoError(t, err)
	_, err = svc.ListTasks(ctx, tankID, nil)
	require.NoError(t, err)
	require.Equal(t, 1, counted.lists)

	due, _ := events.NewEnvelope("e", events.TypeTaskDue, tankID, now, events.TaskDuePayload{})
	require.NoError(t, HandleEnvelope(svc, nil)(ctx, due))
	_, err = svc.ListTasks(ctx, tankID, nil)
	require.NoError(t, err)
	require.Equal(t, 2, counted.lists, "Kafka task.due must invalidate task list")

	done, _ := events.NewEnvelope("e2", events.TypeTaskCompleted, tankID, now, events.TaskCompletedPayload{})
	require.NoError(t, HandleEnvelope(svc, nil)(ctx, done))
	_, err = svc.ListTasks(ctx, tankID, nil)
	require.NoError(t, err)
	require.Equal(t, 3, counted.lists)
}
