package monitor

import (
	"context"
	goerrors "errors"
	"time"

	"github.com/emrecanterzi/ping-tracker/internal/errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresMonitorRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresMonitorRepository(pool *pgxpool.Pool) *PostgresMonitorRepository {
	return &PostgresMonitorRepository{pool: pool}
}

func (r *PostgresMonitorRepository) CreateMonitor(ctx context.Context, userId uuid.UUID, monitor *Monitor) (*Monitor, error) {
	monitor.ID = uuid.New()
	now := time.Now()
	monitor.CreatedAt = now
	monitor.UpdatedAt = now
	monitor.Status = MonitorStatusIdle
	monitor.LastCheckedAt = now

	query := `
		INSERT INTO monitors (
			id, name, url, interval, timeout, user_id, created_at, updated_at, status, last_checked_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING id, name, url, interval, timeout, user_id, created_at, updated_at, status, last_checked_at
	`
	if err := r.pool.QueryRow(ctx, query,
		monitor.ID,
		monitor.Name,
		monitor.URL,
		monitor.Interval,
		monitor.Timeout,
		userId,
		now,
		now,
		MonitorStatusIdle,
		now,
	).Scan(
		&monitor.ID,
		&monitor.Name,
		&monitor.URL,
		&monitor.Interval,
		&monitor.Timeout,
		&monitor.UserID,
		&monitor.CreatedAt,
		&monitor.UpdatedAt,
		&monitor.Status,
		&monitor.LastCheckedAt,
	); err != nil {
		return nil, errors.NewInternal(err)
	}

	return monitor, nil
}

func (r *PostgresMonitorRepository) GetMonitorById(ctx context.Context, userId uuid.UUID, id uuid.UUID) (*Monitor, error) {
	monitor := &Monitor{}
	query := `
		SELECT id, name, url, interval, timeout, user_id, created_at, updated_at, status, last_checked_at
		FROM monitors
		WHERE id = $1 AND user_id = $2
	`
	row := r.pool.QueryRow(ctx, query, id, userId)

	if err := row.Scan(
		&monitor.ID,
		&monitor.Name,
		&monitor.URL,
		&monitor.Interval,
		&monitor.Timeout,
		&monitor.UserID,
		&monitor.CreatedAt,
		&monitor.UpdatedAt,
		&monitor.Status,
		&monitor.LastCheckedAt,
	); err != nil {
		if goerrors.Is(err, pgx.ErrNoRows) {
			return nil, errors.NewNotFound("monitor not found")
		}

		return nil, errors.NewInternal(err)
	}

	return monitor, nil
}

func (r *PostgresMonitorRepository) GetAllMonitors(ctx context.Context, userId uuid.UUID) ([]*Monitor, error) {
	monitors := []*Monitor{}
	query := `
		SELECT id, name, url, interval, timeout, user_id, created_at, updated_at, status, last_checked_at
		FROM monitors
		WHERE user_id = $1
	`
	rows, err := r.pool.Query(ctx, query, userId)
	if err != nil {
		return nil, errors.NewInternal(err)
	}
	defer rows.Close()

	for rows.Next() {
		monitor := &Monitor{}
		if err := rows.Scan(
			&monitor.ID,
			&monitor.Name,
			&monitor.URL,
			&monitor.Interval,
			&monitor.Timeout,
			&monitor.UserID,
			&monitor.CreatedAt,
			&monitor.UpdatedAt,
			&monitor.Status,
			&monitor.LastCheckedAt,
		); err != nil {
			return nil, errors.NewInternal(err)
		}
		monitors = append(monitors, monitor)
	}

	return monitors, nil
}

func (r *PostgresMonitorRepository) UpdateMonitor(ctx context.Context, userId uuid.UUID, id uuid.UUID, name string, url string, interval int, timeout int) (*Monitor, error) {
	monitor := &Monitor{}
	query := `
		UPDATE monitors
		SET name = $2, url = $3, interval = $4, timeout = $5, updated_at = NOW()
		WHERE id = $1 AND user_id = $6
		RETURNING id, name, url, interval, timeout, user_id, created_at, updated_at, status, last_checked_at
	`
	row := r.pool.QueryRow(ctx, query, id, name, url, interval, timeout, userId)

	if err := row.Scan(
		&monitor.ID,
		&monitor.Name,
		&monitor.URL,
		&monitor.Interval,
		&monitor.Timeout,
		&monitor.UserID,
		&monitor.CreatedAt,
		&monitor.UpdatedAt,
		&monitor.Status,
		&monitor.LastCheckedAt,
	); err != nil {
		if goerrors.Is(err, pgx.ErrNoRows) {
			return nil, errors.NewNotFound("monitor not found")
		}

		return nil, errors.NewInternal(err)
	}

	return monitor, nil
}

