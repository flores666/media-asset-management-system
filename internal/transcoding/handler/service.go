package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"media-asset-management-system/internal/transcoding/handler/contracts"
	"media-asset-management-system/internal/transcoding/handler/media"
	"media-asset-management-system/internal/transcoding/handler/storage"
	"time"

	"github.com/google/uuid"
)

type Service interface {
	StartTask(ctx context.Context, request *contracts.StartTaskRequest) (*contracts.StartTaskResponse, error)
	GetTask(ctx context.Context, taskID string) (*contracts.GetTaskResponse, error)
	ExecuteTask(ctx context.Context, externalJobID string, workerID string) (*contracts.CompleteTaskResponse, error)
}

type service struct {
	storage   storage.Storage
	processor media.FFmpegProcessor
}

func NewService(s storage.Storage, p media.FFmpegProcessor) Service {
	return &service{
		storage:   s,
		processor: p,
	}
}

func (s *service) StartTask(ctx context.Context, request *contracts.StartTaskRequest) (*contracts.StartTaskResponse, error) {
	if err := validateStartTaskRequest(request); err != nil {
		return nil, err
	}

	externalJobID, _ := uuid.Parse(request.ExternalJobID)
	assetID, _ := uuid.Parse(request.AssetID)

	payload := request.Payload
	if len(payload) == 0 {
		payload = []byte(`{}`)
	}

	task := &storage.ProcessingTask{
		ID:             uuid.New(),
		ExternalJobID:  externalJobID,
		AssetID:        assetID,
		TaskType:       storage.TaskType(request.TaskType),
		Status:         storage.TaskStatusAccepted,
		InputBucket:    request.InputBucket,
		InputObjectKey: request.InputObjectKey,
		Profile:        strPtrOrNil(request.Profile),
		Payload:        payload,
		AttemptCount:   0,
		CreatedAt:      time.Now().UTC(),
	}

	actualTask, created, err := s.storage.CreateTaskIfNotExists(ctx, task)
	if err != nil {
		return nil, err
	}

	if !created {
		return &contracts.StartTaskResponse{
			TaskID:        actualTask.ID.String(),
			ExternalJobID: actualTask.ExternalJobID.String(),
			AssetID:       actualTask.AssetID.String(),
			TaskType:      string(actualTask.TaskType),
			Status:        string(actualTask.Status),
		}, nil
	}

	return &contracts.StartTaskResponse{
		TaskID:        actualTask.ID.String(),
		ExternalJobID: actualTask.ExternalJobID.String(),
		AssetID:       actualTask.AssetID.String(),
		TaskType:      string(actualTask.TaskType),
		Status:        string(actualTask.Status),
	}, nil
}

func (s *service) GetTask(ctx context.Context, taskID string) (*contracts.GetTaskResponse, error) {
	id, err := uuid.Parse(taskID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid taskId", ErrInvalidRequest)
	}

	task, err := s.storage.GetTaskByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, ErrTaskNotFound
	}

	outputs, err := s.storage.GetOutputsByTaskID(ctx, task.ID)
	if err != nil {
		return nil, err
	}

	result := &contracts.GetTaskResponse{
		TaskID:         task.ID.String(),
		ExternalJobID:  task.ExternalJobID.String(),
		AssetID:        task.AssetID.String(),
		TaskType:       string(task.TaskType),
		Status:         string(task.Status),
		InputBucket:    task.InputBucket,
		InputObjectKey: task.InputObjectKey,
	}

	if task.Profile != nil {
		result.Profile = *task.Profile
	}
	if task.ErrorMessage != nil {
		result.ErrorMessage = *task.ErrorMessage
	}

	if len(outputs) > 0 {
		result.Outputs = make([]contracts.Output, 0, len(outputs))
		for _, out := range outputs {
			item := contracts.Output{
				ID:         out.ID.String(),
				OutputType: string(out.OutputType),
				Bucket:     out.Bucket,
				ObjectKey:  out.ObjectKey,
			}
			if out.MimeType != nil {
				item.MimeType = *out.MimeType
			}
			if out.SizeBytes != nil {
				item.SizeBytes = *out.SizeBytes
			}
			if out.Width != nil {
				item.Width = int(*out.Width)
			}
			if out.Height != nil {
				item.Height = int(*out.Height)
			}
			if out.Bitrate != nil {
				item.Bitrate = *out.Bitrate
			}
			if out.DurationMs != nil {
				item.DurationMs = *out.DurationMs
			}
			result.Outputs = append(result.Outputs, item)
		}
	}

	return result, nil
}

