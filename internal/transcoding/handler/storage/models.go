package storage

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type TaskType string

const (
	TaskTypeProbe      TaskType = "probe"
	TaskTypeProxy      TaskType = "proxy"
	TaskTypeHLS        TaskType = "hls"
	TaskTypeDASH       TaskType = "dash"
	TaskTypeThumbnails TaskType = "thumbnails"
)

type TaskStatus string

const (
	TaskStatusAccepted  TaskStatus = "accepted"
	TaskStatusRunning   TaskStatus = "running"
	TaskStatusCompleted TaskStatus = "completed"
	TaskStatusFailed    TaskStatus = "failed"
)

type OutputType string

const (
	OutputTypeProxyMP4      OutputType = "proxy_mp4"
	OutputTypeHLSManifest   OutputType = "hls_manifest"
	OutputTypeDASHManifest  OutputType = "dash_manifest"
	OutputTypeStreamSegment OutputType = "stream_segment"
	OutputTypeThumbnail     OutputType = "thumbnail"
	OutputTypePoster        OutputType = "poster"
)

type ProcessingTask struct {
	ID             uuid.UUID       `db:"id" json:"id"`
	ExternalJobID  uuid.UUID       `db:"external_job_id" json:"external_job_id"`
	AssetID        uuid.UUID       `db:"asset_id" json:"asset_id"`
	TaskType       TaskType        `db:"task_type" json:"task_type"`
	Status         TaskStatus      `db:"status" json:"status"`
	InputBucket    string          `db:"input_bucket" json:"input_bucket"`
	InputObjectKey string          `db:"input_object_key" json:"input_object_key"`
	Profile        *string         `db:"profile" json:"profile,omitempty"`
	Payload        json.RawMessage `db:"payload" json:"payload"`
	AttemptCount   int             `db:"attempt_count" json:"attempt_count"`
	WorkerID       *string         `db:"worker_id" json:"worker_id,omitempty"`
	StartedAt      *time.Time      `db:"started_at" json:"started_at,omitempty"`
	FinishedAt     *time.Time      `db:"finished_at" json:"finished_at,omitempty"`
	ErrorMessage   *string         `db:"error_message" json:"error_message,omitempty"`
	CreatedAt      time.Time       `db:"created_at" json:"created_at"`
}

type ProbeResult struct {
	ID            int64           `db:"id" json:"id"`
	TaskID        uuid.UUID       `db:"task_id" json:"task_id"`
	AssetID       uuid.UUID       `db:"asset_id" json:"asset_id"`
	ContainerName *string         `db:"container_name" json:"container_name,omitempty"`
	FormatName    *string         `db:"format_name" json:"format_name,omitempty"`
	DurationMs    *int64          `db:"duration_ms" json:"duration_ms,omitempty"`
	Bitrate       *int64          `db:"bitrate" json:"bitrate,omitempty"`
	SizeBytes     *int64          `db:"size_bytes" json:"size_bytes,omitempty"`
	VideoStreams  json.RawMessage `db:"video_streams" json:"video_streams"`
	AudioStreams  json.RawMessage `db:"audio_streams" json:"audio_streams"`
	RawOutput     json.RawMessage `db:"raw_output" json:"raw_output"`
	CreatedAt     time.Time       `db:"created_at" json:"created_at"`
}

type TranscodeOutput struct {
	ID         uuid.UUID       `db:"id" json:"id"`
	TaskID     uuid.UUID       `db:"task_id" json:"task_id"`
	AssetID    uuid.UUID       `db:"asset_id" json:"asset_id"`
	OutputType OutputType      `db:"output_type" json:"output_type"`
	Profile    *string         `db:"profile" json:"profile,omitempty"`
	Bucket     string          `db:"bucket" json:"bucket"`
	ObjectKey  string          `db:"object_key" json:"object_key"`
	MimeType   *string         `db:"mime_type" json:"mime_type,omitempty"`
	SizeBytes  *int64          `db:"size_bytes" json:"size_bytes,omitempty"`
	Width      *int32          `db:"width" json:"width,omitempty"`
	Height     *int32          `db:"height" json:"height,omitempty"`
	Bitrate    *int64          `db:"bitrate" json:"bitrate,omitempty"`
	DurationMs *int64          `db:"duration_ms" json:"duration_ms,omitempty"`
	Checksum   *string         `db:"checksum" json:"checksum,omitempty"`
	Metadata   json.RawMessage `db:"metadata" json:"metadata"`
	CreatedAt  time.Time       `db:"created_at" json:"created_at"`
}

type OutboxEvent struct {
	ID            int64           `db:"id" json:"id"`
	AggregateType string          `db:"aggregate_type" json:"aggregate_type"`
	AggregateID   uuid.UUID       `db:"aggregate_id" json:"aggregate_id"`
	EventType     string          `db:"event_type" json:"event_type"`
	Payload       json.RawMessage `db:"payload" json:"payload"`
	CreatedAt     time.Time       `db:"created_at" json:"created_at"`
	PublishedAt   *time.Time      `db:"published_at" json:"published_at,omitempty"`
}
