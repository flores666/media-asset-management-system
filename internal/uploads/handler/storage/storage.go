package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jmoiron/sqlx"
)

type Storage interface {
	CreateUpload(session *UploadSession) error
	GetUploadByID(uploadID uuid.UUID) (*UploadSession, error)
	GetUploadByAssetID(assetID uuid.UUID) (*UploadSession, error)

	UpsertUploadPart(part *UploadPart) error
	GetUploadParts(uploadID uuid.UUID) ([]UploadPart, error)

	MarkUploadCompleted(uploadID uuid.UUID) error
	CreateUploadOutbox(event *UploadOutbox) error
}

type PostgresStorage struct {
	db      *sqlx.DB
	timeout time.Duration
}

func NewPostgresStorage(db *sqlx.DB) *PostgresStorage {
	return &PostgresStorage{
		db:      db,
		timeout: 5 * time.Second,
	}
}

func (s *PostgresStorage) CreateUpload(session *UploadSession) error {
	if session == nil {
		return errors.New("session is nil")
	}

	const query = `
		insert into ingest.upload_sessions (
			id,
			asset_id,
			upload_type,
			status,
			bucket,
			object_key,
			original_filename,
			content_type,
			expected_size_bytes,
			uploaded_size_bytes,
			checksum,
			storage_upload_id,
			initiated_by,
			started_at,
			completed_at,
			failed_at,
			error_message
		) values (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17
		)
	`

	_, err := s.db.Exec(query,
		session.ID,
		session.AssetID,
		string(session.UploadType),
		string(session.Status),
		session.Bucket,
		session.ObjectKey,
		session.OriginalFilename,
		session.ContentType,
		session.ExpectedSizeBytes,
		session.UploadedSizeBytes,
		session.Checksum,
		session.StorageUploadID,
		session.InitiatedBy,
		session.StartedAt,
		session.CompletedAt,
		session.FailedAt,
		session.ErrorMessage,
	)
	if err != nil {
		return fmt.Errorf("create upload session: %w", err)
	}

	return nil
}

