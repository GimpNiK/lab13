package main

import (
	"context"
	"encoding/json"
	"log"
	"os"

	"github.com/gimpelson/lab13/pkg/mas"
)

type EvalInput struct {
	UserID          string `json:"user_id"`
	Recommendations []struct {
		ItemID   string  `json:"item_id"`
		Title    string  `json:"title"`
		Category string  `json:"category"`
		Score    float64 `json:"score"`
	} `json:"recommendations"`
}

type ScoredItem struct {
	ItemID    string  `json:"item_id"`
	Title     string  `json:"title"`
	Relevance float64 `json:"relevance"`
}

func main() {
	cfg := mas.Config{
		AgentID:      env("AGENT_ID", "relevance-evaluator-1"),
		TaskType:     "evaluate_relevance",
		Skill:        0.93,
		BaseCost:     1.5,
		Availability: 0.97,
	}

	process := func(ctx context.Context, task mas.Task) (string, error) {
		var input EvalInput
		if err := json.Unmarshal([]byte(task.Payload), &input); err != nil {
			return "", err
		}
		scored := []ScoredItem{}
		for _, r := range input.Recommendations {
			rel := r.Score * 0.7
			if rel > 1 {
				rel = 1
			}
			if rel < 0.1 {
				rel = 0.1
			}
			scored = append(scored, ScoredItem{
				ItemID:    r.ItemID,
				Title:     r.Title,
				Relevance: rel,
			})
		}
		avg := 0.0
		for _, s := range scored {
			avg += s.Relevance
		}
		if len(scored) > 0 {
			avg /= float64(len(scored))
		}
		out, _ := json.Marshal(map[string]any{
			"user_id":          input.UserID,
			"scored_items":     scored,
			"avg_relevance":    avg,
			"passed_threshold": avg >= 0.5,
		})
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
