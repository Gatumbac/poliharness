package cli

import (
	"bytes"

	"github.com/Gatumbac/poliharness/internal/review"
	"strings"
	"testing"
)

func TestPermissionReport(t *testing.T) {
	var b bytes.Buffer
	u := reviewUI{out: &b}
	u.report(review.Report{Findings: []review.Finding{{Description: "Texto\x1b", Status: review.Partial}}, Estimate: &review.Estimate{Points: 8.75, Maximum: 10}})
	if strings.ContainsAny(b.String(), "\x1b") || !strings.Contains(b.String(), "8,75/10") {
		t.Fatal("report")
	}
}
