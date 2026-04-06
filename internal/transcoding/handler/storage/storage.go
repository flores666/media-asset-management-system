package storage

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Storage interface {
	CreateTaskIfNotExists(ctx context.Context, task *ProcessingTask) (*ProcessingTask, bool, error)
	GetTaskByID(ctx context.Context, taskID uuid.UUID) (*ProcessingTask, error)
	GetTaskByExternalJobID(ctx context.Context, externalJobID uuid.UUID) (*ProcessingTask, error)
	GetOutputsByTaskID(ctx context.Context, taskID uuid.UUID) ([]TranscodeOutput, error)

	MarkTaskRunning(ctx context.Context, taskID uuid.UUID, workerID string) error
	MarkTaskFailed(ctx context.Context, taskID uuid.UUID, errMsg string) error

	SaveProbeResultAndComplete(ctx context.Context, taskID uuid.UUID, result *ProbeResult, outbox *OutboxEvent) error
	SaveOutputsAndComplete(ctx context.Context, taskID uuid.UUID, outputs []TranscodeOutput, outbox *OutboxEvent) error
}

var _ Storage = (*PostgresStorage)(nil)

type PostgresStorage struct {
	pool    *pgxpool.Pool
	timeout time.Duration
}

func NewPostgresStorage(pool *pgxpool.Pool) *PostgresStorage {
	return &PostgresStorage{
		pool:    pool,
		timeout: 5 * time.Second,
	}
}

func (s *PostgresStorage) CreateTaskIfNotExists(ctx context.Context, task *ProcessingTask) (*ProcessingTask, bool, error) {
	if task == nil {
		return nil, false, errors.New("task is nil")
	}

	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil, false, fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	const insertQuery = `
		insert into transcoding.processing_tasks (
			id,
			external_job_id,
			asset_id,
			task_type,
			status,
			input_bucket,
			input_object_key,
			profile,
			payload,
			attempt_count,
			worker_id,
			started_at,
			finished_at,
			error_message,
			created_at
		) values (
			$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15
		)
		on conflict (external_job_id) do nothing
	`

	tag, err := tx.Exec(ctx, insertQuery,
		task.ID,
		task.ExternalJobID,
		task.AssetID,
		string(task.TaskType),
		string(task.Status),
		task.InputBucket,
		task.InputObjectKey,
		task.Profile,
		task.Payload,
		task.AttemptCount,
		task.WorkerID,
		task.StartedAt,
		task.FinishedAt,
		task.ErrorMessage,
		task.CreatedAt,
	)
	if err != nil {
		return nil, false, fmt.Errorf("insert task: %w", err)
	}

	var created bool
	if tag.RowsAffected() > 0 {
		created = true
	}

	actual, err := s.getTaskByExternalJobIDTx(ctx, tx, task.ExternalJobID)
	if err != nil {
		return nil, false, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, false, fmt.Errorf("commit create task: %w", err)
	}

	return actual, created, nil
}

