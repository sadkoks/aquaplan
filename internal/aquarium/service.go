package aquarium

import (
	"context"
	"fmt"
	"time"

	"github.com/aquariumcare/planner/internal/domain"
	"github.com/aquariumcare/planner/internal/pkg/cache"
	"github.com/aquariumcare/planner/internal/pkg/clock"
	"github.com/aquariumcare/planner/internal/pkg/events"
	"github.com/aquariumcare/planner/internal/pkg/ids"
	"github.com/aquariumcare/planner/internal/pkg/shard"
)

type Service struct {
	repo   TankRepository
	cache  cache.Cache
	pub    EventPublisher
	router *shard.Router
	clock  clock.Clock
	ttl    time.Duration
}

func NewService(repo TankRepository, c cache.Cache, pub EventPublisher, router *shard.Router, clk clock.Clock, ttl time.Duration) *Service {
	if clk == nil {
		clk = clock.System{}
	}
	if ttl == 0 {
		ttl = time.Minute
	}
	if c == nil {
		c = cache.NewMemory()
	}
	return &Service{repo: repo, cache: c, pub: pub, router: router, clock: clk, ttl: ttl}
}

func (s *Service) CreateTank(ctx context.Context, t domain.Tank) (domain.Tank, error) {
	if t.ID == "" {
		t.ID = ids.New()
	}
	if t.CreatedAt.IsZero() {
		t.CreatedAt = s.clock.Now()
	}
	if err := domain.ValidateTank(t); err != nil {
		return domain.Tank{}, err
	}
	t.ShardIndex = s.router.Index(t.ID)
	if err := s.repo.CreateTank(ctx, t); err != nil {
		return domain.Tank{}, err
	}
	if s.pub != nil {
		if err := s.pub.PublishTankCreated(ctx, t); err != nil {
			// аквариум уже записан в шард; событие можно догнать ретраем
			return t, fmt.Errorf("не удалось опубликовать событие создания аквариума")
		}
	}
	_ = s.storeCache(ctx, t)
	_ = s.cache.Delete(ctx, cache.TankListKey(t.OwnerID))
	return t, nil
}

func (s *Service) GetTank(ctx context.Context, id string) (domain.Tank, error) {
	if id == "" {
		return domain.Tank{}, fmt.Errorf("укажите идентификатор")
	}
	return cache.Aside(ctx, s.cache, cache.TankKey(id), s.ttl, func() (domain.Tank, error) {
		t, err := s.repo.GetTank(ctx, id)
		if err != nil {
			return domain.Tank{}, err
		}
		t.ShardIndex = s.router.Index(t.ID)
		return t, nil
	})
}

func (s *Service) ListTanks(ctx context.Context, ownerID string) ([]domain.Tank, error) {
	if ownerID == "" {
		return nil, fmt.Errorf("укажите владельца")
	}
	return cache.Aside(ctx, s.cache, cache.TankListKey(ownerID), s.ttl, func() ([]domain.Tank, error) {
		tanks, err := s.repo.ListTanks(ctx, ownerID)
		if err != nil {
			return nil, err
		}
		if tanks == nil {
			tanks = []domain.Tank{}
		}
		for i := range tanks {
			tanks[i].ShardIndex = s.router.Index(tanks[i].ID)
		}
		return tanks, nil
	})
}

func (s *Service) UpdateTank(ctx context.Context, t domain.Tank) (domain.Tank, error) {
	if t.ID == "" {
		return domain.Tank{}, fmt.Errorf("укажите идентификатор")
	}
	cur, err := s.repo.GetTank(ctx, t.ID)
	if err != nil {
		return domain.Tank{}, err
	}
	if t.Name == "" {
		t.Name = cur.Name
	}
	if t.VolumeLiters == 0 {
		t.VolumeLiters = cur.VolumeLiters
	}
	if t.TankType == "" {
		t.TankType = cur.TankType
	}
	t.OwnerID = cur.OwnerID
	t.CreatedAt = cur.CreatedAt
	if err := domain.ValidateTank(t); err != nil {
		return domain.Tank{}, err
	}
	if err := s.repo.UpdateTank(ctx, t); err != nil {
		return domain.Tank{}, err
	}
	s.invalidateTank(ctx, t.ID, t.OwnerID)
	return s.GetTank(ctx, t.ID)
}

func (s *Service) DeleteTank(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("укажите идентификатор")
	}
	cur, err := s.repo.GetTank(ctx, id)
	if err != nil {
		return err
	}
	if err := s.repo.DeleteTank(ctx, id); err != nil {
		return err
	}
	s.invalidateTank(ctx, id, cur.OwnerID)
	return nil
}

