package cache

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestMemoryCache(t *testing.T) {
	m := NewMemory()
	ctx := context.Background()
	_, ok, err := m.Get(ctx, "k")
	require.NoError(t, err)
	require.False(t, ok)
	require.NoError(t, m.Set(ctx, "k", []byte("v"), 50*time.Millisecond))
	b, ok, err := m.Get(ctx, "k")
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, []byte("v"), b)
	b[0] = 'x'
	b2, _, _ := m.Get(ctx, "k")
	require.Equal(t, []byte("v"), b2)
	time.Sleep(60 * time.Millisecond)
	_, ok, err = m.Get(ctx, "k")
	require.NoError(t, err)
	require.False(t, ok)
	require.NoError(t, m.Set(ctx, "k", []byte("v"), 0))
	require.NoError(t, m.Delete(ctx, "k"))
	_, ok, _ = m.Get(ctx, "k")
	require.False(t, ok)
	require.Equal(t, "aqua:tank:1", TankKey("1"))
	require.NoError(t, m.Set(ctx, "aqua:tanks:demo", []byte("[]"), 0))
	require.NoError(t, m.DeletePrefix(ctx, PrefixTankList))
	_, ok, _ = m.Get(ctx, "aqua:tanks:demo")
	require.False(t, ok)
}

func TestNewRedisConstructs(t *testing.T) {
	c := NewRedis("localhost:6379", "")
	require.NotNil(t, c)
	require.NotNil(t, NewRedisFromClient(c.client))
}
