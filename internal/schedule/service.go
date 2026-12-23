package schedule

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/aquariumcare/planner/internal/domain"
	"github.com/aquariumcare/planner/internal/pkg/cache"
	"github.com/aquariumcare/planner/internal/pkg/clock"
	"github.com/aquariumcare/planner/internal/pkg/events"
	"github.com/aquariumcare/planner/internal/pkg/ids"
	"github.com/aquariumcare/planner/internal/pkg/shard"
)

type Service struct {
	repo   Repository
	tanks  TankClient
	pub    EventPublisher
	router *shard.Router
	clock  clock.Clock
	cache  cache.Cache
	ttl    time.Duration
}

func NewService(repo Repository, tanks TankClient, pub EventPublisher, router *shard.Router, clk clock.Clock, c cache.Cache, ttl time.Duration) *Service {
	if clk == nil {
		clk = clock.System{}
	}
	if c == nil {
		c = cache.NewMemory()
	}
	if ttl == 0 {
		ttl = time.Minute
	}
	return &Service{repo: repo, tanks: tanks, pub: pub, router: router, clock: clk, cache: c, ttl: ttl}
}

func (s *Service) CreateSchedule(ctx context.Context, in domain.CareSchedule) (domain.CareSchedule, error) {
	if in.ID == "" {
		in.ID = ids.New()
	}
	if in.CreatedAt.IsZero() {
		in.CreatedAt = s.clock.Now()
	}
	if in.NextDueAt.IsZero() {
		in.NextDueAt = domain.NextDue(in.CreatedAt, in.IntervalHours)
	}
	in.Active = true
	if err := domain.ValidateSchedule(in); err != nil {
		return domain.CareSchedule{}, err
	}
	if s.tanks != nil {
		if _, err := s.tanks.GetTank(ctx, in.TankID); err != nil {
			return domain.CareSchedule{}, fmt.Errorf("сервис аквариумов: %w", err)
		}
	}
	in.ShardIndex = s.router.Index(in.TankID)
	if err := s.repo.CreateSchedule(ctx, in); err != nil {
		return domain.CareSchedule{}, err
	}
	task := s.makeTask(in, in.NextDueAt)
	if err := s.repo.CreateTask(ctx, task); err != nil {
		return domain.CareSchedule{}, err
	}
	s.invalidateTasks(ctx, in.TankID)
	return in, nil
}

func (s *Service) ListSchedules(ctx context.Context, tankID string) ([]domain.CareSchedule, error) {
	if tankID == "" {
		return nil, fmt.Errorf("укажите идентификатор аквариума")
	}
	return s.repo.ListSchedules(ctx, tankID)
}

func (s *Service) ListTasks(ctx context.Context, tankID string, statuses []string) ([]domain.CareTask, error) {
	if tankID == "" {
		return nil, fmt.Errorf("укажите идентификатор аквариума")
	}
	return cache.Aside(ctx, s.cache, cache.TaskListKey(tankID, statuses), s.ttl, func() ([]domain.CareTask, error) {
		list, err := s.repo.ListTasks(ctx, tankID, statuses)
		if err != nil {
			return nil, err
		}
		if list == nil {
			list = []domain.CareTask{}
		}
		return list, nil
	})
}

func (s *Service) Reminders(ctx context.Context, tankID string) ([]domain.CareTask, error) {
	now := s.clock.Now()
	var tasks []domain.CareTask
	var err error
	if tankID == "" {
		tasks, err = s.repo.ListDueAcrossShards(ctx, now, []string{domain.TaskPending, domain.TaskDueNotified})
	} else {
		tasks, err = s.repo.ListTasks(ctx, tankID, []string{domain.TaskPending, domain.TaskDueNotified})
	}
	if err != nil {
		return nil, err
	}
	var due []domain.CareTask
	for _, t := range tasks {
		if !t.DueAt.After(now) {
			due = append(due, t)
		}
	}
	return due, nil
}

func (s *Service) History(ctx context.Context, tankID string) ([]domain.CareTask, error) {
	return s.ListTasks(ctx, tankID, []string{domain.TaskCompleted})
}

