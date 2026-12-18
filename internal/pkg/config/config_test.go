package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestFromEnvDefaults(t *testing.T) {
	t.Setenv("SHARD_COUNT", "")
	t.Setenv("POSTGRES_DSNS", "")
	t.Setenv("HTTP_ADDR", "")
	cfg := FromEnv("aquarium-service")
	require.Equal(t, 2, cfg.ShardCount)
	require.Len(t, cfg.PostgresDSNs, 2)
	require.Equal(t, ":8080", cfg.HTTPAddr)
	require.True(t, cfg.SeedOnStart)
	require.Equal(t, 30*time.Second, cfg.ScanInterval)
}

func TestFromEnvOverrides(t *testing.T) {
	t.Setenv("SHARD_COUNT", "2")
	t.Setenv("POSTGRES_DSNS", "postgres://a, postgres://b")
	t.Setenv("HTTP_ADDR", ":1")
	t.Setenv("GRPC_ADDR", ":2")
	t.Setenv("REDIS_ADDR", "r:1")
	t.Setenv("KAFKA_BROKERS", "k:9092,k2:9092")
	t.Setenv("SEED_ON_START", "false")
	t.Setenv("SCAN_INTERVAL_SECONDS", "5")
	t.Setenv("CACHE_TTL_SECONDS", "10")
	t.Setenv("AQUARIUM_GRPC_ADDR", "aqua:9090")
	cfg := FromEnv("s")
	require.Equal(t, []string{"postgres://a", "postgres://b"}, cfg.PostgresDSNs)
	require.Equal(t, ":1", cfg.HTTPAddr)
	require.False(t, cfg.SeedOnStart)
	require.Equal(t, 5*time.Second, cfg.ScanInterval)
	require.Equal(t, 10*time.Second, cfg.CacheTTL)
	require.Equal(t, "aqua:9090", cfg.AquariumGRPC)
	require.Equal(t, []string{"k:9092", "k2:9092"}, cfg.KafkaBrokers)
}

func TestShardCountAlignsWithDSNs(t *testing.T) {
	t.Setenv("SHARD_COUNT", "4")
	t.Setenv("POSTGRES_DSNS", "a,b")
	cfg := FromEnv("s")
	require.Equal(t, 2, cfg.ShardCount)

	t.Setenv("SHARD_COUNT", "1")
	t.Setenv("POSTGRES_DSNS", "a,b,c")
	cfg = FromEnv("s")
	require.Equal(t, 1, cfg.ShardCount)
	require.Len(t, cfg.PostgresDSNs, 1)
}

func TestEnvHelpers(t *testing.T) {
	t.Setenv("N", "x")
	require.Equal(t, 3, envInt("N", 3))
	t.Setenv("N", "9")
	require.Equal(t, 9, envInt("N", 3))
	t.Setenv("B", "yes")
	require.True(t, envBool("B", false))
	t.Setenv("B", "off")
	require.False(t, envBool("B", true))
	t.Setenv("B", "")
	require.True(t, envBool("B", true))
	t.Setenv("L", " , ")
	require.Equal(t, []string{"z"}, envList("L", []string{"z"}))
}
