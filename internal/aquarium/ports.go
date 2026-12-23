package aquarium

import (
	"context"

	"github.com/aquariumcare/planner/internal/domain"
	"github.com/aquariumcare/planner/internal/pkg/shard"
)

type TankRepository interface {
	CreateTank(ctx context.Context, t domain.Tank) error
	GetTank(ctx context.Context, id string) (domain.Tank, error)
	ListTanks(ctx context.Context, ownerID string) ([]domain.Tank, error)
	UpdateTank(ctx context.Context, t domain.Tank) error
	DeleteTank(ctx context.Context, id string) error
}

type EventPublisher interface {
	PublishTankCreated(ctx context.Context, t domain.Tank) error
}

type ShardLookup interface {
	Assignment(aquariumID string) shard.AssignmentInfo
}