func (s *Service) CompleteTask(ctx context.Context, tankID, taskID, notes string) (domain.CareTask, error) {
	if taskID == "" {
		return domain.CareTask{}, fmt.Errorf("укажите идентификатор задачи")
	}
	task, err := s.repo.GetTask(ctx, tankID, taskID)
	if err != nil {
		return domain.CareTask{}, err
	}
	if err := domain.ValidateTaskComplete(task); err != nil {
		return domain.CareTask{}, err
	}
	now := s.clock.Now()
	task.Status = domain.TaskCompleted
	task.CompletedAt = &now
	if notes != "" {
		task.Notes = notes
	}
	if err := s.repo.UpdateTask(ctx, task); err != nil {
		return domain.CareTask{}, err
	}
	if sched, err := s.repo.GetSchedule(ctx, task.TankID, task.ScheduleID); err == nil && sched.Active {
		sched.NextDueAt = domain.NextDue(now, sched.IntervalHours)
		_ = s.repo.UpdateSchedule(ctx, sched)
		next := s.makeTask(sched, sched.NextDueAt)
		_ = s.repo.CreateTask(ctx, next)
	}
	if s.pub != nil {
		if err := s.pub.PublishTaskCompleted(ctx, task); err != nil {
			return domain.CareTask{}, fmt.Errorf("не удалось опубликовать событие выполнения задачи")
		}
	}
	s.invalidateTasks(ctx, task.TankID)
	return task, nil
}

func (s *Service) HandleTankCreated(ctx context.Context, tankID string) error {
	if tankID == "" {
		return fmt.Errorf("aquarium_id is required")
	}
	if s.tanks != nil {
		if _, err := s.tanks.GetTank(ctx, tankID); err != nil {
			return fmt.Errorf("aquarium gRPC: %w", err)
		}
	}
	now := s.clock.Now()
	for _, tmpl := range domain.DefaultSchedules(tankID, now) {
		exists, err := s.repo.HasScheduleKind(ctx, tankID, tmpl.Kind)
		if err != nil {
			return err
		}
		if exists {
			continue
		}
		if _, err := s.CreateSchedule(ctx, tmpl); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) ScanDue(ctx context.Context) ([]domain.CareTask, error) {
	now := s.clock.Now()
	due, err := s.repo.ListDueAcrossShards(ctx, now, []string{domain.TaskPending})
	if err != nil {
		return nil, err
	}
	var notified []domain.CareTask
	for _, t := range due {
		t.Status = domain.TaskDueNotified
		if err := s.repo.UpdateTask(ctx, t); err != nil {
			return notified, err
		}
		if s.pub != nil {
			if err := s.pub.PublishTaskDue(ctx, t); err != nil {
				return notified, err
			}
		}
		s.invalidateTasks(ctx, t.TankID)
		notified = append(notified, t)
	}
	return notified, nil
}

func (s *Service) invalidateTasks(ctx context.Context, tankID string) {
	if tankID == "" {
		return
	}
	_ = s.cache.DeletePrefix(ctx, cache.TaskListPrefix(tankID))
}

func (s *Service) InvalidateOnEvent(ctx context.Context, aquariumID string) {
	s.invalidateTasks(ctx, aquariumID)
}

func (s *Service) GetTask(ctx context.Context, tankID, taskID string) (domain.CareTask, error) {
	return s.repo.GetTask(ctx, tankID, taskID)
}

func (s *Service) makeTask(sched domain.CareSchedule, due time.Time) domain.CareTask {
	now := s.clock.Now()
	return domain.CareTask{
		ID:         ids.New(),
		ScheduleID: sched.ID,
		TankID:     sched.TankID,
		Kind:       sched.Kind,
		DueAt:      due,
		Status:     domain.TaskPending,
		CreatedAt:  now,
		ShardIndex: s.router.Index(sched.TankID),
	}
}

type KafkaTaskPublisher struct {
	Pub interface {
		Publish(ctx context.Context, env events.Envelope) error
	}
	IDs func() string
	Now func() time.Time
}

func (p KafkaTaskPublisher) PublishTaskDue(ctx context.Context, t domain.CareTask) error {
	return p.publish(ctx, events.TypeTaskDue, t, events.TaskDuePayload{
		TaskID:     t.ID,
		ScheduleID: t.ScheduleID,
		Kind:       t.Kind,
		DueAt:      t.DueAt.UTC().Format(time.RFC3339),
		ShardIndex: t.ShardIndex,
	})
}

func (p KafkaTaskPublisher) PublishTaskCompleted(ctx context.Context, t domain.CareTask) error {
	completed := ""
	if t.CompletedAt != nil {
		completed = t.CompletedAt.UTC().Format(time.RFC3339)
	}
	return p.publish(ctx, events.TypeTaskCompleted, t, events.TaskCompletedPayload{
		TaskID:      t.ID,
		ScheduleID:  t.ScheduleID,
		Kind:        t.Kind,
		CompletedAt: completed,
		Notes:       t.Notes,
		ShardIndex:  t.ShardIndex,
	})
}

func (p KafkaTaskPublisher) publish(ctx context.Context, typ string, t domain.CareTask, payload any) error {
	idFn := p.IDs
	if idFn == nil {
		idFn = ids.New
	}
	nowFn := p.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}
	env, err := events.NewEnvelope(idFn(), typ, t.TankID, nowFn(), payload)
	if err != nil {
		return err
	}
	return p.Pub.Publish(ctx, env)
}

func ParseStatuses(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	var out []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