func (s *service) ExecuteTask(ctx context.Context, externalJobID string, workerID string) (*contracts.CompleteTaskResponse, error) {
	if workerID == "" {
		return nil, fmt.Errorf("%w: workerID is required", ErrInvalidRequest)
	}

	jobID, err := uuid.Parse(externalJobID)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid externalJobID", ErrInvalidRequest)
	}

	task, err := s.storage.GetTaskByExternalJobID(ctx, jobID)
	if err != nil {
		return nil, err
	}
	if task == nil {
		return nil, ErrTaskNotFound
	}

	switch task.Status {
	case storage.TaskStatusCompleted:
		return &contracts.CompleteTaskResponse{
			TaskID:  task.ID.String(),
			Status:  string(task.Status),
			AssetID: task.AssetID.String(),
		}, nil
	case storage.TaskStatusRunning:
		return nil, ErrInvalidState
	case storage.TaskStatusFailed:
		return nil, ErrInvalidState
	case storage.TaskStatusAccepted:
	default:
		return nil, ErrInvalidState
	}

	if err := s.storage.MarkTaskRunning(ctx, task.ID, workerID); err != nil {
		return nil, err
	}

	input := media.InputRef{
		Bucket:    task.InputBucket,
		ObjectKey: task.InputObjectKey,
	}

	switch task.TaskType {
	case storage.TaskTypeProbe:
		return s.executeProbe(ctx, task, input)

	case storage.TaskTypeProxy:
		return s.executeProducedFiles(ctx, task, input, func(ctx context.Context, input media.InputRef, profile string) ([]media.ProducedFile, error) {
			return s.processor.Proxy(ctx, input, profile)
		})

	case storage.TaskTypeHLS:
		return s.executeProducedFiles(ctx, task, input, func(ctx context.Context, input media.InputRef, profile string) ([]media.ProducedFile, error) {
			return s.processor.HLS(ctx, input, profile)
		})

	case storage.TaskTypeThumbnails:
		return s.executeProducedFiles(ctx, task, input, func(ctx context.Context, input media.InputRef, profile string) ([]media.ProducedFile, error) {
			return s.processor.Thumbnails(ctx, input, profile)
		})

	case storage.TaskTypeDASH:
		return s.executeProducedFiles(ctx, task, input, func(ctx context.Context, input media.InputRef, profile string) ([]media.ProducedFile, error) {
			return s.processor.DASH(ctx, input, profile)
		})

	default:
		_ = s.storage.MarkTaskFailed(ctx, task.ID, "unsupported task type")
		return nil, fmt.Errorf("%w: unsupported task type", ErrInvalidRequest)
	}
}

