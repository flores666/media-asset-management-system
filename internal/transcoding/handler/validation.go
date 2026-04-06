package handler

import (
	"encoding/json"
	"fmt"
	"media-asset-management-system/internal/transcoding/handler/contracts"
	"media-asset-management-system/internal/transcoding/handler/storage"
	"strings"

	"github.com/google/uuid"
)

func validateStartTaskRequest(req *contracts.StartTaskRequest) error {
	if req == nil {
		return fmt.Errorf("%w: request is nil", ErrInvalidRequest)
	}

	if _, err := uuid.Parse(strings.TrimSpace(req.ExternalJobID)); err != nil {
		return fmt.Errorf("%w: invalid externalJobId", ErrInvalidRequest)
	}

	if _, err := uuid.Parse(strings.TrimSpace(req.AssetID)); err != nil {
		return fmt.Errorf("%w: invalid assetId", ErrInvalidRequest)
	}

	switch storage.TaskType(strings.TrimSpace(req.TaskType)) {
	case storage.TaskTypeProbe, storage.TaskTypeProxy, storage.TaskTypeHLS, storage.TaskTypeThumbnails:
	default:
		return fmt.Errorf("%w: unsupported taskType", ErrInvalidRequest)
	}

	if strings.TrimSpace(req.InputBucket) == "" {
		return fmt.Errorf("%w: inputBucket is required", ErrInvalidRequest)
	}

	if strings.TrimSpace(req.InputObjectKey) == "" {
		return fmt.Errorf("%w: inputObjectKey is required", ErrInvalidRequest)
	}

	if len(req.Payload) > 0 && !json.Valid(req.Payload) {
		return fmt.Errorf("%w: payload must be valid json", ErrInvalidRequest)
	}

	return nil
}
