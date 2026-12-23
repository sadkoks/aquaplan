package aquarium

import (
	"context"
	"fmt"
	"sort"
	"sync"

	"github.com/aquariumcare/planner/internal/domain"
	"github.com/aquariumcare/planner/internal/pkg/shard"
)

// MemoryRepository хранит данные в памяти с той же маршрутизацией по aquarium_id,
// что и PostgreSQL-шарды. Используется в unit-тестах и как эталон шардирования.
type MemoryRepository struct {
	mu           sync.Mutex
	router       *shard.Router
	tanks        map[int]map[string]domain.Tank
	inhabitants  map[int]map[string][]domain.Inhabitant
	parameters   map[int]map[string][]domain.WaterParameters
}

func NewMemoryRepository(router *shard.Router) *MemoryRepository {
	r := &MemoryRepository{
		router:      router,
		tanks:       map[int]map[string]domain.Tank{},
		inhabitants: map[int]map[string][]domain.Inhabitant{},
		parameters:  map[int]map[string][]domain.WaterParameters{},
	}
	for i := 0; i < router.Count(); i++ {
		r.tanks[i] = map[string]domain.Tank{}
		r.inhabitants[i] = map[string][]domain.Inhabitant{}
		r.parameters[i] = map[string][]domain.WaterParameters{}
	}
	return r
}

func (m *MemoryRepository) shardOf(id string) (int, error) {
	if err := m.router.ValidateID(id); err != nil {
		return 0, err
	}
	return m.router.Index(id), nil
}

func (m *MemoryRepository) CreateTank(_ context.Context, t domain.Tank) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	idx, err := m.shardOf(t.ID)
	if err != nil {
		return err
	}
	if _, ok := m.tanks[idx][t.ID]; ok {
		return fmt.Errorf("аквариум уже существует")
	}
	t.ShardIndex = idx
	m.tanks[idx][t.ID] = t
	return nil
}

func (m *MemoryRepository) GetTank(_ context.Context, id string) (domain.Tank, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	idx, err := m.shardOf(id)
	if err != nil {
		return domain.Tank{}, err
	}
	t, ok := m.tanks[idx][id]
	if !ok {
		return domain.Tank{}, fmt.Errorf("аквариум не найден")
	}
	t.Inhabitants = append([]domain.Inhabitant(nil), m.inhabitants[idx][id]...)
	t.ShardIndex = idx
	return t, nil
}

func (m *MemoryRepository) ListTanks(_ context.Context, ownerID string) ([]domain.Tank, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []domain.Tank
	for idx, shardTanks := range m.tanks {
		for _, t := range shardTanks {
			if ownerID != "" && t.OwnerID != ownerID {
				continue
			}
			t.ShardIndex = idx
			t.Inhabitants = append([]domain.Inhabitant(nil), m.inhabitants[idx][t.ID]...)
			out = append(out, t)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

func (m *MemoryRepository) UpdateTank(_ context.Context, t domain.Tank) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	idx, err := m.shardOf(t.ID)
	if err != nil {
		return err
	}
	cur, ok := m.tanks[idx][t.ID]
	if !ok {
		return fmt.Errorf("аквариум не найден")
	}
	t.CreatedAt = cur.CreatedAt
	t.OwnerID = cur.OwnerID
	t.ShardIndex = idx
	m.tanks[idx][t.ID] = t
	return nil
}

func (m *MemoryRepository) DeleteTank(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	idx, err := m.shardOf(id)
	if err != nil {
		return err
	}
	if _, ok := m.tanks[idx][id]; !ok {
		return fmt.Errorf("аквариум не найден")
	}
	delete(m.tanks[idx], id)
	delete(m.inhabitants[idx], id)
	delete(m.parameters[idx], id)
	return nil
}

func (m *MemoryRepository) AddInhabitant(_ context.Context, in domain.Inhabitant) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	idx, err := m.shardOf(in.TankID)
	if err != nil {
		return err
	}
	if _, ok := m.tanks[idx][in.TankID]; !ok {
		return fmt.Errorf("аквариум не найден")
	}
	m.inhabitants[idx][in.TankID] = append(m.inhabitants[idx][in.TankID], in)
	return nil
}

func (m *MemoryRepository) ListInhabitants(_ context.Context, tankID string) ([]domain.Inhabitant, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	idx, err := m.shardOf(tankID)
	if err != nil {
		return nil, err
	}
	if _, ok := m.tanks[idx][tankID]; !ok {
		return nil, fmt.Errorf("аквариум не найден")
	}
	return append([]domain.Inhabitant(nil), m.inhabitants[idx][tankID]...), nil
}

func (m *MemoryRepository) RemoveInhabitant(_ context.Context, tankID, inhabitantID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	idx, err := m.shardOf(tankID)
	if err != nil {
		return err
	}
	list := m.inhabitants[idx][tankID]
	next := list[:0]
	found := false
	for _, in := range list {
		if in.ID == inhabitantID {
			found = true
			continue
		}
		next = append(next, in)
	}
	if !found {
		return fmt.Errorf("обитатель не найден")
	}
	m.inhabitants[idx][tankID] = next
	return nil
}

func (m *MemoryRepository) AddParameters(_ context.Context, p domain.WaterParameters) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	idx, err := m.shardOf(p.TankID)
	if err != nil {
		return err
	}
	if _, ok := m.tanks[idx][p.TankID]; !ok {
		return fmt.Errorf("аквариум не найден")
	}
	m.parameters[idx][p.TankID] = append(m.parameters[idx][p.TankID], p)
	return nil
}

func (m *MemoryRepository) ListParameters(_ context.Context, tankID string) ([]domain.WaterParameters, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	idx, err := m.shardOf(tankID)
	if err != nil {
		return nil, err
	}
	if _, ok := m.tanks[idx][tankID]; !ok {
		return nil, fmt.Errorf("аквариум не найден")
	}
	return append([]domain.WaterParameters(nil), m.parameters[idx][tankID]...), nil
}
