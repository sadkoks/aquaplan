package aquarium

import (
	"context"
	"encoding/json"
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

func setupSvc(t *testing.T) (*Service, *MemoryRepository, *kafkax.MemoryPublisher, *shard.Router) {
	t.Helper()
	r := shard.MustRouter(2)
	repo := NewMemoryRepository(r)
	pub := &kafkax.MemoryPublisher{}
	now := time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC)
	svc := NewService(repo, cache.NewMemory(), KafkaTankPublisher{Pub: pub, IDs: func() string { return "evt-1" }, Now: func() time.Time { return now }}, r, clock.Fixed{T: now}, time.Minute)
	return svc, repo, pub, r
}

func TestCreateGetListUpdateDeleteTank(t *testing.T) {
	svc, _, pub, r := setupSvc(t)
	ctx := context.Background()
	created, err := svc.CreateTank(ctx, domain.Tank{
		OwnerID: "demo", Name: "Reef", VolumeLiters: 200, TankType: domain.TankMarine,
	})
	require.NoError(t, err)
	require.NotEmpty(t, created.ID)
	require.Equal(t, r.Index(created.ID), created.ShardIndex)
	require.Len(t, pub.Snapshot(), 1)
	require.Equal(t, events.TypeTankCreated, pub.Snapshot()[0].Type)

	got, err := svc.GetTank(ctx, created.ID)
	require.NoError(t, err)
	require.Equal(t, "Reef", got.Name)

	// cache hit
	got2, err := svc.GetTank(ctx, created.ID)
	require.NoError(t, err)
	require.Equal(t, got.ID, got2.ID)

	list, err := svc.ListTanks(ctx, "demo")
	require.NoError(t, err)
	require.Len(t, list, 1)

	updated, err := svc.UpdateTank(ctx, domain.Tank{ID: created.ID, Name: "Reef XL", VolumeLiters: 240, TankType: domain.TankMarine})
	require.NoError(t, err)
	require.Equal(t, "Reef XL", updated.Name)

	require.NoError(t, svc.DeleteTank(ctx, created.ID))
	_, err = svc.GetTank(ctx, created.ID)
	require.Error(t, err)
}

func TestCreateTankValidationAndPublishError(t *testing.T) {
	svc, _, _, _ := setupSvc(t)
	_, err := svc.CreateTank(context.Background(), domain.Tank{OwnerID: "d", Name: "", VolumeLiters: 1, TankType: domain.TankFreshwater})
	require.Error(t, err)

	r := shard.MustRouter(2)
	failPub := &kafkax.MemoryPublisher{Err: errors.New("kafka down")}
	svc2 := NewService(NewMemoryRepository(r), cache.NewMemory(), KafkaTankPublisher{Pub: failPub}, r, clock.System{}, 0)
	_, err = svc2.CreateTank(context.Background(), domain.Tank{OwnerID: "d", Name: "A", VolumeLiters: 10, TankType: domain.TankFreshwater})
	require.Error(t, err)
}

func TestInhabitantsAndParameters(t *testing.T) {
	svc, _, _, _ := setupSvc(t)
	ctx := context.Background()
	tank, err := svc.CreateTank(ctx, domain.Tank{OwnerID: "demo", Name: "Nano", VolumeLiters: 30, TankType: domain.TankFreshwater})
	require.NoError(t, err)

	in, err := svc.AddInhabitant(ctx, domain.Inhabitant{TankID: tank.ID, Species: "Неон", Count: 8})
	require.NoError(t, err)
	list, err := svc.ListInhabitants(ctx, tank.ID)
	require.NoError(t, err)
	require.Len(t, list, 1)
	require.NoError(t, svc.RemoveInhabitant(ctx, tank.ID, in.ID))
	list, err = svc.ListInhabitants(ctx, tank.ID)
	require.NoError(t, err)
	require.Len(t, list, 0)

	p, err := svc.RecordParameters(ctx, domain.WaterParameters{TankID: tank.ID, PH: Float(7.2)})
	require.NoError(t, err)
	require.NotEmpty(t, p.ID)
	ps, err := svc.ListParameters(ctx, tank.ID)
	require.NoError(t, err)
	require.Len(t, ps, 1)
}

func TestServiceRequiredIDs(t *testing.T) {
	svc, _, _, _ := setupSvc(t)
	ctx := context.Background()
	_, err := svc.GetTank(ctx, "")
	require.Error(t, err)
	_, err = svc.ListTanks(ctx, "")
	require.Error(t, err)
	_, err = svc.UpdateTank(ctx, domain.Tank{})
	require.Error(t, err)
	require.Error(t, svc.DeleteTank(ctx, ""))
	_, err = svc.AddInhabitant(ctx, domain.Inhabitant{Species: "x", Count: 1})
	require.Error(t, err)
	_, err = svc.ListInhabitants(ctx, "")
	require.Error(t, err)
	require.Error(t, svc.RemoveInhabitant(ctx, "", ""))
	_, err = svc.RecordParameters(ctx, domain.WaterParameters{})
	require.Error(t, err)
	_, err = svc.ListParameters(ctx, "")
	require.Error(t, err)
	_, err = svc.ShardOf("")
	require.Error(t, err)
}

