package shard

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRouterIndexStableAndBounded(t *testing.T) {
	r, err := NewRouter(2)
	require.NoError(t, err)
	id := "fresh-00000001-0000-4000-8000-000000000000"
	idx := r.Index(id)
	require.GreaterOrEqual(t, idx, 0)
	require.Less(t, idx, 2)
	require.Equal(t, idx, Index(id, 2))
	require.Equal(t, idx, r.Index(id), "must be deterministic")
	require.Equal(t, 2, r.Count())
}

func TestIndexSingleShard(t *testing.T) {
	require.Equal(t, 0, Index("any", 1))
	require.Equal(t, 0, Index("any", 0))
}

func TestNewRouterInvalid(t *testing.T) {
	_, err := NewRouter(0)
	require.Error(t, err)
	require.Panics(t, func() { MustRouter(0) })
	require.NotPanics(t, func() { MustRouter(2) })
}

func TestAssignmentAndValidate(t *testing.T) {
	r := MustRouter(2)
	require.Error(t, r.ValidateID("  "))
	require.Error(t, r.ValidateID(""))
	require.NoError(t, r.ValidateID("abc"))
	a := Assignment("abc", 2)
	require.Equal(t, "abc", a.AquariumID)
	require.Equal(t, Algorithm, a.Algorithm)
	require.Equal(t, Key(a.ShardIndex), a.Key)
	require.Equal(t, 2, a.ShardCount)
}

func TestDifferentIDsCanLandOnDifferentShards(t *testing.T) {
	seen := map[int]bool{}
	for i := 0; i < 200; i++ {
		seen[Index(string(rune('a'+i%26))+string(rune(i)), 2)] = true
	}
	require.True(t, seen[0])
	require.True(t, seen[1])
}
