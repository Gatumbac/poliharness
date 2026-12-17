package demo

import (
	"strings"
	"testing"
)

func TestScript(t *testing.T) {
	a, e := New()
	if e != nil {
		t.Fatal(e)
	}
	s := a.NewSession()
	r, e := s.Send(t.Context(), "review")
	if e != nil || r.Turns != 2 || !strings.Contains(r.Reply, "cronograma") {
		t.Fatal(r, e)
	}
	if r, e = s.Send(t.Context(), "next"); e != nil || r.Reply == "" || s.Stats().Turns != 3 {
		t.Fatal(r, e)
	}
}
