// Package gemini discovers text generation candidates without generating content.
package gemini

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/Gatumbac/poliharness/internal/provider"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
)

var ErrCatalog = errors.New("catalog unavailable")

type Status int

func (s Status) Error() string   { return "catalog request rejected" }
func (s Status) HTTPStatus() int { return int(s) }

type Catalog struct{ endpoint string }

func New() Catalog { return Catalog{"https://generativelanguage.googleapis.com/v1beta/models"} }

var id = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$")

func (c Catalog) List(ctx context.Context, key string) ([]string, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	seen := map[string]bool{}
	var models []string
	token := ""
	for range 20 {
		if seen[token] {
			return nil, ErrCatalog
		}
		seen[token] = true
		address := c.endpoint + "?pageSize=100"
		if token != "" {
			address += "&pageToken=" + url.QueryEscape(token)
		}
		req, e := http.NewRequestWithContext(ctx, "GET", address, nil)
		if e != nil {
			return nil, ErrCatalog
		}
		req.Header.Set("x-goog-api-key", key)
		res, e := client.Do(req)
		if e != nil {
			return nil, ErrCatalog
		}
		data, e := io.ReadAll(io.LimitReader(res.Body, 1<<20+1))
		res.Body.Close()
		if res.StatusCode != 200 {
			return nil, Status(res.StatusCode)
		}
		var page struct {
			Models []struct {
				Name                       string
				SupportedGenerationMethods []string
			}
			NextPageToken string
		}
		if e != nil || len(data) > 1<<20 || json.Unmarshal(data, &page) != nil || page.Models == nil || len(page.Models) > 100 {
			return nil, ErrCatalog
		}
		for _, m := range page.Models {
			name, ok := strings.CutPrefix(m.Name, "models/")
			if ok && validModel(name) && !strings.Contains(name, key) && slices.Contains(m.SupportedGenerationMethods, "generateContent") {
				models = append(models, name)
			}
		}
		token = page.NextPageToken
		if token == "" {
			slices.Sort(models)
			return slices.Compact(models), nil
		}
	}
	return nil, ErrCatalog
}

const BaseURL = "https://generativelanguage.googleapis.com/v1beta/openai"

func validModel(model string) bool { return !strings.Contains(model, "..") && id.MatchString(model) }

func Descriptor() provider.Descriptor {
	return provider.Descriptor{
		Info:    provider.Info{ID: "gemini", DisplayName: "Gemini", CredentialTarget: "Google", CredentialURL: "https://aistudio.google.com/apikey"},
		BaseURL: BaseURL, Catalog: New(), ValidateModelID: validModel,
	}
}
