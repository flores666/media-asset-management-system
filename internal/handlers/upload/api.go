package upload

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type uploadApi struct {
	service UploadService
}

func NewUploadApi(s UploadService) *uploadApi {
	return &uploadApi{
		service: s,
	}
}

func (a *uploadApi) RegisterRoutes(r chi.Router) {
	r.Get("/", a.helloWorld)
}

func (a *uploadApi) helloWorld(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello World!"))
}
