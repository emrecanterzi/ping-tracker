package monitor

import (
	"context"

	"github.com/google/uuid"
)

type MonitorService interface {
	CreateMonitor(ctx context.Context, userId uuid.UUID, name string, url string, interval int, timeout int) (*Monitor, error)
	GetMonitorById(ctx context.Context, userId uuid.UUID, id uuid.UUID) (*Monitor, error)
	GetAllMonitors(ctx context.Context, userId uuid.UUID) ([]*Monitor, error)
	UpdateMonitor(ctx context.Context, userId uuid.UUID, id uuid.UUID, name string, url string, interval int, timeout int) (*Monitor, error)
	DeleteMonitor(ctx context.Context, userId uuid.UUID, id uuid.UUID) error

	GetCheckResultsByMonitorId(ctx context.Context, userId uuid.UUID, monitorId uuid.UUID, limit int) ([]*CheckResult, error)
}
