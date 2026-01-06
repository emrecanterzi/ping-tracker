package worker

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/emrecanterzi/ping-tracker/internal/monitor"
	"github.com/emrecanterzi/ping-tracker/internal/ws"
	"github.com/google/uuid"
)

type Job struct {
	monitorId uuid.UUID
	userId    uuid.UUID
	url       string
	interval  int
	timeout   int
}

type Worker struct {
	ctx      context.Context
	id       int
	jobQueue chan *Job
	client   *http.Client
	repo     monitor.MonitorRepository
	hub      *ws.Hub
}

func NewWorker(ctx context.Context, id int, jobQueue chan *Job, repo monitor.MonitorRepository, hub *ws.Hub) *Worker {
	return &Worker{ctx: ctx, id: id, jobQueue: jobQueue, client: &http.Client{Timeout: time.Second * 10}, repo: repo, hub: hub}
}

func (w *Worker) Start() {
	go func() {
		for job := range w.jobQueue {
			w.executeJob(job)
		}
	}()
}

func (w *Worker) executeJob(job *Job) {
	var (
		statusCode int
		isSuccess  bool
		errMsg     string
	)
	startTime := time.Now()

	defer func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), time.Second*2)
		defer cancel()
		w.repo.UpdateMonitorStatus(cleanupCtx, job.monitorId, monitor.MonitorStatusIdle)
	}()

	defer func() {
		latency := int(time.Since(startTime).Milliseconds())
		result, err := w.saveResult(job.monitorId, statusCode, latency, isSuccess, errMsg)
		if err != nil {
			fmt.Println("Error: ", err)
			return
		}
		w.hub.Broadcast <- ws.Message{
			Type:   ws.UpdateMonitorStatus,
			Data:   result.ToResponse(),
			UserID: job.userId,
		}
	}()

	reqCtx, cancel := context.WithTimeout(w.ctx, time.Second*time.Duration(job.timeout))
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, job.url, nil)
	if err != nil {
		statusCode = http.StatusInternalServerError
		isSuccess = false

		errMsg = err.Error()
		return
	}

	res, err := w.client.Do(req)
	if err != nil {
		statusCode = http.StatusInternalServerError
		isSuccess = false

		errMsg = err.Error()
		return
	}

	if res == nil {
		statusCode = http.StatusInternalServerError
		isSuccess = false

		errMsg = "response is nil"
		return
	}

	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		statusCode = res.StatusCode
		isSuccess = false

		errMsg = fmt.Sprintf("response status code is %d", res.StatusCode)
		return
	}

	statusCode = res.StatusCode
	isSuccess = true
	errMsg = ""

	fmt.Printf("Job completed: %s, Url: %s, Time: %s, Status: %d\n", job.monitorId.String(), job.url, time.Since(startTime), res.StatusCode)
}

func (w *Worker) saveResult(monitorId uuid.UUID, statusCode int, latency int, isOk bool, errorMessage string) (result *monitor.CheckResult, err error) {
	checkResult := &monitor.CheckResult{
		MonitorID:    monitorId,
		StatusCode:   statusCode,
		Latency:      latency,
		IsSuccess:    isOk,
		ErrorMessage: errorMessage,
	}

	_, err = w.repo.CreateCheckResult(context.Background(), checkResult)

	if err != nil {
		fmt.Println("Error: ", err)
		return nil, err
	}
	return checkResult, nil
}