func (s *PostgresStorage) GetUploadByID(uploadID uuid.UUID) (*UploadSession, error) {
	const query = `
		select
			id,
			asset_id,
			upload_type,
			status,
			bucket,
			object_key,
			original_filename,
			content_type,
			expected_size_bytes,
			uploaded_size_bytes,
			checksum,
			storage_upload_id,
			initiated_by,
			started_at,
			completed_at,
			failed_at,
			error_message
		from ingest.upload_sessions
		where id = $1
	`

	session, err := scanUploadSessionRow(s.db.QueryRow(query, uploadID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("get upload by id: %w", err)
	}

	return session, nil
}

func (s *PostgresStorage) GetUploadByAssetID(assetID uuid.UUID) (*UploadSession, error) {
	const query = `
		select
			id,
			asset_id,
			upload_type,
			status,
			bucket,
			object_key,
			original_filename,
			content_type,
			expected_size_bytes,
			uploaded_size_bytes,
			checksum,
			storage_upload_id,
			initiated_by,
			started_at,
			completed_at,
			failed_at,
			error_message
		from ingest.upload_sessions
		where asset_id = $1
		order by started_at desc
		limit 1
	`

	session, err := scanUploadSessionRow(s.db.QueryRow(query, assetID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("get upload by asset id: %w", err)
	}

	return session, nil
}

func (s *PostgresStorage) UpsertUploadPart(part *UploadPart) error {
	if part == nil {
		return errors.New("part is nil")
	}

	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()

	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin tx for upsert upload part: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	const upsertPartQuery = `
		insert into ingest.upload_parts (
			upload_session_id,
			part_number,
			etag,
			checksum,
			size_bytes,
			status,
			uploaded_at
		) values (
			$1, $2, $3, $4, $5, $6, $7
		)
		on conflict (upload_session_id, part_number)
		do update set
			etag = excluded.etag,
			checksum = excluded.checksum,
			size_bytes = excluded.size_bytes,
			status = excluded.status,
			uploaded_at = excluded.uploaded_at
	`

	_, err = tx.Exec(upsertPartQuery,
		part.UploadSessionID,
		part.PartNumber,
		part.ETag,
		part.Checksum,
		part.SizeBytes,
		string(part.Status),
		part.UploadedAt,
	)
	if err != nil {
		return fmt.Errorf("upsert upload part: %w", err)
	}

	const updateSessionQuery = `
		update ingest.upload_sessions s
		set
			status = case
				when s.status = 'created' then 'uploading'
				else s.status
			end,
			uploaded_size_bytes = coalesce((
				select sum(p.size_bytes)
				from ingest.upload_parts p
				where p.upload_session_id = s.id
				  and p.status in ('uploaded', 'confirmed')
			), 0)
		where s.id = $1
	`

	_, err = tx.Exec(updateSessionQuery, part.UploadSessionID)
	if err != nil {
		return fmt.Errorf("update upload session after part upsert: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit upsert upload part: %w", err)
	}

	return nil
}

func (s *PostgresStorage) GetUploadParts(uploadID uuid.UUID) ([]UploadPart, error) {
	const query = `
		select
			id,
			upload_session_id,
			part_number,
			etag,
			checksum,
			size_bytes,
			status,
			uploaded_at
		from ingest.upload_parts
		where upload_session_id = $1
		order by part_number asc
	`

	rows, err := s.db.Query(query, uploadID)
	if err != nil {
		return nil, fmt.Errorf("get upload parts: %w", err)
	}
	defer rows.Close()

	parts := make([]UploadPart, 0)
	for rows.Next() {
		part, err := scanUploadPart(rows)
		if err != nil {
			return nil, fmt.Errorf("scan upload part: %w", err)
		}
		parts = append(parts, *part)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate upload parts: %w", err)
	}

	return parts, nil
}

func (s *PostgresStorage) MarkUploadCompleted(uploadID uuid.UUID) error {
	ctx, cancel := context.WithTimeout(context.Background(), s.timeout)
	defer cancel()

	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin tx for mark upload completed: %w", err)
	}
	defer func() {
		_ = tx.Rollback()
	}()

	now := time.Now().UTC()

	const confirmPartsQuery = `
		update ingest.upload_parts
		set status = 'confirmed'
		where upload_session_id = $1
		  and status in ('uploaded', 'confirmed')
	`

	_, err = tx.Exec(confirmPartsQuery, uploadID)
	if err != nil {
		return fmt.Errorf("confirm upload parts: %w", err)
	}

	const completeSessionQuery = `
		update ingest.upload_sessions s
		set
			status = 'completed',
			completed_at = $2,
			uploaded_size_bytes = coalesce((
				select sum(p.size_bytes)
				from ingest.upload_parts p
				where p.upload_session_id = s.id
				  and p.status in ('uploaded', 'confirmed')
			), 0)
		where s.id = $1
	`

	tag, err := tx.Exec(completeSessionQuery, uploadID, now)
	if err != nil {
		return fmt.Errorf("mark upload session completed: %w", err)
	}

	rowsAffected, err := tag.RowsAffected()

	if err != nil || rowsAffected == 0 {
		return fmt.Errorf(err.Error())
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit mark upload completed: %w", err)
	}

	return nil
}

func (s *PostgresStorage) CreateUploadOutbox(event *UploadOutbox) error {
	if event == nil {
		return errors.New("outbox event is nil")
	}

	const query = `
		insert into ingest.upload_outbox (
			aggregate_type,
			aggregate_id,
			event_type,
			payload,
			created_at,
			published_at
		) values (
			$1, $2, $3, $4, $5, $6
		)
	`

	_, err := s.db.Exec(query,
		event.AggregateType,
		event.AggregateID,
		event.EventType,
		event.Payload,
		event.CreatedAt,
		event.PublishedAt,
	)
	if err != nil {
		return fmt.Errorf("create upload outbox event: %w", err)
	}

	return nil
}

func scanUploadSessionRow(row pgx.Row) (*UploadSession, error) {
	var session UploadSession
	var uploadType string
	var status string

	err := row.Scan(
		&session.ID,
		&session.AssetID,
		&uploadType,
		&status,
		&session.Bucket,
		&session.ObjectKey,
		&session.OriginalFilename,
		&session.ContentType,
		&session.ExpectedSizeBytes,
		&session.UploadedSizeBytes,
		&session.Checksum,
		&session.StorageUploadID,
		&session.InitiatedBy,
		&session.StartedAt,
		&session.CompletedAt,
		&session.FailedAt,
		&session.ErrorMessage,
	)
	if err != nil {
		return nil, err
	}

	session.UploadType = UploadType(uploadType)
	session.Status = UploadSessionStatus(status)

	return &session, nil
}

func scanUploadPart(row pgx.Row) (*UploadPart, error) {
	var part UploadPart
	var status string

	err := row.Scan(
		&part.ID,
		&part.UploadSessionID,
		&part.PartNumber,
		&part.ETag,
		&part.Checksum,
		&part.SizeBytes,
		&status,
		&part.UploadedAt,
	)
	if err != nil {
		return nil, err
	}

	part.Status = UploadPartStatus(status)

	return &part, nil
}
