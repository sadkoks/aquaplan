package pgstore

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aquariumcare/planner/internal/domain"
	"github.com/aquariumcare/planner/internal/pkg/sqlutil"
	"github.com/jackc/pgx/v5"
)

type Repository struct {
	pools *sqlutil.Pools
}

func New(pools *sqlutil.Pools) *Repository {
	return &Repository{pools: pools}
}

func (r *Repository) CreateSchedule(ctx context.Context, s domain.CareSchedule) error {
	q, _, err := r.pools.ForAquarium(s.TankID)
	if err != nil {
		return err
	}
	_, err = q.Exec(ctx, `
		INSERT INTO care_schedules (id, tank_id, kind, interval_hours, next_due_at, active, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`, s.ID, s.TankID, s.Kind, s.IntervalHours, s.NextDueAt, s.Active, s.CreatedAt)
	return err
}

func (r *Repository) ListSchedules(ctx context.Context, tankID string) ([]domain.CareSchedule, error) {
	q, idx, err := r.pools.ForAquarium(tankID)
	if err != nil {
		return nil, err
	}
	rows, err := q.Query(ctx, `
		SELECT id, tank_id, kind, interval_hours, next_due_at, active, created_at
		FROM care_schedules WHERE tank_id = $1 ORDER BY kind
	`, tankID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.CareSchedule
	for rows.Next() {
		var s domain.CareSchedule
		if err := rows.Scan(&s.ID, &s.TankID, &s.Kind, &s.IntervalHours, &s.NextDueAt, &s.Active, &s.CreatedAt); err != nil {
			return nil, err
		}
		s.ShardIndex = idx
		out = append(out, s)
	}
	return out, rows.Err()
}

func (r *Repository) GetSchedule(ctx context.Context, tankID, scheduleID string) (domain.CareSchedule, error) {
	q, idx, err := r.pools.ForAquarium(tankID)
	if err != nil {
		return domain.CareSchedule{}, err
	}
	var s domain.CareSchedule
	err = q.QueryRow(ctx, `
		SELECT id, tank_id, kind, interval_hours, next_due_at, active, created_at
		FROM care_schedules WHERE tank_id = $1 AND id = $2
	`, tankID, scheduleID).Scan(&s.ID, &s.TankID, &s.Kind, &s.IntervalHours, &s.NextDueAt, &s.Active, &s.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.CareSchedule{}, fmt.Errorf("расписание не найдено")
	}
	s.ShardIndex = idx
	return s, err
}

func (r *Repository) UpdateSchedule(ctx context.Context, s domain.CareSchedule) error {
	q, _, err := r.pools.ForAquarium(s.TankID)
	if err != nil {
		return err
	}
	tag, err := q.Exec(ctx, `
		UPDATE care_schedules SET interval_hours = $3, next_due_at = $4, active = $5
		WHERE id = $1 AND tank_id = $2
	`, s.ID, s.TankID, s.IntervalHours, s.NextDueAt, s.Active)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("расписание не найдено")
	}
	return nil
}

