package worker

import (
	"context"

	"github.com/emrecanterzi/ping-tracker/internal/monitor"
	"github.com/emrecanterzi/ping-tracker/internal/ws"
)

type WorkerPool struct {
	ctx        context.Context
	workers    map[int]*Worker
	maxWorkers int
	jobQueue   chan *Job
	repo       monitor.MonitorRepository
	hub        *ws.Hub
}

func NewWorkerPool(ctx context.Context, maxWorkers int, jobQueue chan *Job, repo monitor.MonitorRepository, hub *ws.Hub) *WorkerPool {
	return &WorkerPool{
		ctx:        ctx,
		workers:    make(map[int]*Worker),
		maxWorkers: maxWorkers,
		jobQueue:   jobQueue,
		repo:       repo,
		hub:        hub,
	}
}

func (wp *WorkerPool) Start() {
	for i := 1; i <= wp.maxWorkers; i++ {
		worker := NewWorker(wp.ctx, i, wp.jobQueue, wp.repo, wp.hub)
		worker.Start()
		wp.workers[i] = worker
	}
}
