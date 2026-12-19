package interaction

import (
	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/demo"
	"github.com/Gatumbac/poliharness/internal/workspace"
	"testing"
	"time"
)

func TestTemporarySnapshot(t *testing.T) {
	calls := 0
	c := Coursework{Identity: academic.DemoIdentity(), Now: func() time.Time { calls++; return time.Unix(0, 0) }, Source: func(n time.Time) academic.Source { return demo.NewCoursework(n) }}
	c.Workspace = func() (*workspace.Service, error) { panic("temporary snapshot opened workspace") }
	s := c.Load(t.Context(), true)
	if calls != 1 || len(s.Tasks) != 7 || s.Now.Location().String() != "America/Guayaquil" {
		t.Fatal(calls, s.Now)
	}
}
