package schedule

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/aquariumcare/planner/internal/domain"
	"github.com/aquariumcare/planner/internal/pkg/shard"
)

type MemoryRepository struct {
	mu        sync.Mutex
	router    *shard.Router
	schedules map[int]map[string][]domain.CareSchedule
	tasks     map[int]map[string][]domain.CareTask
}

func NewMemoryRepository(router *shard.Router) *MemoryRepository {
	m := &MemoryRepository{
		router:    router,
		schedules: map[int]map[string][]domain.CareSchedule{},
		tasks:     map[int]map[string][]domain.CareTask{},
	}
	for i := 0; i < router.Count(); i++ {
		m.schedules[i] = map[string][]domain.CareSchedule{}
		m.tasks[i] = map[string][]domain.CareTask{}
	}
	return m
}

func (m *MemoryRepository) idx(tankID string) (int, error) {
	if err := m.router.ValidateID(tankID); err != nil {
		return 0, err
	}
	return m.router.Index(tankID), nil
}

func (m *MemoryRepository) CreateSchedule(_ context.Context, s domain.CareSchedule) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	idx, err := m.idx(s.TankID)
	if err != nil {
		return err
	}
	m.schedules[idx][s.TankID] = append(m.schedules[idx][s.TankID], s)
	return nil
}

func (m *MemoryRepository) ListSchedules(_ context.Context, tankID string) ([]domain.CareSchedule, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	idx, err := m.idx(tankID)
	if err != nil {
		return nil, err
	}
	out := append([]domain.CareSchedule(nil), m.schedules[idx][tankID]...)
	sort.Slice(out, func(i, j int) bool { return out[i].Kind < out[j].Kind })
	return out, nil
}

func (m *MemoryRepository) GetSchedule(_ context.Context, tankID, scheduleID string) (domain.CareSchedule, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	idx, err := m.idx(tankID)
	if err != nil {
		return domain.CareSchedule{}, err
	}
	for _, s := range m.schedules[idx][tankID] {
		if s.ID == scheduleID {
			return s, nil
		}
	}
	return domain.CareSchedule{}, fmt.Errorf("расписание не найдено")
}

func (m *MemoryRepository) UpdateSchedule(_ context.Context, s domain.CareSchedule) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	idx, err := m.idx(s.TankID)
	if err != nil {
		return err
	}
	list := m.schedules[idx][s.TankID]
	for i := range list {
		if list[i].ID == s.ID {
			list[i] = s
			m.schedules[idx][s.TankID] = list
			return nil
		}
	}
	return fmt.Errorf("расписание не найдено")
}

func (m *MemoryRepository) CreateTask(_ context.Context, t domain.CareTask) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	idx, err := m.idx(t.TankID)
	if err != nil {
		return err
	}
	m.tasks[idx][t.TankID] = append(m.tasks[idx][t.TankID], t)
	return nil
}

func (m *MemoryRepository) GetTask(_ context.Context, tankID, taskID string) (domain.CareTask, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if tankID != "" {
		idx, err := m.idx(tankID)
		if err != nil {
			return domain.CareTask{}, err
		}
		for _, t := range m.tasks[idx][tankID] {
			if t.ID == taskID {
				t.ShardIndex = idx
				return t, nil
			}
		}
		return domain.CareTask{}, fmt.Errorf("задача не найдена")
	}
	for idx, byTank := range m.tasks {
		for _, list := range byTank {
			for _, t := range list {
				if t.ID == taskID {
					t.ShardIndex = idx
					return t, nil
				}
			}
		}
	}
	return domain.CareTask{}, fmt.Errorf("задача не найдена")
}

func (m *MemoryRepository) ListTasks(_ context.Context, tankID string, statuses []string) ([]domain.CareTask, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	idx, err := m.idx(tankID)
	if err != nil {
		return nil, err
	}
	allow := map[string]struct{}{}
	for _, s := range statuses {
		allow[s] = struct{}{}
	}
	var out []domain.CareTask
	for _, t := range m.tasks[idx][tankID] {
		if len(allow) > 0 {
			if _, ok := allow[t.Status]; !ok {
				continue
			}
		}
		t.ShardIndex = idx
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].DueAt.Before(out[j].DueAt) })
	return out, nil
}

func (m *MemoryRepository) UpdateTask(_ context.Context, t domain.CareTask) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	idx, err := m.idx(t.TankID)
	if err != nil {
		return err
	}
	list := m.tasks[idx][t.TankID]
	for i := range list {
		if list[i].ID == t.ID {
			list[i] = t
			m.tasks[idx][t.TankID] = list
			return nil
		}
	}
	return fmt.Errorf("задача не найдена")
}

func (m *MemoryRepository) ListDueAcrossShards(_ context.Context, now time.Time, statuses []string) ([]domain.CareTask, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	allow := map[string]struct{}{}
	for _, s := range statuses {
		allow[s] = struct{}{}
	}
	var out []domain.CareTask
	for idx, byTank := range m.tasks {
		for _, list := range byTank {
			for _, t := range list {
				if t.DueAt.After(now) {
					continue
				}
				if len(allow) > 0 {
					if _, ok := allow[t.Status]; !ok {
						continue
					}
				}
				t.ShardIndex = idx
				out = append(out, t)
			}
		}
	}
	return out, nil
}

func (m *MemoryRepository) HasScheduleKind(_ context.Context, tankID, kind string) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	idx, err := m.idx(tankID)
	if err != nil {
		return false, err
	}
	for _, s := range m.schedules[idx][tankID] {
		if s.Kind == kind && s.Active {
			return true, nil
		}
	}
	return false, nil
}