func (r *Repository) CreateTask(ctx context.Context, t domain.CareTask) error {
	q, _, err := r.pools.ForAquarium(t.TankID)
	if err != nil {
		return err
	}
	_, err = q.Exec(ctx, `
		INSERT INTO care_tasks (id, schedule_id, tank_id, kind, due_at, status, completed_at, notes, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, t.ID, t.ScheduleID, t.TankID, t.Kind, t.DueAt, t.Status, t.CompletedAt, t.Notes, t.CreatedAt)
	return err
}

func (r *Repository) GetTask(ctx context.Context, tankID, taskID string) (domain.CareTask, error) {
	if tankID != "" {
		q, idx, err := r.pools.ForAquarium(tankID)
		if err != nil {
			return domain.CareTask{}, err
		}
		t, err := scanTask(ctx, q, taskID, tankID)
		if err != nil {
			return domain.CareTask{}, err
		}
		t.ShardIndex = idx
		return t, nil
	}
	for i, q := range r.pools.All() {
		t, err := scanTask(ctx, q, taskID, "")
		if err == nil {
			t.ShardIndex = i
			return t, nil
		}
	}
	return domain.CareTask{}, fmt.Errorf("задача не найдена")
}

func scanTask(ctx context.Context, q sqlutil.Querier, taskID, tankID string) (domain.CareTask, error) {
	var t domain.CareTask
	var err error
	if tankID == "" {
		err = q.QueryRow(ctx, `
			SELECT id, schedule_id, tank_id, kind, due_at, status, completed_at, notes, created_at
			FROM care_tasks WHERE id = $1
		`, taskID).Scan(&t.ID, &t.ScheduleID, &t.TankID, &t.Kind, &t.DueAt, &t.Status, &t.CompletedAt, &t.Notes, &t.CreatedAt)
	} else {
		err = q.QueryRow(ctx, `
			SELECT id, schedule_id, tank_id, kind, due_at, status, completed_at, notes, created_at
			FROM care_tasks WHERE id = $1 AND tank_id = $2
		`, taskID, tankID).Scan(&t.ID, &t.ScheduleID, &t.TankID, &t.Kind, &t.DueAt, &t.Status, &t.CompletedAt, &t.Notes, &t.CreatedAt)
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.CareTask{}, fmt.Errorf("задача не найдена")
	}
	return t, err
}

func (r *Repository) ListTasks(ctx context.Context, tankID string, statuses []string) ([]domain.CareTask, error) {
	q, idx, err := r.pools.ForAquarium(tankID)
	if err != nil {
		return nil, err
	}
	rows, err := q.Query(ctx, `
		SELECT id, schedule_id, tank_id, kind, due_at, status, completed_at, notes, created_at
		FROM care_tasks WHERE tank_id = $1 ORDER BY due_at
	`, tankID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	allow := map[string]struct{}{}
	for _, s := range statuses {
		allow[s] = struct{}{}
	}
	var out []domain.CareTask
	for rows.Next() {
		var t domain.CareTask
		if err := rows.Scan(&t.ID, &t.ScheduleID, &t.TankID, &t.Kind, &t.DueAt, &t.Status, &t.CompletedAt, &t.Notes, &t.CreatedAt); err != nil {
			return nil, err
		}
		if len(allow) > 0 {
			if _, ok := allow[t.Status]; !ok {
				continue
			}
		}
		t.ShardIndex = idx
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *Repository) UpdateTask(ctx context.Context, t domain.CareTask) error {
	q, _, err := r.pools.ForAquarium(t.TankID)
	if err != nil {
		return err
	}
	tag, err := q.Exec(ctx, `
		UPDATE care_tasks SET status = $3, completed_at = $4, notes = $5 WHERE id = $1 AND tank_id = $2
	`, t.ID, t.TankID, t.Status, t.CompletedAt, t.Notes)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("задача не найдена")
	}
	return nil
}

func (r *Repository) ListDueAcrossShards(ctx context.Context, now time.Time, statuses []string) ([]domain.CareTask, error) {
	var out []domain.CareTask
	for i, q := range r.pools.All() {
		rows, err := q.Query(ctx, `
			SELECT id, schedule_id, tank_id, kind, due_at, status, completed_at, notes, created_at
			FROM care_tasks WHERE due_at <= $1 ORDER BY due_at
		`, now)
		if err != nil {
			return nil, err
		}
		allow := map[string]struct{}{}
		for _, s := range statuses {
			allow[s] = struct{}{}
		}
		for rows.Next() {
			var t domain.CareTask
			if err := rows.Scan(&t.ID, &t.ScheduleID, &t.TankID, &t.Kind, &t.DueAt, &t.Status, &t.CompletedAt, &t.Notes, &t.CreatedAt); err != nil {
				rows.Close()
				return nil, err
			}
			if len(allow) > 0 {
				if _, ok := allow[t.Status]; !ok {
					continue
				}
			}
			t.ShardIndex = i
			out = append(out, t)
		}
		rows.Close()
	}
	return out, nil
}

func (r *Repository) HasScheduleKind(ctx context.Context, tankID, kind string) (bool, error) {
	q, _, err := r.pools.ForAquarium(tankID)
	if err != nil {
		return false, err
	}
	var n int
	err = q.QueryRow(ctx, `
		SELECT COUNT(1) FROM care_schedules WHERE tank_id = $1 AND kind = $2 AND active = true
	`, tankID, kind).Scan(&n)
	return n > 0, err
}
