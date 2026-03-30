package main

import (
	"log/slog"
	"media-asset-management-system/internal/handlers/upload"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

const address = "localhost:5110"

func main() {
	router := chi.NewRouter()

	slog.Debug("Router Created")

	upload.NewUploadApi(upload.NewUploadSerivce(upload.NewStorage())).RegisterRoutes(router)

	slog.Info("Upload Api RoutesRegistered")

	server := http.Server{
		Addr:              address,
		ReadHeaderTimeout: time.Duration(5 * time.Second),
		Handler:           router,
	}

	slog.Info("Server Configured")
	slog.Info("Starting server...", slog.Attr{Key: "Address", Value: slog.StringValue(address)})

	if err := server.ListenAndServe(); err != nil {
		slog.Error("Error While Starting Server", slog.Attr{Key: "Error", Value: slog.StringValue(err.Error())})
	}
}
