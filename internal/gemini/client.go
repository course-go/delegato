package gemini

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/course-go/delegato/internal/prompt"
	"google.golang.org/genai"
)

const ComponentName = "gemini"

var (
	ErrNoAPIKeySet    = errors.New("no api key set")
	ErrClientDisabled = errors.New("client disabled")
)

type Client struct {
	client *genai.Client
}

func NewClient() (c Client, err error) {
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		return Client{}, ErrNoAPIKeySet
	}

	client, err := genai.NewClient(context.Background(), &genai.ClientConfig{
		APIKey:  apiKey,
		Backend: genai.BackendGeminiAPI,
	})
	if err != nil {
		slog.Error("failed initializing gemini client",
			"error", err.Error(),
		)

		return Client{}, fmt.Errorf("failed initializing gemini client: %w", err)
	}

	return Client{
		client: client,
	}, nil
}

func (c *Client) ForwardRequest(ctx context.Context, request prompt.Request) (reply prompt.Reply, err error) {
	if c.client == nil {
		return prompt.Reply{}, ErrClientDisabled
	}

	result, err := c.client.Models.GenerateContent(ctx, request.Model, genai.Text(request.Text), nil)
	if err != nil {
		slog.Error("failed generating content",
			"error", err.Error(),
		)

		return prompt.Reply{}, fmt.Errorf("failed generating content: %w", err)
	}

	return prompt.Reply{
		Text: result.Text(),
	}, nil
}
