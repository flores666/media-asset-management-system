package storage

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type UploadType string

const (
	UploadTypeMultipart UploadType = "multipart"
	UploadTypeDirect    UploadType = "direct"
	UploadTypeSingle    UploadType = "single"
)

type UploadSessionStatus string

const (
	UploadSessionStatusCreated   UploadSessionStatus = "created"
	UploadSessionStatusUploading UploadSessionStatus = "uploading"
	UploadSessionStatusCompleted UploadSessionStatus = "completed"
	UploadSessionStatusFailed    UploadSessionStatus = "failed"
	UploadSessionStatusAborted   UploadSessionStatus = "aborted"
)

type UploadPartStatus string

const (
	UploadPartStatusUploaded  UploadPartStatus = "uploaded"
	UploadPartStatusConfirmed UploadPartStatus = "confirmed"
	UploadPartStatusFailed    UploadPartStatus = "failed"
)

type UploadSession struct {
	ID                uuid.UUID           `db:"id" json:"id"`
	AssetID           uuid.UUID           `db:"asset_id" json:"asset_id"`
	UploadType        UploadType          `db:"upload_type" json:"upload_type"`
	Status            UploadSessionStatus `db:"status" json:"status"`
	Bucket            string              `db:"bucket" json:"bucket"`
	ObjectKey         string              `db:"object_key" json:"object_key"`
	OriginalFilename  string              `db:"original_filename" json:"original_filename"`
	ContentType       *string             `db:"content_type" json:"content_type,omitempty"`
	ExpectedSizeBytes *int64              `db:"expected_size_bytes" json:"expected_size_bytes,omitempty"`
	UploadedSizeBytes int64               `db:"uploaded_size_bytes" json:"uploaded_size_bytes"`
	Checksum          *string             `db:"checksum" json:"checksum,omitempty"`
	StorageUploadID   *string             `db:"storage_upload_id" json:"storage_upload_id,omitempty"`
	InitiatedBy       *uuid.UUID          `db:"initiated_by" json:"initiated_by,omitempty"`
	StartedAt         time.Time           `db:"started_at" json:"started_at"`
	CompletedAt       *time.Time          `db:"completed_at" json:"completed_at,omitempty"`
	FailedAt          *time.Time          `db:"failed_at" json:"failed_at,omitempty"`
	ErrorMessage      *string             `db:"error_message" json:"error_message,omitempty"`
}

type UploadPart struct {
	ID              int64            `db:"id" json:"id"`
	UploadSessionID uuid.UUID        `db:"upload_session_id" json:"upload_session_id"`
	PartNumber      int32            `db:"part_number" json:"part_number"`
	ETag            *string          `db:"etag" json:"etag,omitempty"`
	Checksum        *string          `db:"checksum" json:"checksum,omitempty"`
	SizeBytes       int64            `db:"size_bytes" json:"size_bytes"`
	Status          UploadPartStatus `db:"status" json:"status"`
	UploadedAt      time.Time        `db:"uploaded_at" json:"uploaded_at"`
}

type UploadEvent struct {
	ID              int64           `db:"id" json:"id"`
	UploadSessionID uuid.UUID       `db:"upload_session_id" json:"upload_session_id"`
	EventType       string          `db:"event_type" json:"event_type"`
	Payload         json.RawMessage `db:"payload" json:"payload"`
	CreatedAt       time.Time       `db:"created_at" json:"created_at"`
}

type UploadOutbox struct {
	ID            int64           `db:"id" json:"id"`
	AggregateType string          `db:"aggregate_type" json:"aggregate_type"`
	AggregateID   uuid.UUID       `db:"aggregate_id" json:"aggregate_id"`
	EventType     string          `db:"event_type" json:"event_type"`
	Payload       json.RawMessage `db:"payload" json:"payload"`
	CreatedAt     time.Time       `db:"created_at" json:"created_at"`
	PublishedAt   *time.Time      `db:"published_at" json:"published_at,omitempty"`
}
