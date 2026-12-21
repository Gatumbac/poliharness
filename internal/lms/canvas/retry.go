package canvas

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	a "github.com/Gatumbac/poliharness/internal/academic"
)

var transient = errors.New("temporary read failure")

func exhausted(res *http.Response) bool {
	if n, e := strconv.ParseFloat(res.Header.Get("X-Rate-Limit-Remaining"), 64); e == nil && n == 0 {
		return true
	}
	var body struct {
		Code string `json:"code"`
	}
	data, e := io.ReadAll(io.LimitReader(res.Body, 16385))
	return e == nil && len(data) <= 16384 && json.Unmarshal(data, &body) == nil && body.Code == "rate_limit_exceeded"
}

func sleep(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
func delay(raw string, now time.Time, fallback time.Duration) time.Duration {
	raw = strings.TrimSpace(raw)
	if raw != "" && strings.Trim(raw, "0123456789") == "" {
		n, e := strconv.ParseUint(raw, 10, 32)
		if e != nil || n > 10 {
			return 11 * time.Second
		}
		return time.Duration(n) * time.Second
	}
	if date, e := http.ParseTime(raw); e == nil {
		return max(0, date.Sub(now))
	}
	return fallback
}

// Each operation owns a local retry budget shared across all its pages.
func (c *Client) request(ctx context.Context, u *url.URL, retries *int) (json.RawMessage, http.Header, error) {
	for i := 0; i <= 2; i++ {
		data, h, e := c.attempt(ctx, u)
		if e != transient {
			return data, h, e
		}
		if i == 2 || *retries == 0 {
			break
		}
		d := delay(h.Get("Retry-After"), c.now(), time.Second<<i)
		deadline, _ := ctx.Deadline()
		if d > 10*time.Second || d >= time.Until(deadline) || ctx.Err() != nil {
			break
		}
		*retries--
		if c.wait(ctx, d) != nil {
			break
		}
	}
	return nil, nil, a.ErrUnavailable
}
