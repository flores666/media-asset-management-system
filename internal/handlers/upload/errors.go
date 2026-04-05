package upload

import "errors"

var (
	ErrInvalidRequest     = errors.New("invalid request")
	ErrUploadNotFound     = errors.New("upload not found")
	ErrAssetNotFound      = errors.New("asset not found")
	ErrInvalidUploadState = errors.New("invalid upload state")
	ErrPartOutOfRange     = errors.New("part number out of range")
	ErrPartMismatch       = errors.New("uploaded parts do not match complete request")
)
