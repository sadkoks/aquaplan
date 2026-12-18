package migrate

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/aquariumcare/planner/internal/pkg/shard"
	"github.com/aquariumcare/planner/internal/pkg/sqlutil"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
)

type recQ struct {
	sqls []string
	err  error
}

func (r *recQ) Exec(_ context.Context, sql string, _ ...any) (pgconn.CommandTag, error) {
	r.sqls = append(r.sqls, sql)
	if r.err != nil {
		return pgconn.CommandTag{}, r.err
	}
	return pgconn.NewCommandTag(""), nil
}
func (r *recQ) Query(context.Context, string, ...any) (pgx.Rows, error) { return nil, nil }
func (r *recQ) QueryRow(context.Context, string, ...any) pgx.Row        { return nil }

func TestApply(t *testing.T) {
	dir := t.TempDir()
	require.Error(t, Apply(context.Background(), sqlutil.NewPools(shard.MustRouter(1), []sqlutil.Querier{&recQ{}}), dir))

	require.NoError(t, os.WriteFile(filepath.Join(dir, "001.sql"), []byte("CREATE TABLE t(id int);"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "002.sql"), []byte("CREATE TABLE u(id int);"), 0o644))
	q := &recQ{}
	pools := sqlutil.NewPools(shard.MustRouter(1), []sqlutil.Querier{q})
	require.NoError(t, Apply(context.Background(), pools, dir))
	require.Len(t, q.sqls, 2)

	q2 := &recQ{err: errors.New("fail")}
	require.Error(t, Apply(context.Background(), sqlutil.NewPools(shard.MustRouter(1), []sqlutil.Querier{q2}), dir))
}
