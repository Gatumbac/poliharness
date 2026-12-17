package cli

import (
	"bytes"
	"github.com/Gatumbac/poliharness/internal/consent"
	"github.com/Gatumbac/poliharness/internal/review"
	"strings"
	"testing"
)

func TestPermissionReport(t *testing.T) {
	var b bytes.Buffer
	calls := 0
	u := reviewUI{diag: &b, out: &b, d: Dependencies{Read: func(bool) (string, error) { calls++; return "s", nil }}}
	u.req.Mode = review.Local
	p := permission{ui: &u}
	s := consent.Scope{Mode: consent.Local, Paths: []string{"src"}}
	s.Task.Workspace = "/private/project"
	if !p.confirm(s.Task.Workspace, s.Paths) || !p.approve(s) || calls != 1 {
		t.Fatal("duplicate prompt")
	}
	s.Paths = []string{"."}
	if p.approve(s) {
		t.Fatal("expanded access")
	}
	u.report(review.Report{Findings: []review.Finding{{Description: "Texto\x1b", Status: review.Partial}}, Estimate: &review.Estimate{Points: 8.75, Maximum: 10}})
	if strings.ContainsAny(b.String(), "\x1b") || !strings.Contains(b.String(), "8,75/10") {
		t.Fatal("report")
	}
}
