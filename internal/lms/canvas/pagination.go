package canvas

import (
	"context"
	"encoding/json"
	"mime"
	"net/url"
	"strings"

	a "github.com/Gatumbac/poliharness/internal/academic"
)

// Split only outside URI references and quoted parameter values.
func links(line string) ([]string, error) {
	var parts []string
	start := 0
	var end rune
	escaped := false
	for i, r := range line {
		if escaped {
			escaped = false
			continue
		}
		if end != 0 {
			if r == end {
				end = 0
			} else if end == '"' && r == '\\' {
				escaped = true
			}
			continue
		}
		switch r {
		case '<':
			end = '>'
		case '"':
			end = '"'
		case ',':
			parts = append(parts, line[start:i])
			start = i + 1
		}
	}
	if end != 0 {
		return nil, a.ErrUnavailable
	}
	return append(parts, line[start:]), nil
}

func (c *Client) next(base *url.URL, headers []string) (*url.URL, error) {
	var next *url.URL
	for _, line := range headers {
		parts, e := links(line)
		if e != nil {
			return nil, e
		}
		for _, p := range parts {
			raw, tail, ok := strings.Cut(strings.TrimSpace(p), ">")
			if !ok || !strings.HasPrefix(raw, "<") {
				return nil, a.ErrUnavailable
			}
			_, params, e := mime.ParseMediaType("link" + strings.TrimSpace(tail))
			if e != nil {
				return nil, a.ErrUnavailable
			}
			for _, rel := range strings.Fields(params["rel"]) {
				if !strings.EqualFold(rel, "next") {
					continue
				}
				ref, e := url.Parse(raw[1:])
				if e != nil || strings.Contains(raw, "#") || ref.Path != "" && strings.Contains(ref.Path, "..") {
					return nil, a.ErrUnavailable
				}
				u := base.ResolveReference(ref)
				if !c.valid(u) || u.Path != base.Path || next != nil && next.String() != u.String() {
					return nil, a.ErrUnavailable
				}
				next = u
			}
		}
	}
	return next, nil
}

func (c *Client) list(parent context.Context, route string, q url.Values) ([]json.RawMessage, error) {
	rows := []json.RawMessage{}
	_, err := c.operation(parent, func(ctx context.Context, retries *int) (json.RawMessage, error) {
		if !strings.HasPrefix(route, "/api/v1/") || strings.ContainsAny(route, "?#") {
			return nil, a.ErrUnavailable
		}
		u, e := url.Parse(c.origin + route)
		if e != nil {
			return nil, a.ErrUnavailable
		}
		params := q.Encode()
		u.RawQuery = "per_page=100"
		if params != "" {
			u.RawQuery += "&" + params
		}
		seen := map[string]bool{}
		total := 0
		for u != nil {
			if len(seen) >= 50 || seen[u.String()] {
				return nil, a.ErrUnavailable
			}
			seen[u.String()] = true
			data, h, e := c.request(ctx, u, retries)
			if e != nil {
				return nil, e
			}
			total += len(data)
			if total > c.collectionLimit {
				return nil, a.ErrUnavailable
			}
			var page []json.RawMessage
			if json.Unmarshal(data, &page) != nil || page == nil || len(rows)+len(page) > 5000 {
				return nil, a.ErrUnavailable
			}
			rows = append(rows, page...)
			u, e = c.next(u, h.Values("Link"))
			if e != nil {
				return nil, e
			}
		}
		return nil, nil
	})
	if err != nil {
		return nil, err
	}
	return rows, nil
}
