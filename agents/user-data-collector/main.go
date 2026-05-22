package main

import (
	"context"
	"encoding/json"
	"log"
	"os"

	"github.com/gimpelson/lab13/pkg/mas"
)

type UserProfile struct {
	UserID      string   `json:"user_id"`
	Age         int      `json:"age"`
	Preferences []string `json:"preferences"`
	History     []string `json:"history"`
}

func main() {
	cfg := mas.Config{
		AgentID:      env("AGENT_ID", "user-data-collector-1"),
		TaskType:     "collect_user_data",
		Skill:        0.95,
		BaseCost:     1.0,
		Availability: 0.99,
	}

	process := func(ctx context.Context, task mas.Task) (string, error) {
		var raw map[string]any
		if err := json.Unmarshal([]byte(task.Payload), &raw); err != nil {
			return "", err
		}
		profile := UserProfile{
			UserID:      str(raw, "user_id"),
			Age:         intVal(raw, "age"),
			Preferences: strSlice(raw, "preferences"),
			History:     strSlice(raw, "history"),
		}
		if profile.UserID == "" {
			profile.UserID = "anonymous"
		}
		if len(profile.Preferences) == 0 {
			profile.Preferences = []string{"tech", "books"}
		}
		out, _ := json.Marshal(profile)
		return string(out), nil
	}

	if err := mas.RunAgent(cfg, process, func(t mas.Task) mas.Bid {
		return mas.DefaultBid(cfg, t)
	}); err != nil {
		log.Fatal(err)
	}
}

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func str(m map[string]any, k string) string {
	if v, ok := m[k].(string); ok {
		return v
	}
	return ""
}

func intVal(m map[string]any, k string) int {
	switch v := m[k].(type) {
	case float64:
		return int(v)
	case int:
		return v
	default:
		return 0
	}
}

func strSlice(m map[string]any, k string) []string {
	arr, ok := m[k].([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(arr))
	for _, it := range arr {
		if s, ok := it.(string); ok {
			out = append(out, s)
		}
	}
	return out
}
