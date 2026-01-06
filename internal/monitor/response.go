package monitor

import (
	"time"

	"github.com/google/uuid"
)

func (m *Monitor) ToResponse() *MonitorResponse {
	return &MonitorResponse{
		ID:            m.ID,
		Name:          m.Name,
		URL:           m.URL,
		Interval:      m.Interval,
		Timeout:       m.Timeout,
		UserID:        m.UserID,
		CreatedAt:     m.CreatedAt,
		UpdatedAt:     m.UpdatedAt,
		Status:        m.Status,
		LastCheckedAt: m.LastCheckedAt,
	}
}

type MonitorResponse struct {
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

type GetMonitorResponse struct {
	Monitor *MonitorResponse `json:"monitor"`
}

type MonitorListResponse struct {
	Monitors []*MonitorResponse `json:"monitors"`
}

type MonitorCreateResponse struct {
	Monitor *MonitorResponse `json:"monitor"`
}

type CheckResultResponse struct {
	ID           uuid.UUID `json:"id"`
	MonitorID    uuid.UUID `json:"monitor_id"`
	StatusCode   int       `json:"status_code"`
	Latency      int       `json:"latency"`
	IsSuccess    bool      `json:"is_success"`
	ErrorMessage string    `json:"error_message"`
	CreatedAt    time.Time `json:"created_at"`
}

func (c *CheckResult) ToResponse() *CheckResultResponse {
	return &CheckResultResponse{
		ID:           c.ID,
		MonitorID:    c.MonitorID,
		StatusCode:   c.StatusCode,
		Latency:      c.Latency,
		IsSuccess:    c.IsSuccess,
		ErrorMessage: c.ErrorMessage,
		CreatedAt:    c.CreatedAt,
	}
}

type GetCheckResultsResponse struct {
	Results []*CheckResultResponse `json:"results"`
}
