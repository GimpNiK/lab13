package mas

import (
	"context"
	"encoding/json"
	"log"
	"os"
	"time"

	"github.com/nats-io/nats.go"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
)

const (
	SubjectTasksProcess   = "tasks.process"
	SubjectTasksCompleted = "tasks.completed"
	SubjectAuctionRequest = "tasks.auction.request"
	SubjectAuctionBid     = "tasks.auction.bid"
)

// Processor обрабатывает задачу предметной области.
type Processor func(ctx context.Context, task Task) (string, error)

// BidEvaluator оценивает ставку агента на аукционе.
type BidEvaluator func(task Task) Bid

// Config параметров агента.
type Config struct {
	AgentID     string
	TaskType    string
	Skill       float64
	BaseCost    float64
	Availability float64
}

// RunAgent запускает NATS-подписчика с трассировкой и аукционом.
func RunAgent(cfg Config, process Processor, bidEval BidEvaluator) error {
	natsURL := os.Getenv("NATS_URL")
	if natsURL == "" {
		natsURL = nats.DefaultURL
	}
	if cfg.AgentID == "" {
		cfg.AgentID = "agent-unknown"
	}
	if cfg.TaskType == "" {
		cfg.TaskType = "generic"
	}

	shutdown, err := InitTracer(cfg.AgentID)
	if err != nil {
		log.Printf("otel init warning: %v", err)
	} else {
		defer func() { _ = shutdown(context.Background()) }()
	}

	nc, err := nats.Connect(natsURL)
	if err != nil {
		return err
	}
	defer nc.Close()

	tracer := otel.Tracer(cfg.AgentID)

	_, err = nc.Subscribe(SubjectTasksProcess+"."+cfg.TaskType, func(m *nats.Msg) {
		var task Task
		if err := json.Unmarshal(m.Data, &task); err != nil {
			log.Printf("invalid task: %v", err)
			return
		}
		ctx, span := tracer.Start(context.Background(), "process."+task.Type)
		span.SetAttributes(
			attribute.String("task.id", task.ID),
			attribute.String("agent.id", cfg.AgentID),
		)

		output, procErr := process(ctx, task)
		success := procErr == nil
		if procErr != nil {
			output = procErr.Error()
		}

		result := Result{
			TaskID:  task.ID,
			Success: success,
			Output:  output,
			AgentID: cfg.AgentID,
		}
		data, _ := json.Marshal(result)
		_ = nc.Publish(SubjectTasksCompleted, data)
		span.End()
		log.Printf("[%s] task %s done success=%v", cfg.AgentID, task.ID, success)
	})
	if err != nil {
		return err
	}

	_, err = nc.Subscribe(SubjectAuctionRequest+"."+cfg.TaskType, func(m *nats.Msg) {
		var req AuctionRequest
		if err := json.Unmarshal(m.Data, &req); err != nil {
			return
		}
		task := Task{ID: req.TaskID, Type: req.TaskType, Payload: req.Payload}
		bid := bidEval(task)
		bid.AgentID = cfg.AgentID
		bid.TaskType = cfg.TaskType
		bid.TaskID = req.TaskID
		data, _ := json.Marshal(bid)
		_ = nc.Publish(SubjectAuctionBid, data)
	})
	if err != nil {
		return err
	}

	log.Printf("Agent %s listening on %s.%s", cfg.AgentID, SubjectTasksProcess, cfg.TaskType)
	select {}
}

// DefaultBid строит ставку по конфигу и размеру payload.
func DefaultBid(cfg Config, task Task) Bid {
	load := float64(len(task.Payload)) / 1000.0
	return Bid{
		TaskID:       task.ID,
		AgentID:      cfg.AgentID,
		TaskType:     cfg.TaskType,
		Cost:         cfg.BaseCost + load*0.1,
		Skill:        cfg.Skill,
		Availability: cfg.Availability,
	}
}
