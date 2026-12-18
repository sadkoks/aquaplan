package migrate

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/aquariumcare/planner/internal/pkg/sqlutil"
)

func Apply(ctx context.Context, pools *sqlutil.Pools, dir string) error {
	files, err := filepath.Glob(filepath.Join(dir, "*.sql"))
	if err != nil {
		return err
	}
	sort.Strings(files)
	if len(files) == 0 {
		return fmt.Errorf("no migrations in %s", dir)
	}
	for i, q := range pools.All() {
		for _, f := range files {
			body, err := os.ReadFile(f)
			if err != nil {
				return err
			}
			if _, err := q.Exec(ctx, string(body)); err != nil {
				return fmt.Errorf("shard %d apply %s: %w", i, filepath.Base(f), err)
			}
		}
	}
	return nil
}
