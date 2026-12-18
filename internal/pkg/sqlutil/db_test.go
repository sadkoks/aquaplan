package sqlutil

import (
	"context"
	"testing"
	"time"

	"github.com/aquariumcare/planner/internal/pkg/shard"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
)

type stubQ struct{}

func (stubQ) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.NewCommandTag("INSERT 0 1"), nil
}
func (stubQ) Query(context.Context, string, ...any) (pgx.Rows, error) { return nil, nil }
func (stubQ) QueryRow(context.Context, string, ...any) pgx.Row        { return nil }

func TestPoolsRouting(t *testing.T) {
	r := shard.MustRouter(2)
	p := NewPools(r, []Querier{stubQ{}, stubQ{}})
	require.Equal(t, 2, p.Count())
	require.Equal(t, r, p.Router())
	require.Len(t, p.All(), 2)

	_, err := shard.NewRouter(0)
	require.Error(t, err)

	_, _, err = p.ForAquarium("")
	require.Error(t, err)

	id0 := idFor(r, 0)
	q, idx, err := p.ForAquarium(id0)
	require.NoError(t, err)
	require.Equal(t, 0, idx)
	require.NotNil(t, q)

	id1 := idFor(r, 1)
	_, idx, err = p.ForAquarium(id1)
	require.NoError(t, err)
	require.Equal(t, 1, idx)

	broken := NewPools(shard.MustRouter(2), []Querier{stubQ{}})
	_, _, err = broken.ForAquarium(id1)
	require.Error(t, err)
}

func idFor(r *shard.Router, want int) string {
	for i := 0; i < 10000; i++ {
		id := string(rune('a'+(i%26))) + string(rune(i))
		if r.Index(id) == want {
			return id
		}
	}
	return "x"
}

func TestConnectPoolsBadRouter(t *testing.T) {
	_, _, err := ConnectPools(context.Background(), nil)
	require.Error(t, err)
}

func TestConnectPoolsBadDSN(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_, _, err := ConnectPools(ctx, []string{"postgres://aqua:aqua@127.0.0.1:1/aquarium?sslmode=disable"})
	require.Error(t, err)
}
