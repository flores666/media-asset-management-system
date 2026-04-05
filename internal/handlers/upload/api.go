package upload

import (
	"media-asset-management-system/internal/handlers/upload/contracts"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
)

const BaseUrl = "/api/v1/uploads/"

type uploadApi struct {
	service UploadService
}

func NewUploadApi(s UploadService) *uploadApi {
	return &uploadApi{
		service: s,
	}
}

func (a *uploadApi) RegisterRoutes(r chi.Router) {
	r.Post(BaseUrl+"init", a.initUpload)
}

func (a *uploadApi) initUpload(w http.ResponseWriter, r *http.Request) {
	request := &contracts.InitUploadRequest{}

	if err := render.DecodeJSON(r.Body, request); err != nil {
		render.Status(r, http.StatusBadRequest)
		return
	}

	result, err := a.service.InitUpload(request)
	if err != nil {
		render.Status(r, http.StatusInternalServerError)
	} else {
		render.Status(r, http.StatusOK)
	}

	render.JSON(w, r, result)
}
