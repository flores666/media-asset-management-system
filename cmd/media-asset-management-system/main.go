package main

import (
	"log/slog"
	"media-asset-management-system/internal/uploads/db"
	uploadHandler "media-asset-management-system/internal/uploads/handler"
	"media-asset-management-system/internal/uploads/handler/storage"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/jmoiron/sqlx"
	"github.com/joho/godotenv"
)

const address = "localhost:5110"

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		slog.Error("Failed to load environment variables", slog.Attr(slog.Any("Error", err.Error())))
		panic(err)
	}

	router := chi.NewRouter()

	slog.Debug("Router Created")

	pgxDb, err := db.NewStorage("pgx", os.Getenv("DB__CONNECTION_STRING"))
	if err != nil {
		slog.Error("Failed to init storage", slog.Attr(slog.Any("Error", err.Error())))
		panic(err)
	}

	migrator := db.MustGetNewMigrator(db.MigrationsEmbed, "migrations")
	err = migrator.ApplyMigration(pgxDb.DB)
	if err != nil {
		slog.Error("Failed to apply migration", slog.Attr(slog.Any("Error", err.Error())))
		panic(err)
	}

	slog.Info("Migration Applied")

	defer func(s *sqlx.DB) {
		err = pgxDb.Close()
		if err != nil {
			slog.Warn("Failed to close storage", slog.Attr(slog.Any("Error", err.Error())))
		}
	}(pgxDb)

	router.Use(middleware.RequestID)
	router.Use(middleware.Recoverer)
	router.Use(middleware.URLFormat)

	slog.Info("Middlewares Registered")

	uploadHandler.NewUploadApi(uploadHandler.NewUploadService(storage.NewPostgresStorage(pgxDb))).RegisterRoutes(router)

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
