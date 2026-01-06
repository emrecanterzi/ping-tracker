package monitor

import (
	"time"

	"github.com/google/uuid"
)

type MonitorStatus string

const (
	MonitorStatusIdle       MonitorStatus = "idle"
	MonitorStatusProcessing MonitorStatus = "processing"
	MonitorStatusPaused     MonitorStatus = "paused"
)

type Monitor struct {
	ID            uuid.UUID     `json:"id"`
	Name          string        `json:"name"`
	URL           string        `json:"url"`
	Interval      int           `json:"interval"`
	Timeout       int           `json:"timeout"`
	UserID        uuid.UUID     `json:"user_id"`
	Status        MonitorStatus `json:"status"`
	CreatedAt     time.Time     `json:"created_at"`
	UpdatedAt     time.Time     `json:"updated_at"`
	LastCheckedAt time.Time     `json:"last_checked_at"`
}

type CheckResult struct {
	ID           uuid.UUID `json:"id"`
	MonitorID    uuid.UUID `json:"monitor_id"`
	StatusCode   int       `json:"status_code"`
	Latency      int       `json:"latency"`
	IsSuccess    bool      `json:"is_success"`
	ErrorMessage string    `json:"error_message"`
	CreatedAt    time.Time `json:"created_at"`
}
