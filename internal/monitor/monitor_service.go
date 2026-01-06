package monitor

import (
	"context"

	"github.com/google/uuid"
)

type monitorService struct {
	repo MonitorRepository
}

func NewMonitorService(repo MonitorRepository) MonitorService {
	return &monitorService{repo: repo}
}

func (s *monitorService) CreateMonitor(ctx context.Context, userId uuid.UUID, name string, url string, interval int, timeout int) (*Monitor, error) {
	monitor := &Monitor{
		Name:     name,
		URL:      url,
		Interval: interval,
		Timeout:  timeout,
	}
	return s.repo.CreateMonitor(ctx, userId, monitor)
}

func (s *monitorService) GetMonitorById(ctx context.Context, userId uuid.UUID, id uuid.UUID) (*Monitor, error) {
	return s.repo.GetMonitorById(ctx, userId, id)
}

func (s *monitorService) GetAllMonitors(ctx context.Context, userId uuid.UUID) ([]*Monitor, error) {
	return s.repo.GetAllMonitors(ctx, userId)
}

func (s *monitorService) UpdateMonitor(ctx context.Context, userId uuid.UUID, id uuid.UUID, name string, url string, interval int, timeout int) (*Monitor, error) {
	return s.repo.UpdateMonitor(ctx, userId, id, name, url, interval, timeout)
}

func (s *monitorService) DeleteMonitor(ctx context.Context, userId uuid.UUID, id uuid.UUID) error {
	return s.repo.DeleteMonitor(ctx, userId, id)
}

func (s *monitorService) GetCheckResultsByMonitorId(ctx context.Context, userId uuid.UUID, monitorId uuid.UUID, limit int) ([]*CheckResult, error) {
	_, err := s.repo.GetMonitorById(ctx, userId, monitorId)
	if err != nil {
		return nil, err
	}

	return s.repo.GetCheckResultsByMonitorId(ctx, monitorId, limit)
}
