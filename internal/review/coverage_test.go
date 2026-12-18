package review

import (
	"github.com/Gatumbac/poliharness/internal/workspace"
	"os"
	"path/filepath"
	"testing"
)

func TestCoverage(t *testing.T) {
	ctx := t.Context()
	root := t.TempDir()
	p := filepath.Join(root, "draft.md")
	write := func(v string) {
		if e := os.WriteFile(p, []byte(v), 0600); e != nil {
			t.Fatal(e)
		}
	}
	write("one\ntwo\nthree")
	w, _ := workspace.NewLocal(links{}, root)
	r, e := w.OpenTemporary(ctx, nil, func(string, []string) bool { return true })
	if e != nil {
		t.Fatal(e)
	}
	defer r.Close()
	a, _ := r.ReadLines(ctx, "draft.md", 1, 2)
	b, _ := r.ReadLines(ctx, "draft.md", 3, 3)
	all := Citation{"draft.md", 1, 3, "two"}
	check := func(full bool, items ...workspace.Evidence) {
		if inspect(ctx, r, items).valid(all, true) != full {
			t.Fatal("coverage mismatch")
		}
	}
	check(false, a)
	check(true, a, b)
	hits, _ := r.Search(ctx, "three")
	check(false, a, hits.Evidence[0])
	for _, ref := range []Citation{{"draft.md", 1, 4, ""}, {"fake", 1, 1, ""}, {"draft.md", 2, 2, "fake"}} {
		if inspect(ctx, r, []workspace.Evidence{a, b}).valid(ref, false) {
			t.Fatal("invalid reference")
		}
	}
	write("one\ntwo\nnew")
	check(false, a, b)
	b, _ = r.ReadLines(ctx, "draft.md", 3, 3)
	check(false, a, b)
}

func TestUnverifiedEvidenceDiagnostics(t *testing.T) {
	c := coverage{"draft.md": {total: 1, lines: map[int]string{1: "A claim"}}}
	for _, tc := range []struct {
		refs []Citation
		want string
	}{
		{nil, "missing_citation"},
		{[]Citation{{Path: "external.md", Start: 1, End: 1}}, "unavailable_document"},
		{[]Citation{{Path: "draft.md", Start: 1, End: 2}}, "invalid_range"},
		{[]Citation{{Path: "draft.md", Start: 1, End: 1, Quote: "other"}}, "quote_mismatch"},
		{[]Citation{{Path: "draft.md", Start: 1, End: 1}}, ""},
	} {
		if got := c.evidenceIssue(Finding{Source: "rubric", Status: Unverified, Evidence: tc.refs}); got != tc.want {
			t.Errorf("got %q, want %q", got, tc.want)
		}
	}
}
