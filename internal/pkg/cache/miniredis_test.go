package cache

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestRedisCacheAsideWithMiniredis(t *testing.T) {
	mr := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	c := NewRedisFromClient(client)
	ctx := context.Background()
	require.NoError(t, c.Ping(ctx))

	_, ok, err := c.Get(ctx, "missing")
	require.NoError(t, err)
	require.False(t, ok)

	require.NoError(t, c.Set(ctx, TankKey("t1"), []byte(`{"id":"t1"}`), time.Minute))
	raw, ok, err := c.Get(ctx, TankKey("t1"))
	require.NoError(t, err)
	require.True(t, ok)
	require.Contains(t, string(raw), "t1")

	require.NoError(t, SetJSON(ctx, c, TankListKey("demo"), []string{"t1", "t2"}, time.Minute))
	list, ok, err := GetJSON[[]string](ctx, c, TankListKey("demo"))
	require.NoError(t, err)
	require.True(t, ok)
	require.Equal(t, []string{"t1", "t2"}, list)

	require.NoError(t, c.Set(ctx, TaskListKey("tank-a", nil), []byte("all"), time.Minute))
	require.NoError(t, c.Set(ctx, TaskListKey("tank-a", []string{"pending"}), []byte("p"), time.Minute))
	require.NoError(t, c.Set(ctx, TaskListKey("tank-b", nil), []byte("other"), time.Minute))
	require.NoError(t, c.DeletePrefix(ctx, TaskListPrefix("tank-a")))
	_, ok, err = c.Get(ctx, TaskListKey("tank-a", nil))
	require.NoError(t, err)
	require.False(t, ok)
	_, ok, err = c.Get(ctx, TaskListKey("tank-b", nil))
	require.NoError(t, err)
	require.True(t, ok)

	require.NoError(t, c.Delete(ctx, TankKey("t1")))
	_, ok, _ = c.Get(ctx, TankKey("t1"))
	require.False(t, ok)
	require.NoError(t, c.Close())
}

func TestAsideLoaderAndKeys(t *testing.T) {
	ctx := context.Background()
	m := NewMemory()
	loads := 0
	load := func() (int, error) {
		loads++
		return 7, nil
	}
	v, err := Aside(ctx, m, "n", time.Minute, load)
	require.NoError(t, err)
	require.Equal(t, 7, v)
	v, err = Aside(ctx, m, "n", time.Minute, load)
	require.NoError(t, err)
	require.Equal(t, 7, v)
	require.Equal(t, 1, loads)

	require.Equal(t, "aqua:tank:1", TankKey("1"))
	require.Equal(t, "aqua:tanks:demo", TankListKey("demo"))
	require.Equal(t, "sched:tasks:t:all", TaskListKey("t", nil))
	require.Equal(t, "sched:tasks:t:pending+due", TaskListKey("t", []string{"pending", "due"}))

	require.NoError(t, m.Set(ctx, "sched:tasks:t:all", []byte("x"), 0))
	require.NoError(t, m.Set(ctx, "sched:tasks:t:pending", []byte("y"), 0))
	require.NoError(t, m.DeletePrefix(ctx, "sched:tasks:t"))
	_, ok, _ := m.Get(ctx, "sched:tasks:t:all")
	require.False(t, ok)

	_, ok, err = GetJSON[int](ctx, nil, "n")
	require.NoError(t, err)
	require.False(t, ok)
	require.NoError(t, SetJSON(ctx, nil, "n", 1, time.Second))
	require.Error(t, SetJSON(ctx, m, "bad", make(chan int), time.Second))
}