func (s *PostgresStorage) GetTaskByID(ctx context.Context, taskID uuid.UUID) (*ProcessingTask, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	const query = `
		select
			id,
			external_job_id,
			asset_id,
			task_type,
			status,
			input_bucket,
			input_object_key,
			profile,
			payload,
			attempt_count,
			worker_id,
			started_at,
			finished_at,
			error_message,
			created_at
		from transcoding.processing_tasks
		where id = $1
	`

	task, err := scanTaskRow(s.pool.QueryRow(ctx, query, taskID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("get task by id: %w", err)
	}

	return task, nil
}

func (s *PostgresStorage) GetTaskByExternalJobID(ctx context.Context, externalJobID uuid.UUID) (*ProcessingTask, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	return s.getTaskByExternalJobIDQuery(ctx, s.pool, externalJobID)
}

func (s *PostgresStorage) GetOutputsByTaskID(ctx context.Context, taskID uuid.UUID) ([]TranscodeOutput, error) {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	const query = `
		select
			id,
			task_id,
			asset_id,
			output_type,
			profile,
			bucket,
			object_key,
			mime_type,
			size_bytes,
			width,
			height,
			bitrate,
			duration_ms,
			checksum,
			metadata,
			created_at
		from transcoding.transcode_outputs
		where task_id = $1
		order by created_at asc
	`

	rows, err := s.pool.Query(ctx, query, taskID)
	if err != nil {
		return nil, fmt.Errorf("get outputs by task id: %w", err)
	}
	defer rows.Close()

	var outputs []TranscodeOutput
	for rows.Next() {
		out, err := scanOutputRow(rows)
		if err != nil {
			return nil, err
		}
		outputs = append(outputs, *out)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate outputs: %w", err)
	}

	return outputs, nil
}

func (s *PostgresStorage) MarkTaskRunning(ctx context.Context, taskID uuid.UUID, workerID string) error {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	now := time.Now().UTC()

	const query = `
		update transcoding.processing_tasks
		set
			status = 'running',
			worker_id = $2,
			started_at = coalesce(started_at, $3),
			attempt_count = attempt_count + 1,
			error_message = null
		where id = $1
		  and status = 'accepted'
	`

	tag, err := s.pool.Exec(ctx, query, taskID, workerID, now)
	if err != nil {
		return fmt.Errorf("mark task running: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return errors.New("task is not in accepted state")
	}

	return nil
}

func (s *PostgresStorage) MarkTaskFailed(ctx context.Context, taskID uuid.UUID, errMsg string) error {
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	now := time.Now().UTC()

	const query = `
		update transcoding.processing_tasks
		set
			status = 'failed',
			finished_at = $2,
			error_message = $3
		where id = $1
	`

	_, err := s.pool.Exec(ctx, query, taskID, now, errMsg)
	if err != nil {
		return fmt.Errorf("mark task failed: %w", err)
	}

	return nil
}

func (s *PostgresStorage) SaveProbeResultAndComplete(ctx context.Context, taskID uuid.UUID, result *ProbeResult, outbox *OutboxEvent) error {
	if result == nil || outbox == nil {
		return errors.New("result or outbox is nil")
	}

	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	const insertProbe = `
		insert into transcoding.probe_results (
			task_id,
			asset_id,
			container_name,
			format_name,
			duration_ms,
			bitrate,
			size_bytes,
			video_streams,
			audio_streams,
			raw_output,
			created_at
		) values (
			$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11
		)
		on conflict (task_id) do update set
			container_name = excluded.container_name,
			format_name = excluded.format_name,
			duration_ms = excluded.duration_ms,
			bitrate = excluded.bitrate,
			size_bytes = excluded.size_bytes,
			video_streams = excluded.video_streams,
			audio_streams = excluded.audio_streams,
			raw_output = excluded.raw_output
	`

	_, err = tx.Exec(ctx, insertProbe,
		result.TaskID,
		result.AssetID,
		result.ContainerName,
		result.FormatName,
		result.DurationMs,
		result.Bitrate,
		result.SizeBytes,
		result.VideoStreams,
		result.AudioStreams,
		result.RawOutput,
		result.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("insert probe result: %w", err)
	}

	if err := s.completeTaskTx(ctx, tx, taskID); err != nil {
		return err
	}

	if err := s.insertOutboxTx(ctx, tx, outbox); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit save probe result: %w", err)
	}

	return nil
}

func (s *PostgresStorage) SaveOutputsAndComplete(ctx context.Context, taskID uuid.UUID, outputs []TranscodeOutput, outbox *OutboxEvent) error {
	if outbox == nil {
		return errors.New("outbox is nil")
	}

	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	const insertOutput = `
		insert into transcoding.transcode_outputs (
			id,
			task_id,
			asset_id,
			output_type,
			profile,
			bucket,
			object_key,
			mime_type,
			size_bytes,
			width,
			height,
			bitrate,
			duration_ms,
			checksum,
			metadata,
			created_at
		) values (
			$1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16
		)
	`

	for _, out := range outputs {
		_, err = tx.Exec(ctx, insertOutput,
			out.ID,
			out.TaskID,
			out.AssetID,
			string(out.OutputType),
			out.Profile,
			out.Bucket,
			out.ObjectKey,
			out.MimeType,
			out.SizeBytes,
			out.Width,
			out.Height,
			out.Bitrate,
			out.DurationMs,
			out.Checksum,
			out.Metadata,
			out.CreatedAt,
		)
		if err != nil {
			return fmt.Errorf("insert transcode output: %w", err)
		}
	}

	if err := s.completeTaskTx(ctx, tx, taskID); err != nil {
		return err
	}

	if err := s.insertOutboxTx(ctx, tx, outbox); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit save outputs: %w", err)
	}

	return nil
}

