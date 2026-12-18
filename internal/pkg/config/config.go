package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	ServiceName    string
	HTTPAddr       string
	GRPCAddr       string
	OwnerDefault   string
	ShardCount     int
	PostgresDSNs   []string
	RedisAddr      string
	RedisPassword  string
	KafkaBrokers   []string
	AquariumGRPC   string
	SeedOnStart    bool
	ScanInterval   time.Duration
	CacheTTL       time.Duration
}

func FromEnv(serviceName string) Config {
	shardCount := envInt("SHARD_COUNT", 2)
	dsns := envList("POSTGRES_DSNS", defaultDSNs(shardCount))
	if len(dsns) != shardCount {
		// выравниваем: если DSN меньше числа шардов — режем count, иначе режем список
		if len(dsns) < shardCount {
			shardCount = len(dsns)
		} else {
			dsns = dsns[:shardCount]
		}
	}
	return Config{
		ServiceName:   serviceName,
		HTTPAddr:      env("HTTP_ADDR", ":8080"),
		GRPCAddr:      env("GRPC_ADDR", ":9090"),
		OwnerDefault:  env("DEFAULT_OWNER", "demo"),
		ShardCount:    shardCount,
		PostgresDSNs:  dsns,
		RedisAddr:     env("REDIS_ADDR", "localhost:6379"),
		RedisPassword: env("REDIS_PASSWORD", ""),
		KafkaBrokers:  envList("KAFKA_BROKERS", []string{"localhost:9092"}),
		AquariumGRPC:  env("AQUARIUM_GRPC_ADDR", "localhost:9090"),
		SeedOnStart:   envBool("SEED_ON_START", true),
		ScanInterval:  time.Duration(envInt("SCAN_INTERVAL_SECONDS", 30)) * time.Second,
		CacheTTL:      time.Duration(envInt("CACHE_TTL_SECONDS", 60)) * time.Second,
	}
}

func defaultDSNs(n int) []string {
	out := make([]string, 0, n)
	for i := 0; i < n; i++ {
		port := 5432 + i
		out = append(out, fmt.Sprintf(
			"postgres://aqua:aqua@localhost:%d/aquarium?sslmode=disable", port,
		))
	}
	return out
}

func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) int {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return n
}

func envBool(key string, fallback bool) bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	switch v {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return fallback
	}
}

func envList(key string, fallback []string) []string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	parts := strings.Split(v, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	if len(out) == 0 {
		return fallback
	}
	return out
}
