package distribution

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const repo = "Gatumbac/poliharness"

func fetch(ctx context.Context, url string, n int64) []byte {
	req, e := http.NewRequestWithContext(ctx, "GET", url, nil)
	if e != nil {
		return nil
	}
	c := http.Client{Timeout: 2 * time.Minute, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) > 4 || r.URL.Scheme != "https" || !strings.HasSuffix(r.URL.Hostname(), ".githubusercontent.com") {
			return http.ErrUseLastResponse
		}
		return nil
	}}
	r, e := c.Do(req)
	if e != nil {
		return nil
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil
	}
	b, e := io.ReadAll(io.LimitReader(r.Body, n+1))
	if e != nil || int64(len(b)) > n {
		return nil
	}
	return b
}
func latest(ctx context.Context) string {
	var rel struct {
		Tag        string `json:"tag_name"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
	}
	if json.Unmarshal(fetch(ctx, "https://api.github.com/repos/"+repo+"/releases/latest", 1<<20), &rel) != nil || rel.Draft || rel.Prerelease || !versionPattern.MatchString(rel.Tag) || strings.Contains(rel.Tag, "-") {
		return ""
	}
	return rel.Tag
}
func newer(v, current string) bool {
	a, b := versionPattern.FindStringSubmatch(v), versionPattern.FindStringSubmatch(current)
	if a == nil || b == nil {
		return false
	}
	for i := 1; i <= 3; i++ {
		x, _ := strconv.Atoi(a[i])
		y, _ := strconv.Atoi(b[i])
		if x != y {
			return x > y
		}
	}
	return a[4] == "" && b[4] != ""
}
