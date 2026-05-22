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
	Preferences []string `json:"preferences"`
}

type SimilarUsersResult struct {
	UserID        string    `json:"user_id"`
	SimilarUsers  []string  `json:"similar_users"`
	CacheHit      bool      `json:"cache_hit"`
	ProcessedStat int       `json:"processed_count"`
}

// Каталог пользователей для демонстрации collaborative filtering.
var catalog = map[string][]string{
	"u1": {"tech", "games", "music"},
	"u2": {"tech", "books", "science"},
	"u3": {"books", "art", "travel"},
	"u4": {"games", "sports", "tech"},
	"u5": {"music", "movies", "art"},
}

func main() {
	store, err := mas.NewStateStore(env("AGENT_ID", "similar-users-finder-1"))
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	cfg := mas.Config{
		AgentID:      env("AGENT_ID", "similar-users-finder-1"),
		TaskType:     "find_similar_users",
		Skill:        0.9,
		BaseCost:     2.5,
		Availability: 0.85,
	}

	process := func(ctx context.Context, task mas.Task) (string, error) {
		var profile UserProfile
		if err := json.Unmarshal([]byte(task.Payload), &profile); err != nil {
			return "", err
		}

		cacheKey := profile.UserID + ":" + join(profile.Preferences)
		if cached, ok := store.GetCached(cacheKey); ok {
			_ = store.IncProcessed(ctx)
			var res SimilarUsersResult
			_ = json.Unmarshal([]byte(cached), &res)
			res.CacheHit = true
			res.ProcessedStat = store.Stats().ProcessedCount
			out, _ := json.Marshal(res)
			return string(out), nil
		}

		mas.WaitBrief(50)
		similar := findSimilar(profile)
		res := SimilarUsersResult{
			UserID:        profile.UserID,
			SimilarUsers:  similar,
			CacheHit:      false,
			ProcessedStat: store.Stats().ProcessedCount + 1,
		}
		out, _ := json.Marshal(res)
		store.SetCached(cacheKey, string(out))
		_ = store.IncProcessed(ctx)
		return string(out), nil
	}

	if err := mas.RunAgent(cfg, process, func(t mas.Task) mas.Bid {
		bid := mas.DefaultBid(cfg, t)
		stats := store.Stats()
		if stats.ProcessedCount > 100 {
			bid.Availability *= 0.8
		}
		return bid
	}); err != nil {
		log.Fatal(err)
	}
}

func findSimilar(p UserProfile) []string {
	scores := map[string]int{}
	for uid, prefs := range catalog {
		if uid == p.UserID {
			continue
		}
		scores[uid] = overlap(p.Preferences, prefs)
	}
	type pair struct {
		id    string
		score int
	}
	var ranked []pair
	for id, sc := range scores {
		if sc > 0 {
			ranked = append(ranked, pair{id, sc})
		}
	}
	// simple sort
	for i := 0; i < len(ranked); i++ {
		for j := i + 1; j < len(ranked); j++ {
			if ranked[j].score > ranked[i].score {
				ranked[i], ranked[j] = ranked[j], ranked[i]
			}
		}
	}
	out := []string{}
	for i, p := range ranked {
		if i >= 3 {
			break
		}
		out = append(out, p.id)
	}
	if len(out) == 0 {
		out = []string{"u2", "u4"}
	}
	return out
}

func overlap(a, b []string) int {
	set := map[string]bool{}
	for _, x := range a {
		set[x] = true
	}
	n := 0
	for _, x := range b {
		if set[x] {
			n++
		}
	}
	return n
}

func join(s []string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func env(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
