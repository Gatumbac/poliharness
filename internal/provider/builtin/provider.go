// Package builtin composes the supported provider integrations.
package builtin

import (
	"errors"
	"github.com/Gatumbac/poliharness/internal/provider"
	"github.com/Gatumbac/poliharness/internal/provider/deepseek"
	"github.com/Gatumbac/poliharness/internal/provider/gemini"
	"github.com/Gatumbac/poliharness/internal/provider/openrouter"

	"github.com/Gatumbac/poliharness/internal/credentials"
	"github.com/Gatumbac/poliharness/internal/provider/chatcompletions"
)

func Descriptors() []provider.Descriptor {
	return []provider.Descriptor{gemini.Descriptor(), openrouter.Descriptor(), deepseek.Descriptor()}
}
func Registry() (provider.Registry, error) { return provider.NewRegistry(Descriptors()...) }

// DevelopmentProvider is opt-in. Never initialize it from direct commands.
func DevelopmentProvider() (*chatcompletions.Client, error) {
	name, model, key, e := credentials.Environment()
	if e != nil {
		return nil, e
	}
	r, e := Registry()
	if e != nil {
		return nil, e
	}
	if !r.ValidModel(name, model) {
		return nil, errors.New("invalid development provider or model")
	}
	baseURL, e := r.BaseURL(name)
	if e != nil {
		return nil, e
	}
	return chatcompletions.New(chatcompletions.Config{Provider: name,
		BaseURL: baseURL,
		Model:   model, APIKey: key,
	})
}
