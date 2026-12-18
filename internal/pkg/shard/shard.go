package shard

import (
	"fmt"
	"hash/fnv"
	"strings"
)

const Algorithm = "fnv32a(aquarium_id) % shard_count"

// Router назначает PostgreSQL-шард по aquarium_id.
// Одинаковая функция используется aquarium-service и schedule-service,
// чтобы задачи ухода лежали на том же индексе шарда, что и аквариум.
type Router struct {
	count int
}

func NewRouter(count int) (*Router, error) {
	if count < 1 {
		return nil, fmt.Errorf("shard count must be >= 1, got %d", count)
	}
	return &Router{count: count}, nil
}

func MustRouter(count int) *Router {
	r, err := NewRouter(count)
	if err != nil {
		panic(err)
	}
	return r
}

func (r *Router) Count() int {
	return r.count
}

func (r *Router) Index(aquariumID string) int {
	return Index(aquariumID, r.count)
}

func (r *Router) ValidateID(aquariumID string) error {
	if strings.TrimSpace(aquariumID) == "" {
		return fmt.Errorf("aquarium_id is required for shard routing")
	}
	return nil
}

func Index(aquariumID string, shardCount int) int {
	if shardCount <= 1 {
		return 0
	}
	h := fnv.New32a()
	_, _ = h.Write([]byte(aquariumID))
	return int(h.Sum32() % uint32(shardCount))
}

func Assignment(aquariumID string, shardCount int) AssignmentInfo {
	idx := Index(aquariumID, shardCount)
	return AssignmentInfo{
		AquariumID: aquariumID,
		ShardIndex: idx,
		ShardCount: shardCount,
		Algorithm:  Algorithm,
		Key:        Key(idx),
	}
}

type AssignmentInfo struct {
	AquariumID string `json:"aquarium_id"`
	ShardIndex int    `json:"shard_index"`
	ShardCount int    `json:"shard_count"`
	Algorithm  string `json:"algorithm"`
	Key        string `json:"shard_key"`
}

func Key(index int) string {
	return fmt.Sprintf("shard-%d", index)
}
