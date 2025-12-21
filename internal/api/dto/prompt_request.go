package dto

type PromptRequest struct {
	Prompt string `json:"prompt"`
	Model  string `json:"model"`
}
