package api

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/course-go/delegato/internal/api/dto"
	"github.com/course-go/delegato/internal/database"
	"github.com/course-go/delegato/internal/gemini"
	"github.com/course-go/delegato/internal/prompt"
	"github.com/course-go/delegato/internal/status"
)

type API struct {
	gemini     gemini.Client
	repository database.Repository
	registry   status.Registry
}

func New(gemini gemini.Client, repository database.Repository, registry status.Registry) API {
	return API{
		gemini:     gemini,
		repository: repository,
		registry:   registry,
	}
}

func (a *API) GetStatus(w http.ResponseWriter, r *http.Request) {
	status := a.registry.Status()

	err := json.NewEncoder(w).Encode(status)
	if err != nil {
		slog.Error("failed encoding status response",
			"error", err.Error(),
		)
		w.WriteHeader(http.StatusInternalServerError)

		return
	}
}

func (a *API) PostPromptsHandler(w http.ResponseWriter, r *http.Request) {
	d := json.NewDecoder(r.Body)

	defer func() {
		_ = r.Body.Close()
	}()

	var data dto.Data[dto.PromptRequest]

	err := d.Decode(&data)
	if err != nil {
		slog.Error("failed decoding prompt request",
			"error", err.Error(),
		)
		w.WriteHeader(http.StatusInternalServerError)

		return
	}

	if data.Data.Prompt == "" {
		slog.Debug("client requested prompt with empty data")
		w.WriteHeader(http.StatusBadRequest)

		return
	}

	req := prompt.Request{
		Text: data.Data.Prompt,
	}

	rep, err := a.gemini.ForwardRequest(r.Context(), req)
	if err != nil {
		slog.Error("failed forwarding request to gemini",
			"error", err.Error(),
		)
		w.WriteHeader(http.StatusInternalServerError)

		return
	}

	go func() {
		prompt := prompt.Prompt{
			Request: req,
			Reply:   rep,
		}

		err := a.repository.RecordPrompt(r.Context(), prompt)
		if err != nil {
			slog.Error("failed saving prompt to repository",
				"error", err.Error(),
			)

			return
		}
	}()

	err = json.NewEncoder(w).Encode(
		dto.Data[dto.PromptResponse]{
			Data: dto.PromptResponse{
				Response: rep.Text,
			},
		},
	)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)

		return
	}
}
