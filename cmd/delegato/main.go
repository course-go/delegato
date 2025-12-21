package main

import (
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	"github.com/course-go/delegato/internal/api"
	"github.com/course-go/delegato/internal/database"
	"github.com/course-go/delegato/internal/gemini"
	"github.com/course-go/delegato/internal/status"
)

const serviceName = "Delegato"

func main() {
	registry := status.NewRegistry(serviceName)

	client, err := gemini.NewClient()
	if err != nil {
		slog.Error("failed creating gemini client",
			"error", err.Error(),
		)
		registry.RegisterComponent(gemini.ComponentName, status.ERROR)
	} else {
		slog.Info("initialized gemini client")
		registry.RegisterComponent(gemini.ComponentName, status.OK)
	}

	repository, err := database.NewRepository()
	if err != nil {
		slog.Error("failed creating database repository",
			"error", err.Error(),
		)
		registry.RegisterComponent(database.ComponentName, status.ERROR)
	} else {
		slog.Info("initialized database repository")
		registry.RegisterComponent(database.ComponentName, status.OK)
	}

	api := api.New(client, repository, registry)

	registry.RegisterComponent("api", status.OK)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /status", api.GetStatus)
	mux.HandleFunc("POST /prompts", api.PostPromptsHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	server := http.Server{
		Addr:              net.JoinHostPort("0.0.0.0", port),
		Handler:           mux,
		ReadTimeout:       10 * time.Second, //nolint: mnd
		ReadHeaderTimeout: 5 * time.Second,  //nolint: mnd
	}

	err = server.ListenAndServe()
	if errors.Is(err, http.ErrServerClosed) {
		return
	}

	if err != nil {
		slog.Error("failed running server",
			"error", err.Error(),
		)

		os.Exit(1)
	}
}
