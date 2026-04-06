package handler

import (
	"errors"
	"media-asset-management-system/internal/transcoding/handler/contracts"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
)

const BaseURL = "/api/v1/transcode"

type API struct {
	service Service
}

func NewAPI(s Service) *API {
	return &API{service: s}
}

func (a *API) RegisterRoutes(r chi.Router) {
	r.Route(BaseURL, func(r chi.Router) {
		r.Post("/tasks", a.startTask)
		r.Get("/tasks/{taskId}", a.getTask)
		r.Post("/tasks/{externalJobId}/execute", a.executeTask)
	})
}

func (a *API) startTask(w http.ResponseWriter, r *http.Request) {
	req := &contracts.StartTaskRequest{}
	if err := render.DecodeJSON(r.Body, req); err != nil {
		render.Status(r, http.StatusBadRequest)
		render.JSON(w, r, map[string]string{"error": "invalid json"})
		return
	}

	res, err := a.service.StartTask(r.Context(), req)
	if err != nil {
		renderErr(w, r, err)
		return
	}

	render.Status(r, http.StatusCreated)
	render.JSON(w, r, res)
}

func (a *API) getTask(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "taskId")

	res, err := a.service.GetTask(r.Context(), taskID)
	if err != nil {
		renderErr(w, r, err)
		return
	}

	render.Status(r, http.StatusOK)
	render.JSON(w, r, res)
}

func (a *API) executeTask(w http.ResponseWriter, r *http.Request) {
	externalJobID := chi.URLParam(r, "externalJobId")
	workerID := r.Header.Get("X-Worker-ID")

	res, err := a.service.ExecuteTask(r.Context(), externalJobID, workerID)
	if err != nil {
		renderErr(w, r, err)
		return
	}

	render.Status(r, http.StatusOK)
	render.JSON(w, r, res)
}

func renderErr(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrInvalidRequest):
		render.Status(r, http.StatusBadRequest)
	case errors.Is(err, ErrTaskNotFound):
		render.Status(r, http.StatusNotFound)
	case errors.Is(err, ErrInvalidState):
		render.Status(r, http.StatusConflict)
	default:
		render.Status(r, http.StatusInternalServerError)
	}

	render.JSON(w, r, map[string]string{
		"error": err.Error(),
	})
}
