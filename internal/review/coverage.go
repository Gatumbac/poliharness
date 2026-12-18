package review

import (
	"context"
	"crypto/sha256"
	"github.com/Gatumbac/poliharness/internal/workspace"
	"path/filepath"
	"strings"
)

type document struct {
	version [32]byte
	total   int
	stale   bool
	lines   map[int]string
	read    map[int]bool
}
type coverage map[string]*document

// Index only delivered excerpts. A fresh local digest can invalidate them,
// but bytes from the verification read never count as inspected evidence.
func inspect(ctx context.Context, r *workspace.Reader, records []workspace.Evidence) coverage {
	files := coverage{}
	if r == nil {
		return files
	}
	for _, e := range records {
		if e.Workspace != r.Key().Workspace || !filepath.IsLocal(e.Path) || e.StartLine < 1 || e.EndLine > e.Total {
			continue
		}
		d := files[e.Path]
		if d == nil {
			text, err := r.Read(ctx, e.Path)
			d = &document{version: sha256.Sum256([]byte(text)), total: e.Total, stale: err != nil, lines: map[int]string{}, read: map[int]bool{}}
			files[e.Path] = d
		}
		ls := strings.Split(e.Excerpt, "\n")
		if d.version != e.Version || d.total != e.Total || len(ls) != e.EndLine-e.StartLine+1 {
			d.stale = true
			continue
		}
		for i, line := range ls {
			n := e.StartLine + i
			d.lines[n] = line
			if !e.Search {
				d.read[n] = true
			}
		}
	}
	return files
}
func (c coverage) valid(ref Citation, complete bool) bool {
	return c.citationIssue(ref, complete) == ""
}

func (c coverage) citationIssue(ref Citation, complete bool) string {
	d := c[ref.Path]
	if d == nil || d.stale {
		return "unavailable_document"
	}
	if ref.Start < 1 || ref.End < ref.Start || ref.End > d.total {
		return "invalid_range"
	}
	if complete && (len(d.read) != d.total || ref.Start != 1 || ref.End != d.total) {
		return "incomplete_document"
	}
	var text strings.Builder
	for n := ref.Start; n <= ref.End; n++ {
		line, ok := d.lines[n]
		if !ok {
			return "unseen_line"
		}
		if n > ref.Start {
			text.WriteByte('\n')
		}
		text.WriteString(line)
	}
	if ref.Quote != "" && !strings.Contains(text.String(), ref.Quote) {
		return "quote_mismatch"
	}
	return ""
}
func (c coverage) evidenceIssue(f Finding) string {
	if f.Reference != nil && !c.valid(*f.Reference, false) {
		return "invalid_reference"
	}
	switch f.Status {
	case Missing:
		if len(f.Evidence) != 1 {
			return "omission_citation_count"
		}
	case Satisfied, Partial, Unverified:
		if len(f.Evidence) == 0 && f.Source != "general" {
			return "missing_citation"
		}
	case Unknown:
		if f.Rating != "" {
			return "unknown_rating"
		}
	default:
		return "invalid_status"
	}
	for _, ref := range f.Evidence {
		if issue := c.citationIssue(ref, f.Status == Missing); issue != "" {
			return issue
		}
	}
	return ""
}
