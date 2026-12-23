package pgstore

import (
	"context"
	"errors"
	"fmt"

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

func (r *Repository) CreateTank(ctx context.Context, t domain.Tank) error {
	q, _, err := r.pools.ForAquarium(t.ID)
	if err != nil {
		return err
	}
	_, err = q.Exec(ctx, `
		INSERT INTO tanks (id, owner_id, name, volume_liters, tank_type, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, t.ID, t.OwnerID, t.Name, t.VolumeLiters, t.TankType, t.CreatedAt)
	if err != nil {
		return fmt.Errorf("insert tank: %w", err)
	}
	return nil
}

func (r *Repository) GetTank(ctx context.Context, id string) (domain.Tank, error) {
	q, idx, err := r.pools.ForAquarium(id)
	if err != nil {
		return domain.Tank{}, err
	}
	var t domain.Tank
	err = q.QueryRow(ctx, `
		SELECT id, owner_id, name, volume_liters, tank_type, created_at
		FROM tanks WHERE id = $1
	`, id).Scan(&t.ID, &t.OwnerID, &t.Name, &t.VolumeLiters, &t.TankType, &t.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Tank{}, fmt.Errorf("аквариум не найден")
	}
	if err != nil {
		return domain.Tank{}, err
	}
	t.ShardIndex = idx
	return t, nil
}

func (r *Repository) ListTanks(ctx context.Context, ownerID string) ([]domain.Tank, error) {
	var out []domain.Tank
	for i, q := range r.pools.All() {
		rows, err := q.Query(ctx, `
			SELECT id, owner_id, name, volume_liters, tank_type, created_at
			FROM tanks WHERE owner_id = $1 ORDER BY name
		`, ownerID)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var t domain.Tank
			if err := rows.Scan(&t.ID, &t.OwnerID, &t.Name, &t.VolumeLiters, &t.TankType, &t.CreatedAt); err != nil {
				rows.Close()
				return nil, err
			}
			t.ShardIndex = i
			out = append(out, t)
		}
		rows.Close()
	}
	return out, nil
}

func (r *Repository) UpdateTank(ctx context.Context, t domain.Tank) error {
	q, _, err := r.pools.ForAquarium(t.ID)
	if err != nil {
		return err
	}
	tag, err := q.Exec(ctx, `
		UPDATE tanks SET name = $2, volume_liters = $3, tank_type = $4 WHERE id = $1
	`, t.ID, t.Name, t.VolumeLiters, t.TankType)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("аквариум не найден")
	}
	return nil
}

func (r *Repository) DeleteTank(ctx context.Context, id string) error {
	q, _, err := r.pools.ForAquarium(id)
	if err != nil {
		return err
	}
	tag, err := q.Exec(ctx, `DELETE FROM tanks WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("аквариум не найден")
	}
	return nil
}
