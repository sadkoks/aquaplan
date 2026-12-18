package cache

import (
	"context"
	"encoding/json"
	"time"
)

func GetJSON[T any](ctx context.Context, c Cache, key string) (T, bool, error) {
	var zero T
	if c == nil {
		return zero, false, nil
	}
	raw, ok, err := c.Get(ctx, key)
	if err != nil || !ok {
		return zero, false, err
	}
	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		return zero, false, nil
	}
	return v, true, nil
}

func SetJSON(ctx context.Context, c Cache, key string, v any, ttl time.Duration) error {
	if c == nil {
		return nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	return c.Set(ctx, key, b, ttl)
}

func Aside[T any](ctx context.Context, c Cache, key string, ttl time.Duration, load func() (T, error)) (T, error) {
	if hit, ok, err := GetJSON[T](ctx, c, key); err == nil && ok {
		return hit, nil
	}
	v, err := load()
	if err != nil {
		var zero T
		return zero, err
	}
	_ = SetJSON(ctx, c, key, v, ttl)
	return v, nil
}
