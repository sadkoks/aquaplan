package schedule

import (
	"context"
	"time"

	"github.com/aquariumcare/planner/internal/domain"
)

type Repository interface {
	CreateSchedule(ctx context.Context, s domain.CareSchedule) error
	ListSchedules(ctx context.Context, tankID string) ([]domain.CareSchedule, error)
	GetSchedule(ctx context.Context, tankID, scheduleID string) (domain.CareSchedule, error)
	UpdateSchedule(ctx context.Context, s domain.CareSchedule) error
	CreateTask(ctx context.Context, t domain.CareTask) error
	GetTask(ctx context.Context, tankID, taskID string) (domain.CareTask, error)
	ListTasks(ctx context.Context, tankID string, statuses []string) ([]domain.CareTask, error)
	UpdateTask(ctx context.Context, t domain.CareTask) error
	ListDueAcrossShards(ctx context.Context, now time.Time, statuses []string) ([]domain.CareTask, error)
	HasScheduleKind(ctx context.Context, tankID, kind string) (bool, error)
}

type TankClient interface {
	GetTank(ctx context.Context, id string) (domain.Tank, error)
	ListTanks(ctx context.Context, ownerID string) ([]domain.Tank, error)
}

type EventPublisher interface {
	PublishTaskDue(ctx context.Context, t domain.CareTask) error
	PublishTaskCompleted(ctx context.Context, t domain.CareTask) error
}
