package handler

import "errors"

var (
	ErrInvalidRequest = errors.New("invalid request")
	ErrTaskNotFound   = errors.New("task not found")
	ErrInvalidState   = errors.New("invalid task state")
)
