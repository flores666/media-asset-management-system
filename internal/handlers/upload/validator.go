package upload

import (
	"errors"
	"media-asset-management-system/internal/handlers/upload/contracts"
)

func ValidateInitUploadRequest(r *contracts.InitUploadRequest) error {
	if r.ChunkSize <= 0 {
		return errors.New("Chunk size should be not empty")
	}

	if r.ContentType == "" {
		return errors.New("Content should be not empty")
	}

	if r.FileName == "" {
		return errors.New("FileName should be not empty")
	}

	if r.FileSize <= 0 {
		return errors.New("FileSize should be not empty")
	}

	return nil
}
