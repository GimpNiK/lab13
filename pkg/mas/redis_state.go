package mas

import (
	"context"
	"encoding/json"
	"os"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// AgentState — персистентное состояние агента в Redis.
type AgentState struct {
	ProcessedCount int               `json:"processed_count"`
	CacheHits      int               `json:"cache_hits"`
	ResultCache    map[string]string `json:"result_cache"`
}

// StateStore управляет сохранением состояния агента.
type StateStore struct {
	client *redis.Client
	prefix string
	state  AgentState
}

func NewStateStore(agentID string) (*StateStore, error) {
	addr := os.Getenv("REDIS_URL")
	if addr == "" {
		addr = "localhost:6379"
	}
	rdb := redis.NewClient(&redis.Options{Addr: addr})
	s := &StateStore{
		client: rdb,
		prefix: "agent:state:" + agentID,
		state: AgentState{
			ResultCache: make(map[string]string),
		},
	}
	if err := s.Load(context.Background()); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *StateStore) Load(ctx context.Context) error {
	data, err := s.client.Get(ctx, s.prefix).Bytes()
	if err == redis.Nil {
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(data, &s.state)
}

func (s *StateStore) Save(ctx context.Context) error {
	data, err := json.Marshal(s.state)
	if err != nil {
		return err
	}
	return s.client.Set(ctx, s.prefix, data, 0).Err()
}

func (s *StateStore) Stats() AgentState {
	return s.state
}

func (s *StateStore) GetCached(key string) (string, bool) {
	v, ok := s.state.ResultCache[key]
	if ok {
		s.state.CacheHits++
	}
	return v, ok
}

func (s *StateStore) SetCached(key, value string) {
	if len(s.state.ResultCache) > 500 {
		s.state.ResultCache = make(map[string]string)
	}
	s.state.ResultCache[key] = value
}

func (s *StateStore) IncProcessed(ctx context.Context) error {
	s.state.ProcessedCount++
	return s.Save(ctx)
}

func (s *StateStore) Close() error {
	return s.client.Close()
}

// ParseFloat helper for payloads.
func ParseFloat(s string, def float64) float64 {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return def
	}
	return v
}

// WaitBrief — небольшая задержка при «тяжёлой» задаче.
func WaitBrief(ms int) {
	time.Sleep(time.Duration(ms) * time.Millisecond)
}
