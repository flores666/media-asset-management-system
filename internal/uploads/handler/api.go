package upload

import (
	"errors"
	"io"
	"media-asset-management-system/internal/uploads/handler/contracts"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
)

const BaseURL = "/api/v1"

type uploadApi struct {
	service UploadService
}

func NewUploadApi(s UploadService) *uploadApi {
	return &uploadApi{
		service: s,
	}
}

func (a *uploadApi) RegisterRoutes(r chi.Router) {
	r.Route(BaseURL, func(r chi.Router) {
		r.Post("/uploads/init", a.initUpload)
		r.Get("/uploads/{uploadId}", a.getUpload)
		r.Put("/uploads/{uploadId}/parts/{partNumber}", a.uploadPart)
		r.Post("/uploads/{uploadId}/complete", a.completeUpload)
		r.Get("/assets/{assetId}/status", a.getAssetStatus)
	})
}

func (a *uploadApi) initUpload(w http.ResponseWriter, r *http.Request) {
	request := &contracts.InitUploadRequest{}
	if err := render.DecodeJSON(r.Body, request); err != nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{"error": "invalid json"})
		return
	}

	result, err := a.service.InitUpload(request)
	if err != nil {
		renderAppError(w, r, err)
		return
	}

	render.Status(r, http.StatusCreated)
	render.JSON(w, r, result)
}

func (a *uploadApi) getUpload(w http.ResponseWriter, r *http.Request) {
	uploadID := chi.URLParam(r, "uploadId")

	result, err := a.service.GetUpload(uploadID)
	if err != nil {
		renderAppError(w, r, err)
		return
	}

	render.Status(r, http.StatusOK)
	render.JSON(w, r, result)
}

func (a *uploadApi) uploadPart(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	uploadID := chi.URLParam(r, "uploadId")
	partNumberStr := chi.URLParam(r, "partNumber")

	partNumber, err := strconv.Atoi(partNumberStr)
	if err != nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{"error": "invalid partNumber"})
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{"error": "failed to read request body"})
		return
	}

	result, err := a.service.UploadPart(uploadID, partNumber, body)
	if err != nil {
		renderAppError(w, r, err)
		return
	}

	render.Status(r, http.StatusOK)
	render.JSON(w, r, result)
}

func (a *uploadApi) completeUpload(w http.ResponseWriter, r *http.Request) {
	uploadID := chi.URLParam(r, "uploadId")

	request := &contracts.CompleteUploadRequest{}
	if err := render.DecodeJSON(r.Body, request); err != nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{"error": "invalid json"})
		return
	}

	result, err := a.service.CompleteUpload(uploadID, request)
	if err != nil {
		renderAppError(w, r, err)
		return
	}

	render.Status(r, http.StatusOK)
	render.JSON(w, r, result)
}

func (a *uploadApi) getAssetStatus(w http.ResponseWriter, r *http.Request) {
	assetID := chi.URLParam(r, "assetId")

	result, err := a.service.GetAssetStatus(assetID)
	if err != nil {
		renderAppError(w, r, err)
		return
	}

	render.Status(r, http.StatusOK)
	render.JSON(w, r, result)
}

func renderAppError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrInvalidRequest),
		errors.Is(err, ErrPartOutOfRange):
		render.Status(r, http.StatusBadRequest)

	case errors.Is(err, ErrUploadNotFound),
		errors.Is(err, ErrAssetNotFound):
		render.Status(r, http.StatusNotFound)

	case errors.Is(err, ErrInvalidUploadState),
		errors.Is(err, ErrPartMismatch):
		render.Status(r, http.StatusConflict)

	default:
		render.Status(r, http.StatusInternalServerError)
	}

	render.JSON(w, r, map[string]string{
		"error": err.Error(),
	})
}
