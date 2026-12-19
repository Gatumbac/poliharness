// Package canvas implements the read-only ESPOL transport.
package canvas

import (
	"context"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	a "github.com/Gatumbac/poliharness/internal/academic"
)

type Client struct {
	origin, token string
	http          *http.Client
	parent        context.Context
	limit         int64
}

func NewClient(parent context.Context, token string) (*Client, error) {
	if parent.Err() != nil {
		return nil, parent.Err()
	}
	if token == "" || strings.IndexFunc(token, func(r rune) bool { return r <= 32 || r > 126 }) >= 0 {
		return nil, a.ErrUnavailable
	}
	return &Client{origin: a.ESPOLOrigin, token: token, parent: parent, limit: 4 << 20, http: &http.Client{Transport: &http.Transport{}, Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

func (c *Client) valid(u *url.URL) bool {
	if u == nil || u.Scheme != "https" || "https://"+u.Host != c.origin || u.User != nil || u.Fragment != "" || u.Opaque != "" || !strings.HasPrefix(u.Path, "/api/v1/") || path.Clean(u.Path) != u.Path || u.EscapedPath() != u.Path {
		return false
	}
	q, e := url.ParseQuery(u.RawQuery)
	if e != nil {
		return false
	}
	for k := range q {
		switch strings.ToLower(k) {
		case "access_token", "token", "authorization", "api_key", "password", "refresh_token":
			return false
		}
	}
	return true
}

func (c *Client) get(ctx context.Context, route string, q url.Values) (json.RawMessage, error) {
	u, e := url.Parse(c.origin + route)
	if e != nil || !strings.HasPrefix(route, "/api/v1/") || strings.ContainsAny(route, "?#") {
		return nil, a.ErrUnavailable
	}
	u.RawQuery = q.Encode()
	data, _, err := c.request(ctx, u)
	return data, err
}

func (c *Client) request(ctx context.Context, u *url.URL) (json.RawMessage, http.Header, error) {
	if !c.valid(u) {
		return nil, nil, a.ErrUnavailable
	}
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if e != nil {
		return nil, nil, a.ErrUnavailable
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Accept", "application/json")
	res, e := c.http.Do(req)
	if e != nil {
		return nil, nil, a.ErrUnavailable
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, nil, a.ErrUnavailable
	}
	typ, _, e := mime.ParseMediaType(res.Header.Get("Content-Type"))
	if e != nil || typ != "application/json" && !(strings.HasPrefix(typ, "application/") && strings.HasSuffix(typ, "+json")) {
		return nil, nil, a.ErrUnavailable
	}
	data, e := io.ReadAll(io.LimitReader(res.Body, c.limit+1))
	if e != nil || int64(len(data)) > c.limit || !json.Valid(data) {
		return nil, nil, a.ErrUnavailable
	}
	return data, res.Header, nil
}