func (r *PostgresMonitorRepository) DeleteMonitor(ctx context.Context, userId uuid.UUID, id uuid.UUID) error {
	query := `
		DELETE FROM monitors
		WHERE id = $1 AND user_id = $2
	`
	_, err := r.pool.Exec(ctx, query, id, userId)
	if err != nil {
		return errors.NewInternal(err)
	}

	return nil
}

func (r *PostgresMonitorRepository) GetMonitorsWaitingQueue(ctx context.Context) ([]*Monitor, error) {
	monitors := []*Monitor{}
	query := `
		UPDATE monitors
		SET status = 'processing'
		WHERE status = 'idle' 
		AND last_checked_at < NOW() - (interval * INTERVAL '1 second')
		RETURNING id, user_id, url, interval, timeout
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, errors.NewInternal(err)
	}
	defer rows.Close()

	for rows.Next() {
		monitor := &Monitor{}
		if err := rows.Scan(
			&monitor.ID,
			&monitor.UserID,
			&monitor.URL,
			&monitor.Interval,
			&monitor.Timeout,
		); err != nil {
			return nil, errors.NewInternal(err)
		}
		monitors = append(monitors, monitor)
	}

	return monitors, nil
}

func (r *PostgresMonitorRepository) UpdateMonitorStatus(ctx context.Context, id uuid.UUID, status MonitorStatus) error {
	query := `
		UPDATE monitors
		SET status = $1, last_checked_at = NOW()
		WHERE id = $2
	`
	_, err := r.pool.Exec(ctx, query, status, id)
	if err != nil {
		return errors.NewInternal(err)
	}

	return nil
}

func (r *PostgresMonitorRepository) CleanUpStaleMonitors(ctx context.Context, timeoutMinutes int) error {
	query := `
		UPDATE monitors 
		SET status = 'idle' 
		WHERE status = 'processing' 
		AND last_checked_at < NOW() - ($1 * INTERVAL '1 minute')
	`
	_, err := r.pool.Exec(ctx, query, timeoutMinutes)
	return err
}

func (r *PostgresMonitorRepository) CreateCheckResult(ctx context.Context, checkResult *CheckResult) (*CheckResult, error) {
	checkResult.ID = uuid.New()
	checkResult.CreatedAt = time.Now()

	query := `
		INSERT INTO check_results (
			id, monitor_id, status_code, latency_ms, is_success, error_message, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err := r.pool.Exec(ctx, query,
		checkResult.ID,
		checkResult.MonitorID,
		checkResult.StatusCode,
		checkResult.Latency,
		checkResult.IsSuccess,
		checkResult.ErrorMessage,
		checkResult.CreatedAt,
	)

	if err != nil {
		return nil, errors.NewInternal(err)
	}

	return checkResult, nil
}

func (r *PostgresMonitorRepository) GetCheckResultsByMonitorId(ctx context.Context, monitorId uuid.UUID, limit int) ([]*CheckResult, error) {
	checkResults := []*CheckResult{}
	query := `
		SELECT id, monitor_id, status_code, latency_ms, is_success, error_message, created_at
		FROM check_results
		WHERE monitor_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`

	rows, err := r.pool.Query(ctx, query, monitorId, limit)
	if err != nil {
		return nil, errors.NewInternal(err)
	}
	defer rows.Close()

	for rows.Next() {
		checkResult := &CheckResult{}
		if err := rows.Scan(
			&checkResult.ID,
			&checkResult.MonitorID,
			&checkResult.StatusCode,
			&checkResult.Latency,
			&checkResult.IsSuccess,
			&checkResult.ErrorMessage,
			&checkResult.CreatedAt,
		); err != nil {
			return nil, errors.NewInternal(err)
		}
		checkResults = append(checkResults, checkResult)
	}

	return checkResults, nil
}
