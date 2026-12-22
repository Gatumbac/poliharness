// Package chatcompletions implements non-streaming function calling over HTTP.
package chatcompletions

import (
	"context"
	"errors"
	"fmt"
	"github.com/Gatumbac/poliharness/internal/consent"
	"github.com/Gatumbac/poliharness/internal/workspace"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Gatumbac/poliharness/internal/agent"
)

type Config struct {
	Provider               string
	BaseURL, APIKey, Model string
	HTTPClient             *http.Client
	DisableRetries         bool
}
type Client struct {
	retry                func()
	provider             string
	endpoint, key, model string
	http                 *http.Client
	wait                 func(context.Context, time.Duration) error
	disableRetries       bool
}

var (
	_ agent.Provider          = (*Client)(nil)
	_ agent.StreamingProvider = (*Client)(nil)
)

type StatusError struct{ Code int }

func (e StatusError) Error() string { return fmt.Sprintf("provider HTTP status %d", e.Code) }

var errTransport = errors.New("provider transport failure")

const maxResponse = 4 << 20

func New(cfg Config) (*Client, error) {
	u, e := url.Parse(strings.TrimSpace(cfg.BaseURL))
	if e != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" ||
		(u.Scheme != "https" && !(u.Scheme == "http" && net.ParseIP(u.Hostname()).IsLoopback())) {
		return nil, errors.New("invalid provider endpoint")
	}
	if strings.TrimSpace(cfg.Model) == "" || cfg.APIKey == "" || strings.ContainsAny(cfg.APIKey, " \r\n\t") {
		return nil, errors.New("invalid provider credentials or model")
	}
	h := http.Client{}
	if cfg.HTTPClient != nil {
		h = *cfg.HTTPClient
	}
	if h.Timeout <= 0 {
		h.Timeout = 60 * time.Second
	}
	h.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	if cfg.Provider == "" {
		cfg.Provider = "chatcompletions"
	}
	return &Client{nil, cfg.Provider, strings.TrimRight(u.String(), "/") + "/chat/completions", cfg.APIKey, cfg.Model, &h, wait, cfg.DisableRetries}, nil
}
func (c *Client) Target() consent.Target {
	return consent.Target{Provider: c.provider, Model: c.model, Endpoint: c.endpoint}
}
func (c *Client) Complete(ctx context.Context, in agent.CompletionRequest) (agent.CompletionResponse, error) {
	var zero agent.CompletionResponse
	if ctx.Err() != nil {
		return zero, ctx.Err()
	}
	payload, e := encode(c.model, in)
	if e != nil {
		return zero, errProtocol
	}
	snapshot := string(payload)
	for attempt := 0; ; attempt++ {
		var data []byte
		e := consent.Transfer(ctx, c.Target(), snapshot, c.key, func(ctx context.Context, s workspace.Snapshot) error {
			var err error
			data, err = c.post(ctx, s)
			return err
		})
		if ctx.Err() != nil {
			return zero, ctx.Err()
		}
		if e == nil {
			return decode(data)
		}
		status, ok := e.(StatusError)
		if c.disableRetries || !ok || attempt >= len(delays) || (status.Code != 429 && status.Code != 503) {
			return zero, e
		}
		if c.retry != nil {
			c.retry()
		}
		if e = c.wait(ctx, delays[attempt]); e != nil {
			return zero, e
		}
	}
}
func (c *Client) post(ctx context.Context, s workspace.Snapshot) ([]byte, error) {
	req, e := http.NewRequestWithContext(ctx, http.MethodPost, s.Destination, strings.NewReader(s.Payload))
	if e != nil {
		return nil, errTransport
	}
	req.Header.Set("Authorization", "Bearer "+c.key)
	req.Header.Set("Content-Type", "application/json")
	resp, e := c.http.Do(req)
	if errors.Is(e, context.DeadlineExceeded) {
		return nil, context.DeadlineExceeded
	}
	if e != nil {
		return nil, errTransport
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, StatusError{resp.StatusCode}
	}
	data, e := io.ReadAll(io.LimitReader(resp.Body, maxResponse+1))
	if e != nil || len(data) > maxResponse {
		return nil, errTransport
	}
	return data, nil
}

// OnRetry installs a notification before this session starts.
func (c *Client) OnRetry(f func()) { c.retry = f }

func (e StatusError) Failure() agent.Failure {
	switch e.Code {
	case 401, 403:
		return agent.AccessRejected
	case 429:
		return agent.RateLimited
	case 404:
		return agent.UnknownModel
	case 408, 504:
		return agent.TimedOut
	default:
		return agent.Unavailable
	}
}
