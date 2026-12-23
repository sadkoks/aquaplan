package aquarium

import (
	"context"
	"fmt"
	"time"

	"github.com/aquariumcare/planner/internal/domain"
	"github.com/aquariumcare/planner/internal/pkg/shard"
)

// SeedDemo создаёт два демо-аквариума на разных шардах.
func SeedDemo(ctx context.Context, svc *Service, router *shard.Router, now time.Time) ([]domain.Tank, error) {
	freshID := IDForShard(router, 0, "fresh")
	marineID := IDForShard(router, 1, "marine")
	if router.Count() == 1 {
		marineID = IDForShard(router, 0, "marine")
	}

	existing, _ := svc.ListTanks(ctx, "demo")
	if len(existing) >= 2 {
		return existing, nil
	}

	fresh := domain.Tank{
		ID:           freshID,
		OwnerID:      "demo",
		Name:         "Тропический 120л",
		VolumeLiters: 120,
		TankType:     domain.TankFreshwater,
		CreatedAt:    now,
	}
	marine := domain.Tank{
		ID:           marineID,
		OwnerID:      "demo",
		Name:         "Морской риф 200л",
		VolumeLiters: 200,
		TankType:     domain.TankMarine,
		CreatedAt:    now,
	}

	created := make([]domain.Tank, 0, 2)
	for _, t := range []domain.Tank{fresh, marine} {
		got, err := svc.GetTank(ctx, t.ID)
		if err == nil {
			created = append(created, got)
			continue
		}
		out, err := svc.CreateTank(ctx, t)
		if err != nil {
			if got, gerr := svc.GetTank(ctx, t.ID); gerr == nil {
				created = append(created, got)
				continue
			}
			return nil, err
		}
		created = append(created, out)
	}
	return created, nil
}

func IDForShard(router *shard.Router, want int, prefix string) string {
	for i := 0; i < 100000; i++ {
		id := fmt.Sprintf("%s-%08d-0000-4000-8000-000000000000", prefix, i)
		if len(id) > 36 {
			id = id[:36]
		}
		if router.Index(id) == want {
			return id
		}
	}
	return fmt.Sprintf("%s-fallback", prefix)
}
