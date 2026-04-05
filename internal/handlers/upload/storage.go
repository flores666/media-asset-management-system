package upload

import "github.com/jmoiron/sqlx"

type Storage interface {
	CreateUpload()
}

type storage struct {
	db *sqlx.DB
}

func NewStorage(db *sqlx.DB) Storage {
	return &storage{
		db: db,
	}
}

func (s *storage) CreateUpload() {

}
