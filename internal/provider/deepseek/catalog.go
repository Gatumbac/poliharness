// Package deepseek verifies API keys and discovers models without generating content.
package deepseek

import (
	"context"
	"encoding/json"
	"errors"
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

type Catalog struct{ endpoint string }

func New() Catalog { return Catalog{"https://api.deepseek.com/models"} }

var id = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9._-]{0,127}$")

func (c Catalog) List(ctx context.Context, key string) ([]string, error) {
	if strings.TrimSpace(key) == "" || strings.ContainsAny(key, " \r\n\t") {
		return nil, Status(http.StatusUnauthorized)
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	client := http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, c.endpoint, nil)
	if e != nil {
		return nil, ErrCatalog
	}
	req.Header.Set("Authorization", "Bearer "+key)
	res, e := client.Do(req)
	if e != nil {
		return nil, ErrCatalog
	}
	data, e := io.ReadAll(io.LimitReader(res.Body, 1<<20+1))
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, Status(res.StatusCode)
	}
	var payload struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if e != nil || len(data) > 1<<20 || json.Unmarshal(data, &payload) != nil || payload.Data == nil {
		return nil, ErrCatalog
	}
	var models []string
	for _, m := range payload.Data {
		if !strings.Contains(m.ID, "..") && id.MatchString(m.ID) && !strings.Contains(m.ID, key) {
			models = append(models, m.ID)
		}
	}
	slices.Sort(models)
	return slices.Compact(models), nil
}
