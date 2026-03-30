package upload

type Storage interface {
	CreateUpload()
}

type storage struct {
}

func NewStorage() Storage {
	return &storage{}
}