func (s *PostgresStorage) completeTaskTx(ctx context.Context, tx pgx.Tx, taskID uuid.UUID) error {
	now := time.Now().UTC()

	const query = `
		update transcoding.processing_tasks
		set
			status = 'completed',
			finished_at = $2,
			error_message = null
		where id = $1
	`

	_, err := tx.Exec(ctx, query, taskID, now)
	if err != nil {
		return fmt.Errorf("complete task: %w", err)
	}

	return nil
}

func (s *PostgresStorage) insertOutboxTx(ctx context.Context, tx pgx.Tx, event *OutboxEvent) error {
	const query = `
		insert into transcoding.transcoding_outbox (
			aggregate_type,
			aggregate_id,
			event_type,
			payload,
			created_at,
			published_at
		) values ($1,$2,$3,$4,$5,$6)
	`

	_, err := tx.Exec(ctx, query,
		event.AggregateType,
		event.AggregateID,
		event.EventType,
		event.Payload,
		event.CreatedAt,
		event.PublishedAt,
	)
	if err != nil {
		return fmt.Errorf("insert outbox: %w", err)
	}

	return nil
}

func (s *PostgresStorage) getTaskByExternalJobIDTx(ctx context.Context, tx pgx.Tx, externalJobID uuid.UUID) (*ProcessingTask, error) {
	const query = `
		select
			id,
			external_job_id,
			asset_id,
			task_type,
			status,
			input_bucket,
			input_object_key,
			profile,
			payload,
			attempt_count,
			worker_id,
			started_at,
			finished_at,
			error_message,
			created_at
		from transcoding.processing_tasks
		where external_job_id = $1
	`

	task, err := scanTaskRow(tx.QueryRow(ctx, query, externalJobID))
	if err != nil {
		return nil, fmt.Errorf("get task by external job id tx: %w", err)
	}

	return task, nil
}

func (s *PostgresStorage) getTaskByExternalJobIDQuery(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, externalJobID uuid.UUID) (*ProcessingTask, error) {
	const query = `
		select
			id,
			external_job_id,
			asset_id,
			task_type,
			status,
			input_bucket,
			input_object_key,
			profile,
			payload,
			attempt_count,
			worker_id,
			started_at,
			finished_at,
			error_message,
			created_at
		from transcoding.processing_tasks
		where external_job_id = $1
	`

	task, err := scanTaskRow(q.QueryRow(ctx, query, externalJobID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("get task by external job id: %w", err)
	}

	return task, nil
}

func scanTaskRow(row pgx.Row) (*ProcessingTask, error) {
	var t ProcessingTask
	var taskType string
	var status string

	err := row.Scan(
		&t.ID,
		&t.ExternalJobID,
		&t.AssetID,
		&taskType,
		&status,
		&t.InputBucket,
		&t.InputObjectKey,
		&t.Profile,
		&t.Payload,
		&t.AttemptCount,
		&t.WorkerID,
		&t.StartedAt,
		&t.FinishedAt,
		&t.ErrorMessage,
		&t.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	t.TaskType = TaskType(taskType)
	t.Status = TaskStatus(status)

	return &t, nil
}

func scanOutputRow(row pgx.Row) (*TranscodeOutput, error) {
	var out TranscodeOutput
	var outputType string

	err := row.Scan(
		&out.ID,
		&out.TaskID,
		&out.AssetID,
		&outputType,
		&out.Profile,
		&out.Bucket,
		&out.ObjectKey,
		&out.MimeType,
		&out.SizeBytes,
		&out.Width,
		&out.Height,
		&out.Bitrate,
		&out.DurationMs,
		&out.Checksum,
		&out.Metadata,
		&out.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	out.OutputType = OutputType(outputType)

	return &out, nil
}
