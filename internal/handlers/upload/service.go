package upload

import "media-asset-management-system/internal/handlers/upload/contracts"

type UploadService interface {
	InitUpload(request *contracts.InitUploadRequest) (*contracts.InitUploadResponse, error)
}

type uploadService struct {
	storage Storage
}

func NewUploadSerivce(s Storage) UploadService {
	return &uploadService{
		storage: s,
	}
}

func (u *uploadService) InitUpload(request *contracts.InitUploadRequest) (*contracts.InitUploadResponse, error) {
	if err := ValidateInitUploadRequest(request); err != nil {
		return nil, err
	}

	return nil, nil
}
