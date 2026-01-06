package monitor

import (
	"context"

	"github.com/google/uuid"
)

type MonitorRepository interface {
	CreateMonitor(ctx context.Context, userId uuid.UUID, monitor *Monitor) (*Monitor, error)
	GetMonitorById(ctx context.Context, userId uuid.UUID, id uuid.UUID) (*Monitor, error)
	GetAllMonitors(ctx context.Context, userId uuid.UUID) ([]*Monitor, error)
	DeleteMonitor(ctx context.Context, userId uuid.UUID, id uuid.UUID) error
	UpdateMonitor(ctx context.Context, userId uuid.UUID, id uuid.UUID, name string, url string, interval int, timeout int) (*Monitor, error)
	UpdateMonitorStatus(ctx context.Context, id uuid.UUID, status MonitorStatus) error
	CleanUpStaleMonitors(ctx context.Context, timeoutMinutes int) error
	CreateCheckResult(ctx context.Context, checkResult *CheckResult) (*CheckResult, error)
	GetCheckResultsByMonitorId(ctx context.Context, monitorId uuid.UUID, limit int) ([]*CheckResult, error)
}
