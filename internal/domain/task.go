package domain

import "time"

type TaskStatus string

const (
	StatusPending   TaskStatus = "pending"
	StatusRunning   TaskStatus = "running"
	StatusPaused    TaskStatus = "paused"
	StatusCompleted TaskStatus = "completed"
	StatusFailed    TaskStatus = "failed"
)

type Task struct {
	ID        string            `json:"id"`
	URLs      []string          `json:"urls"`
	Status    TaskStatus        `json:"status"`
	Progress  map[string]string `json:"progress"`
	CreatedAt time.Time         `json:"createdAt"`
	UpdatedAt time.Time         `json:"updatedAt"`
}

func (t TaskStatus) String() string {
	return string(t)
}