func TestUpdateMissingAndPartial(t *testing.T) {
	svc, _, _, _ := setupSvc(t)
	ctx := context.Background()
	_, err := svc.UpdateTank(ctx, domain.Tank{ID: "missing"})
	require.Error(t, err)
	tank, err := svc.CreateTank(ctx, domain.Tank{OwnerID: "demo", Name: "A", VolumeLiters: 10, TankType: domain.TankFreshwater})
	require.NoError(t, err)
	got, err := svc.UpdateTank(ctx, domain.Tank{ID: tank.ID})
	require.NoError(t, err)
	require.Equal(t, "A", got.Name)
}

func TestCacheStoresJSON(t *testing.T) {
	svc, _, _, _ := setupSvc(t)
	ctx := context.Background()
	tank, err := svc.CreateTank(ctx, domain.Tank{OwnerID: "demo", Name: "B", VolumeLiters: 12, TankType: domain.TankBrackish})
	require.NoError(t, err)
	raw, ok, err := svc.cache.Get(ctx, cache.TankKey(tank.ID))
	require.NoError(t, err)
	require.True(t, ok)
	var decoded domain.Tank
	require.NoError(t, json.Unmarshal(raw, &decoded))
	require.Equal(t, tank.ID, decoded.ID)
}

func TestMemRepoDuplicateAndNotFound(t *testing.T) {
	r := shard.MustRouter(2)
	repo := NewMemoryRepository(r)
	ctx := context.Background()
	id := "aaaaaaa0-0000-4000-8000-000000000000"
	t0 := domain.Tank{ID: id, OwnerID: "o", Name: "n", VolumeLiters: 1, TankType: domain.TankFreshwater}
	require.NoError(t, repo.CreateTank(ctx, t0))
	require.Error(t, repo.CreateTank(ctx, t0))
	_, err := repo.GetTank(ctx, "bbbbbbb0-0000-4000-8000-000000000001")
	require.Error(t, err)
	require.Error(t, repo.AddInhabitant(ctx, domain.Inhabitant{TankID: "nope"}))
	require.Error(t, repo.RemoveInhabitant(ctx, id, "nope"))
	list, err := repo.ListTanks(ctx, "other")
	require.NoError(t, err)
	require.Len(t, list, 0)
}

func TestSeedDemoDifferentShards(t *testing.T) {
	svc, _, _, r := setupSvc(t)
	tanks, err := SeedDemo(context.Background(), svc, r, time.Now().UTC())
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(tanks), 2)
	require.NotEqual(t, tanks[0].ShardIndex, tanks[1].ShardIndex)
	again, err := SeedDemo(context.Background(), svc, r, time.Now().UTC())
	require.NoError(t, err)
	require.GreaterOrEqual(t, len(again), 2)
	id := IDForShard(r, 0, "x")
	require.Equal(t, 0, r.Index(id))
}

func TestKafkaTankPublisherNilFns(t *testing.T) {
	pub := &kafkax.MemoryPublisher{}
	p := KafkaTankPublisher{Pub: pub}
	require.NoError(t, p.PublishTankCreated(context.Background(), domain.Tank{ID: "t"}))
	require.Len(t, pub.Snapshot(), 1)
}

type countTankRepo struct {
	TankRepository
	lists int
	gets  int
}

func (c *countTankRepo) ListTanks(ctx context.Context, ownerID string) ([]domain.Tank, error) {
	c.lists++
	return c.TankRepository.ListTanks(ctx, ownerID)
}

func (c *countTankRepo) GetTank(ctx context.Context, id string) (domain.Tank, error) {
	c.gets++
	return c.TankRepository.GetTank(ctx, id)
}

func TestListAndGetCacheAsideAndInvalidate(t *testing.T) {
	r := shard.MustRouter(2)
	inner := NewMemoryRepository(r)
	counted := &countTankRepo{TankRepository: inner}
	mem := cache.NewMemory()
	now := time.Date(2026, 2, 1, 10, 0, 0, 0, time.UTC)
	svc := NewService(counted, mem, nil, r, clock.Fixed{T: now}, time.Minute)
	ctx := context.Background()

	tank, err := svc.CreateTank(ctx, domain.Tank{OwnerID: "demo", Name: "CacheMe", VolumeLiters: 50, TankType: domain.TankFreshwater})
	require.NoError(t, err)

	_, err = svc.ListTanks(ctx, "demo")
	require.NoError(t, err)
	_, err = svc.ListTanks(ctx, "demo")
	require.NoError(t, err)
	require.Equal(t, 1, counted.lists, "second list must be cache hit")

	g1 := counted.gets
	_, err = svc.GetTank(ctx, tank.ID)
	require.NoError(t, err)
	_, err = svc.GetTank(ctx, tank.ID)
	require.NoError(t, err)
	require.Equal(t, g1, counted.gets, "second get must be cache hit")

	_, err = svc.UpdateTank(ctx, domain.Tank{ID: tank.ID, Name: "CacheMe2", VolumeLiters: 55, TankType: domain.TankFreshwater})
	require.NoError(t, err)
	_, err = svc.ListTanks(ctx, "demo")
	require.NoError(t, err)
	require.Equal(t, 2, counted.lists, "write must invalidate owner list")

	svc.InvalidateOnEvent(ctx, tank.ID, "demo")
	_, err = svc.ListTanks(ctx, "demo")
	require.NoError(t, err)
	require.Equal(t, 3, counted.lists)
}