func (s *Service) AddInhabitant(ctx context.Context, in domain.Inhabitant) (domain.Inhabitant, error) {
	if in.ID == "" {
		in.ID = ids.New()
	}
	if err := domain.ValidateInhabitant(in); err != nil {
		return domain.Inhabitant{}, err
	}
	if _, err := s.repo.GetTank(ctx, in.TankID); err != nil {
		return domain.Inhabitant{}, err
	}
	if err := s.repo.AddInhabitant(ctx, in); err != nil {
		return domain.Inhabitant{}, err
	}
	owner := ""
	if tank, err := s.repo.GetTank(ctx, in.TankID); err == nil {
		owner = tank.OwnerID
	}
	s.invalidateTank(ctx, in.TankID, owner)
	return in, nil
}

func (s *Service) ListInhabitants(ctx context.Context, tankID string) ([]domain.Inhabitant, error) {
	if tankID == "" {
		return nil, fmt.Errorf("укажите идентификатор аквариума")
	}
	return s.repo.ListInhabitants(ctx, tankID)
}

func (s *Service) RemoveInhabitant(ctx context.Context, tankID, inhabitantID string) error {
	if tankID == "" || inhabitantID == "" {
		return fmt.Errorf("укажите идентификатор аквариума и обитателя")
	}
	if err := s.repo.RemoveInhabitant(ctx, tankID, inhabitantID); err != nil {
		return err
	}
	owner := ""
	if tank, err := s.repo.GetTank(ctx, tankID); err == nil {
		owner = tank.OwnerID
	}
	s.invalidateTank(ctx, tankID, owner)
	return nil
}

func (s *Service) RecordParameters(ctx context.Context, p domain.WaterParameters) (domain.WaterParameters, error) {
	if p.ID == "" {
		p.ID = ids.New()
	}
	if p.MeasuredAt.IsZero() {
		p.MeasuredAt = s.clock.Now()
	}
	if err := domain.ValidateParameters(p); err != nil {
		return domain.WaterParameters{}, err
	}
	if _, err := s.repo.GetTank(ctx, p.TankID); err != nil {
		return domain.WaterParameters{}, err
	}
	if err := s.repo.AddParameters(ctx, p); err != nil {
		return domain.WaterParameters{}, err
	}
	return p, nil
}

func (s *Service) ListParameters(ctx context.Context, tankID string) ([]domain.WaterParameters, error) {
	if tankID == "" {
		return nil, fmt.Errorf("укажите идентификатор аквариума")
	}
	return s.repo.ListParameters(ctx, tankID)
}

func (s *Service) ShardOf(aquariumID string) (shard.AssignmentInfo, error) {
	if err := s.router.ValidateID(aquariumID); err != nil {
		return shard.AssignmentInfo{}, err
	}
	return shard.Assignment(aquariumID, s.router.Count()), nil
}

func (s *Service) storeCache(ctx context.Context, t domain.Tank) error {
	return cache.SetJSON(ctx, s.cache, cache.TankKey(t.ID), t, s.ttl)
}

func (s *Service) invalidateTank(ctx context.Context, tankID, ownerID string) {
	_ = s.cache.Delete(ctx, cache.TankKey(tankID))
	if ownerID != "" {
		_ = s.cache.Delete(ctx, cache.TankListKey(ownerID))
	}
}

func (s *Service) InvalidateOnEvent(ctx context.Context, aquariumID, ownerID string) {
	s.invalidateTank(ctx, aquariumID, ownerID)
}

type KafkaTankPublisher struct {
	Pub interface {
		Publish(ctx context.Context, env events.Envelope) error
	}
	IDs func() string
	Now func() time.Time
}

func (p KafkaTankPublisher) PublishTankCreated(ctx context.Context, t domain.Tank) error {
	idFn := p.IDs
	if idFn == nil {
		idFn = ids.New
	}
	nowFn := p.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}
	env, err := events.NewEnvelope(idFn(), events.TypeTankCreated, t.ID, nowFn(), events.TankCreatedPayload{
		TankID:       t.ID,
		OwnerID:      t.OwnerID,
		Name:         t.Name,
		VolumeLiters: t.VolumeLiters,
		TankType:     t.TankType,
		ShardIndex:   t.ShardIndex,
	})
	if err != nil {
		return err
	}
	return p.Pub.Publish(ctx, env)
}
