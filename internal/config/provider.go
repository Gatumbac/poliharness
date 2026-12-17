package config

import (
	"errors"
	"github.com/Gatumbac/poliharness/internal/credentials"
	"github.com/Gatumbac/poliharness/internal/provider/chatcompletions"
)

const GeminiBaseURL = "https://generativelanguage.googleapis.com/v1beta/openai"

// DevelopmentProvider is opt-in. Never initialize it from direct commands.
func DevelopmentProvider() (*chatcompletions.Client, error) {
	name, model, key, e := credentials.Environment()
	if e != nil {
		return nil, e
	}
	if name != "gemini" {
		return nil, errors.New("unsupported provider")
	}
	return chatcompletions.New(chatcompletions.Config{Provider: "gemini",
		BaseURL: GeminiBaseURL,
		Model:   model, APIKey: key,
	})
}
