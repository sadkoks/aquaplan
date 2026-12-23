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
	ins, err := r.listInhabitantsOn(ctx, q, id)
	if err != nil {
		return domain.Tank{}, err
	}
	t.Inhabitants = ins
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
			ins, err := r.listInhabitantsOn(ctx, q, t.ID)
			if err != nil {
				rows.Close()
				return nil, err
			}
			t.Inhabitants = ins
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

func (r *Repository) AddInhabitant(ctx context.Context, in domain.Inhabitant) error {
	q, _, err := r.pools.ForAquarium(in.TankID)
	if err != nil {
		return err
	}
	_, err = q.Exec(ctx, `
		INSERT INTO inhabitants (id, tank_id, species, count, notes)
		VALUES ($1, $2, $3, $4, $5)
	`, in.ID, in.TankID, in.Species, in.Count, in.Notes)
	return err
}

func (r *Repository) ListInhabitants(ctx context.Context, tankID string) ([]domain.Inhabitant, error) {
	q, _, err := r.pools.ForAquarium(tankID)
	if err != nil {
		return nil, err
	}
	return r.listInhabitantsOn(ctx, q, tankID)
}

func (r *Repository) listInhabitantsOn(ctx context.Context, q sqlutil.Querier, tankID string) ([]domain.Inhabitant, error) {
	rows, err := q.Query(ctx, `
		SELECT id, tank_id, species, count, notes FROM inhabitants WHERE tank_id = $1 ORDER BY species
	`, tankID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.Inhabitant
	for rows.Next() {
		var in domain.Inhabitant
		if err := rows.Scan(&in.ID, &in.TankID, &in.Species, &in.Count, &in.Notes); err != nil {
			return nil, err
		}
		out = append(out, in)
	}
	return out, rows.Err()
}

func (r *Repository) RemoveInhabitant(ctx context.Context, tankID, inhabitantID string) error {
	q, _, err := r.pools.ForAquarium(tankID)
	if err != nil {
		return err
	}
	tag, err := q.Exec(ctx, `DELETE FROM inhabitants WHERE id = $1 AND tank_id = $2`, inhabitantID, tankID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("обитатель не найден")
	}
	return nil
}

func (r *Repository) AddParameters(ctx context.Context, p domain.WaterParameters) error {
	q, _, err := r.pools.ForAquarium(p.TankID)
	if err != nil {
		return err
	}
	_, err = q.Exec(ctx, `
		INSERT INTO water_parameters (id, tank_id, measured_at, ph, temperature_c, ammonia, nitrite, nitrate, kh, gh)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`, p.ID, p.TankID, p.MeasuredAt, p.PH, p.TemperatureC, p.Ammonia, p.Nitrite, p.Nitrate, p.KH, p.GH)
	return err
}

func (r *Repository) ListParameters(ctx context.Context, tankID string) ([]domain.WaterParameters, error) {
	q, _, err := r.pools.ForAquarium(tankID)
	if err != nil {
		return nil, err
	}
	rows, err := q.Query(ctx, `
		SELECT id, tank_id, measured_at, ph, temperature_c, ammonia, nitrite, nitrate, kh, gh
		FROM water_parameters WHERE tank_id = $1 ORDER BY measured_at DESC
	`, tankID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []domain.WaterParameters
	for rows.Next() {
		var p domain.WaterParameters
		if err := rows.Scan(&p.ID, &p.TankID, &p.MeasuredAt, &p.PH, &p.TemperatureC, &p.Ammonia, &p.Nitrite, &p.Nitrate, &p.KH, &p.GH); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
