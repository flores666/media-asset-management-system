package upload

import (
	"fmt"
	"media-asset-management-system/internal/uploads/handler/contracts"
	"strings"
)

const (
	DefaultChunkSize = 8 * 1024 * 1024   // 8 MB
	MinChunkSize     = 1 * 1024 * 1024   // 1 MB
	MaxChunkSize     = 100 * 1024 * 1024 // 100 MB
)

func ValidateInitUploadRequest(request *contracts.InitUploadRequest) error {
	if request == nil {
		return fmt.Errorf("%w: request is nil", ErrInvalidRequest)
	}

	if strings.TrimSpace(request.FileName) == "" {
		return fmt.Errorf("%w: fileName is required", ErrInvalidRequest)
	}

	if request.FileSize <= 0 {
		return fmt.Errorf("%w: fileSize must be > 0", ErrInvalidRequest)
	}

	if request.ChunkSize == 0 {
		request.ChunkSize = DefaultChunkSize
	}

	if request.ChunkSize < MinChunkSize || request.ChunkSize > MaxChunkSize {
		return fmt.Errorf("%w: chunkSize must be between %d and %d", ErrInvalidRequest, MinChunkSize, MaxChunkSize)
	}

	return nil
}

func ValidateCompleteUploadRequest(request *contracts.CompleteUploadRequest) error {
	if request == nil {
		return fmt.Errorf("%w: request is nil", ErrInvalidRequest)
	}

	if len(request.Parts) == 0 {
		return fmt.Errorf("%w: parts are required", ErrInvalidRequest)
	}

	seen := make(map[int]struct{}, len(request.Parts))
	for _, p := range request.Parts {
		if p.PartNumber <= 0 {
			return fmt.Errorf("%w: invalid partNumber", ErrInvalidRequest)
		}
		if strings.TrimSpace(p.Etag) == "" {
			return fmt.Errorf("%w: etag is required", ErrInvalidRequest)
		}
		if _, ok := seen[p.PartNumber]; ok {
			return fmt.Errorf("%w: duplicate partNumber %d", ErrInvalidRequest, p.PartNumber)
		}
		seen[p.PartNumber] = struct{}{}
	}

	return nil
}
