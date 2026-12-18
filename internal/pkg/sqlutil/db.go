package sqlutil

import (
	"context"
	"fmt"

	"github.com/aquariumcare/planner/internal/pkg/shard"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Querier interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type Pools struct {
	router *shard.Router
	shards []Querier
}

func ConnectPools(ctx context.Context, dsns []string) (*Pools, []*pgxpool.Pool, error) {
	router, err := shard.NewRouter(len(dsns))
	if err != nil {
		return nil, nil, err
	}
	pools := make([]*pgxpool.Pool, 0, len(dsns))
	queriers := make([]Querier, 0, len(dsns))
	for i, dsn := range dsns {
		p, err := pgxpool.New(ctx, dsn)
		if err != nil {
			return nil, nil, fmt.Errorf("connect shard %d: %w", i, err)
		}
		if err := p.Ping(ctx); err != nil {
			return nil, nil, fmt.Errorf("ping shard %d: %w", i, err)
		}
		pools = append(pools, p)
		queriers = append(queriers, p)
	}
	return &Pools{router: router, shards: queriers}, pools, nil
}

func NewPools(router *shard.Router, shards []Querier) *Pools {
	return &Pools{router: router, shards: shards}
}

func (p *Pools) Router() *shard.Router {
	return p.router
}

func (p *Pools) ForAquarium(aquariumID string) (Querier, int, error) {
	if err := p.router.ValidateID(aquariumID); err != nil {
		return nil, 0, err
	}
	idx := p.router.Index(aquariumID)
	if idx < 0 || idx >= len(p.shards) {
		return nil, 0, fmt.Errorf("shard index %d out of range", idx)
	}
	return p.shards[idx], idx, nil
}

func (p *Pools) All() []Querier {
	return p.shards
}

func (p *Pools) Count() int {
	return len(p.shards)
}
