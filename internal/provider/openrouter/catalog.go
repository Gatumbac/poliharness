// Package openrouter verifies API keys and discovers tool-capable models without generating content.
package openrouter

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/Gatumbac/poliharness/internal/provider"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
)

var ErrCatalog = errors.New("catalog unavailable")

type Status int

func (s Status) Error() string   { return "catalog request rejected" }
func (s Status) HTTPStatus() int { return int(s) }

type Catalog struct{ baseURL string }

func New() Catalog { return Catalog{BaseURL} }

var id = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9._-]{0,63}/[A-Za-z0-9][A-Za-z0-9._:-]{0,63}$")

const (
	keyLimit    = 64 << 10
	modelsLimit = 8 << 20
)

func (c Catalog) List(ctx context.Context, key string) ([]string, error) {
	if strings.TrimSpace(key) == "" || strings.ContainsAny(key, " \r\n\t") {
		return nil, Status(http.StatusUnauthorized)
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	base := strings.TrimRight(c.baseURL, "/")
	if _, e := fetch(ctx, &client, base+"/key", key, keyLimit); e != nil {
		return nil, e
	}
	data, e := fetch(ctx, &client, base+"/models", key, modelsLimit)
	if e != nil {
		return nil, e
	}
	var payload struct {
		Data []struct {
			ID                  string   `json:"id"`
			SupportedParameters []string `json:"supported_parameters"`
		} `json:"data"`
	}
	if json.Unmarshal(data, &payload) != nil || payload.Data == nil {
		return nil, ErrCatalog
	}
	var models []string
	for _, m := range payload.Data {
		if validModel(m.ID) && !strings.Contains(m.ID, key) && slices.Contains(m.SupportedParameters, "tools") {
			models = append(models, m.ID)
		}
	}
	slices.Sort(models)
	return slices.Compact(models), nil
}

func fetch(ctx context.Context, client *http.Client, address, key string, limit int64) ([]byte, error) {
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if e != nil {
		return nil, ErrCatalog
	}
	req.Header.Set("Authorization", "Bearer "+key)
	res, e := client.Do(req)
	if e != nil {
		return nil, ErrCatalog
	}
	data, e := io.ReadAll(io.LimitReader(res.Body, limit+1))
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, Status(res.StatusCode)
	}
	if e != nil || int64(len(data)) > limit {
		return nil, ErrCatalog
	}
	return data, nil
}

const BaseURL = "https://openrouter.ai/api/v1"

func validModel(model string) bool {
	return !strings.Contains(model, "..") && id.MatchString(model) && len(model) <= 128 && !strings.HasSuffix(model, ":")
}

func Descriptor() provider.Descriptor {
	return provider.Descriptor{
		Info:    provider.Info{ID: "openrouter", DisplayName: "OpenRouter", CredentialTarget: "OpenRouter", CredentialURL: "https://openrouter.ai/keys"},
		BaseURL: BaseURL, Catalog: New(), ValidateModelID: validModel,
	}
}
