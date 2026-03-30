package upload

type UploadService interface {
	Get()
}

type uploadService struct {
}

func (s *uploadService) Get() {

}

func NewUploadSerivce() UploadService {
	return &uploadService{}
}
