package worker

import (
	"context"
	"log"
	"time"

	"github.com/emrecanterzi/ping-tracker/internal/monitor"
)

type Scheduler struct {
	ctx         context.Context
	jobQueue    chan *Job
	workerPool  *WorkerPool
	monitorRepo *monitor.PostgresMonitorRepository
}

func NewScheduler(ctx context.Context, jobQueue chan *Job, workerPool *WorkerPool, monitorRepo *monitor.PostgresMonitorRepository) *Scheduler {
	return &Scheduler{
		ctx:         ctx,
		jobQueue:    jobQueue,
		workerPool:  workerPool,
		monitorRepo: monitorRepo,
	}
}

func (s *Scheduler) Start() {
	ticker := time.NewTicker(time.Second * 5)

	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			monitors, err := s.monitorRepo.GetMonitorsWaitingQueue(s.ctx)
			if err != nil {
				log.Println(err)
				continue
			}

			for _, monitor := range monitors {
				s.jobQueue <- &Job{
					monitorId: monitor.ID,
					userId:    monitor.UserID,
					url:       monitor.URL,
					interval:  monitor.Interval,
					timeout:   monitor.Timeout,
				}
			}
		}
	}
}
