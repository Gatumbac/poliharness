package config

import (
	"errors"
	"github.com/Gatumbac/poliharness/internal/credentials"
	"github.com/Gatumbac/poliharness/internal/provider/chatcompletions"
)

const (
	GeminiBaseURL     = "https://generativelanguage.googleapis.com/v1beta/openai"
	OpenRouterBaseURL = "https://openrouter.ai/api/v1"
	DeepSeekBaseURL   = "https://api.deepseek.com"
)

func BaseURL(provider string) (string, error) {
	switch provider {
	case "gemini":
		return GeminiBaseURL, nil
	case "openrouter":
		return OpenRouterBaseURL, nil
	case "deepseek":
		return DeepSeekBaseURL, nil
	default:
		return "", errors.New("unsupported provider")
	}
}

// DevelopmentProvider is opt-in. Never initialize it from direct commands.
func DevelopmentProvider() (*chatcompletions.Client, error) {
	name, model, key, e := credentials.Environment()
	if e != nil {
		return nil, e
	}
	baseURL, e := BaseURL(name)
	if e != nil {
		return nil, e
	}
	return chatcompletions.New(chatcompletions.Config{Provider: name,
		BaseURL: baseURL,
		Model:   model, APIKey: key,
	})
}
