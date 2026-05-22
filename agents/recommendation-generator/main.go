package main

import (
	"context"
	"encoding/json"
	"log"
	"os"

	"github.com/gimpelson/lab13/pkg/mas"
)

type SimilarInput struct {
	UserID       string   `json:"user_id"`
	SimilarUsers []string `json:"similar_users"`
}

type Recommendation struct {
	ItemID   string  `json:"item_id"`
	Title    string  `json:"title"`
	Category string  `json:"category"`
	Score    float64 `json:"score"`
}

var itemDB = map[string]Recommendation{
	"item-101": {ItemID: "item-101", Title: "Go in Action", Category: "tech", Score: 0.9},
	"item-102": {ItemID: "item-102", Title: "Sci-Fi Anthology", Category: "books", Score: 0.8},
	"item-103": {ItemID: "item-103", Title: "Indie Game Bundle", Category: "games", Score: 0.85},
	"item-104": {ItemID: "item-104", Title: "Jazz Collection", Category: "music", Score: 0.75},
	"item-105": {ItemID: "item-105", Title: "Travel Guide: Alps", Category: "travel", Score: 0.7},
}

var userItems = map[string][]string{
	"u1": {"item-101", "item-103"},
	"u2": {"item-101", "item-102"},
	"u3": {"item-102", "item-105"},
	"u4": {"item-103", "item-104"},
	"u5": {"item-104", "item-105"},
}

func main() {
	cfg := mas.Config{
		AgentID:      env("AGENT_ID", "recommendation-generator-1"),
		TaskType:     "generate_recommendations",
		Skill:        0.88,
		BaseCost:     3.0,
		Availability: 0.92,
	}

	process := func(ctx context.Context, task mas.Task) (string, error) {
		var input SimilarInput
		if err := json.Unmarshal([]byte(task.Payload), &input); err != nil {
			return "", err
		}
		seen := map[string]bool{}
		recs := []Recommendation{}
		for _, su := range input.SimilarUsers {
			for _, itemID := range userItems[su] {
				if seen[itemID] {
					continue
				}
				seen[itemID] = true
				if item, ok := itemDB[itemID]; ok {
					recs = append(recs, item)
				}
			}
		}
		if len(recs) == 0 {
			recs = []Recommendation{itemDB["item-101"], itemDB["item-102"]}
		}
		out, _ := json.Marshal(map[string]any{
			"user_id":         input.UserID,
			"recommendations": recs,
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