func (s *service) executeProbe(ctx context.Context, task *storage.ProcessingTask, input media.InputRef) (*contracts.CompleteTaskResponse, error) {
	res, err := s.processor.Probe(ctx, input)
	if err != nil {
		_ = s.storage.MarkTaskFailed(ctx, task.ID, err.Error())
		return nil, err
	}

	probeResult := &storage.ProbeResult{
		TaskID:        task.ID,
		AssetID:       task.AssetID,
		ContainerName: res.ContainerName,
		FormatName:    res.FormatName,
		DurationMs:    res.DurationMs,
		Bitrate:       res.Bitrate,
		SizeBytes:     res.SizeBytes,
		VideoStreams:  defaultJSONArr(res.VideoStreams),
		AudioStreams:  defaultJSONArr(res.AudioStreams),
		RawOutput:     defaultJSONObject(res.RawOutput),
		CreatedAt:     time.Now().UTC(),
	}

	payload, _ := json.Marshal(map[string]any{
		"taskId":   task.ID.String(),
		"assetId":  task.AssetID.String(),
		"jobId":    task.ExternalJobID.String(),
		"type":     task.TaskType,
		"status":   storage.TaskStatusCompleted,
		"duration": res.DurationMs,
	})

	outbox := &storage.OutboxEvent{
		AggregateType: "task",
		AggregateID:   task.ID,
		EventType:     "probe.completed",
		Payload:       payload,
		CreatedAt:     time.Now().UTC(),
	}

	if err := s.storage.SaveProbeResultAndComplete(ctx, task.ID, probeResult, outbox); err != nil {
		return nil, err
	}

	return &contracts.CompleteTaskResponse{
		TaskID:  task.ID.String(),
		Status:  string(storage.TaskStatusCompleted),
		AssetID: task.AssetID.String(),
	}, nil
}

func (s *service) executeProducedFiles(
	ctx context.Context,
	task *storage.ProcessingTask,
	input media.InputRef,
	fn func(context.Context, media.InputRef, string) ([]media.ProducedFile, error),
) (*contracts.CompleteTaskResponse, error) {
	profile := ""
	if task.Profile != nil {
		profile = *task.Profile
	}

	files, err := fn(ctx, input, profile)
	if err != nil {
		_ = s.storage.MarkTaskFailed(ctx, task.ID, err.Error())
		return nil, err
	}

	outputs := make([]storage.TranscodeOutput, 0, len(files))
	for _, f := range files {
		outputs = append(outputs, storage.TranscodeOutput{
			ID:         uuid.New(),
			TaskID:     task.ID,
			AssetID:    task.AssetID,
			OutputType: storage.OutputType(f.OutputType),
			Profile:    task.Profile,
			Bucket:     f.Bucket,
			ObjectKey:  f.ObjectKey,
			MimeType:   f.MimeType,
			SizeBytes:  f.SizeBytes,
			Width:      f.Width,
			Height:     f.Height,
			Bitrate:    f.Bitrate,
			DurationMs: f.DurationMs,
			Checksum:   f.Checksum,
			Metadata:   defaultJSONObject(f.Metadata),
			CreatedAt:  time.Now().UTC(),
		})
	}

	eventType := mapTaskTypeToCompletedEvent(task.TaskType)

	payload, _ := json.Marshal(map[string]any{
		"taskId":  task.ID.String(),
		"assetId": task.AssetID.String(),
		"jobId":   task.ExternalJobID.String(),
		"type":    task.TaskType,
		"status":  storage.TaskStatusCompleted,
		"outputs": len(outputs),
	})

	outbox := &storage.OutboxEvent{
		AggregateType: "task",
		AggregateID:   task.ID,
		EventType:     eventType,
		Payload:       payload,
		CreatedAt:     time.Now().UTC(),
	}

	if err := s.storage.SaveOutputsAndComplete(ctx, task.ID, outputs, outbox); err != nil {
		return nil, err
	}

	return &contracts.CompleteTaskResponse{
		TaskID:  task.ID.String(),
		Status:  string(storage.TaskStatusCompleted),
		AssetID: task.AssetID.String(),
	}, nil
}

func mapTaskTypeToCompletedEvent(taskType storage.TaskType) string {
	switch taskType {
	case storage.TaskTypeProxy:
		return "transcode.proxy.completed"
	case storage.TaskTypeHLS:
		return "transcode.hls.completed"
	case storage.TaskTypeThumbnails:
		return "transcode.thumbnails.completed"
	default:
		return "transcode.completed"
	}
}

func strPtrOrNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func defaultJSONObject(v []byte) []byte {
	if len(v) == 0 {
		return []byte(`{}`)
	}
	return v
}

func defaultJSONArr(v []byte) []byte {
	if len(v) == 0 {
		return []byte(`[]`)
	}
	return v
}
