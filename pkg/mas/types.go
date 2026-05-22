package mas

// Task — сообщение задачи от оркестратора.
type Task struct {
	ID      string `json:"id"`
	Type    string `json:"type"`
	Payload string `json:"payload"`
}

// Result — ответ агента оркестратору.
type Result struct {
	TaskID  string `json:"task_id"`
	Success bool   `json:"success"`
	Output  string `json:"output"`
	AgentID string `json:"agent_id,omitempty"`
}

// Bid — ставка агента на аукционе распределения задач.
type Bid struct {
	TaskID       string  `json:"task_id"`
	AgentID      string  `json:"agent_id"`
	TaskType     string  `json:"task_type"`
	Cost         float64 `json:"cost"`
	Skill        float64 `json:"skill"`
	Availability float64 `json:"availability"`
}

// AuctionRequest — запрос оркестратора на торги.
type AuctionRequest struct {
	TaskID   string `json:"task_id"`
	TaskType string `json:"task_type"`
	Payload  string `json:"payload"`
	Timeout  int    `json:"timeout_ms"`
}
