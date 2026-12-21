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
	"sync"
	"time"

	a "github.com/Gatumbac/poliharness/internal/academic"
)

type Client struct {
	account         string
	now             func() time.Time
	wait            func(context.Context, time.Duration) error
	mu              sync.Mutex
	stop            context.CancelCauseFunc
	gate            chan struct{}
	origin, token   string
	http            *http.Client
	parent          context.Context
	limit           int64
	collectionLimit int
	retryBudget     int
	personal        bool
}

func NewClient(parent context.Context, token string) (*Client, error) {
	return newClient(parent, token, false)
}

func newClient(parent context.Context, token string, personal bool) (*Client, error) {
	if parent.Err() != nil {
		return nil, parent.Err()
	}
	if token == "" || strings.IndexFunc(token, func(r rune) bool { return r <= 32 || r > 126 }) >= 0 {
		return nil, a.ErrUnavailable
	}
	life, stop := context.WithCancelCause(parent)
	budget, slots := 4, 4
	if personal {
		budget, slots = 0, 1
	}
	// Personal acceptance disables reuse to prevent transparent GET retries on stale connections.
	transport := &http.Transport{
		DisableKeepAlives:   personal,
		MaxIdleConnsPerHost: slots,
		IdleConnTimeout:     90 * time.Second,
		TLSHandshakeTimeout: 10 * time.Second,
	}
	c := &Client{personal: personal, collectionLimit: 32 << 20, retryBudget: budget, now: time.Now, wait: sleep, stop: stop, gate: make(chan struct{}, slots), origin: a.ESPOLOrigin, token: token, parent: life, limit: 4 << 20, http: &http.Client{Transport: transport, Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	context.AfterFunc(life, c.Close)
	return c, nil
}

// Concurrency reports the maximum number of parallel requests supported by this client.
func (c *Client) Concurrency() int { return cap(c.gate) }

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
	return c.operation(ctx, func(ctx context.Context, retries *int) (json.RawMessage, error) {
		data, _, err := c.request(ctx, u, retries)
		return data, err
	})
}

func (c *Client) attempt(ctx context.Context, u *url.URL) (json.RawMessage, http.Header, error) {
	if !c.valid(u) {
		return nil, nil, a.ErrUnavailable
	}
	req, e := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if e != nil {
		return nil, nil, a.ErrUnavailable
	}
	c.mu.Lock()
	if ctx.Err() != nil || c.parent.Err() != nil {
		c.mu.Unlock()
		return nil, nil, a.ErrUnavailable
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	c.mu.Unlock()
	req.Header.Set("Accept", "application/json+canvas-string-ids")
	res, e := c.http.Do(req)
	if e != nil {
		return nil, nil, a.ErrUnavailable
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		switch res.StatusCode {
		case 429, 503:
			return nil, res.Header, transient
		case 401:
			c.stop(a.ErrExpired)
			c.Close()
			return nil, nil, a.ErrExpired
		case 403:
			if exhausted(res) {
				return nil, res.Header, transient
			}
			return nil, nil, a.ErrForbidden
		case 404:
			return nil, nil, a.ErrNotFound
		}
		return nil, nil, a.ErrUnavailable
	}
	typ, _, e := mime.ParseMediaType(res.Header.Get("Content-Type"))
	if e != nil || typ != "application/json" && typ != "application/json+canvas-string-ids" && !(strings.HasPrefix(typ, "application/") && strings.HasSuffix(typ, "+json")) {
		return nil, nil, a.ErrUnavailable
	}
	data, e := io.ReadAll(io.LimitReader(res.Body, c.limit+1))
	if e != nil || int64(len(data)) > c.limit || !json.Valid(data) {
		return nil, nil, a.ErrUnavailable
	}
	return data, res.Header, nil
}

func (c *Client) Close() {
	c.stop(context.Canceled)
	c.mu.Lock()
	c.token = ""
	c.mu.Unlock()
	c.http.CloseIdleConnections()
}

// Bound concurrent operations while giving each operation its own deadline and retry budget.
func (c *Client) operation(parent context.Context, run func(context.Context, *int) (json.RawMessage, error)) (json.RawMessage, error) {
	ctx, cancel := context.WithTimeout(parent, time.Minute)
	defer cancel()
	detach := context.AfterFunc(c.parent, cancel)
	defer detach()
	var data json.RawMessage
	var err error
	select {
	case c.gate <- struct{}{}:
		defer func() { <-c.gate }()
		if ctx.Err() == nil && c.parent.Err() == nil {
			retries := c.retryBudget
			data, err = run(ctx, &retries)
		}
	case <-ctx.Done():
	}
	if parent.Err() != nil {
		return nil, parent.Err()
	}
	if c.parent.Err() != nil {
		if context.Cause(c.parent) == a.ErrExpired {
			return nil, a.ErrExpired
		}
		return nil, c.parent.Err()
	}
	if ctx.Err() != nil {
		return nil, a.ErrUnavailable
	}
	return data, err
}
