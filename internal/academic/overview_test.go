package academic_test

import (
	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/demo"
	"reflect"
	"testing"
	"time"
)

func TestSnapshot(t *testing.T) {
	now := time.Date(2026, 12, 18, 23, 59, 0, 0, time.UTC)
	s := a.New(demo.NewCoursework(now), now)
	o, e := s.Overview(t.Context())
	w, _ := s.Week(t.Context())
	if e != nil || !reflect.DeepEqual(w, o.Week) || len(o.Tasks) != 7 || o.Pending != 4 || o.Today != 1 || o.Next.ID != "proposal-01" || a.Overdue.Matches(*o.Next, now) || !a.Overdue.Matches(*o.Next, now.Add(1)) {
		t.Fatal(o, e)
	}
}
