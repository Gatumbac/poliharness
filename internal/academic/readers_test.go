package academic_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	a "github.com/Gatumbac/poliharness/internal/academic"
	at "github.com/Gatumbac/poliharness/internal/academictest"
	"github.com/Gatumbac/poliharness/internal/demo"
)

func TestReaders(t *testing.T) {
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	t.Run("demo", func(t *testing.T) {
		at.RunReaderContract(t, func(*testing.T) a.Source { return demo.NewCoursework(now) }, at.Inventory{"research": {"proposal-01", "draft"}, "programming": {"inventory-01", "draft", "tests"}, "information": {"analysis", "diagram"}})
	})
	t.Run("synthetic", func(t *testing.T) {
		at.RunReaderContract(t, func(*testing.T) a.Source { return at.New(now) }, at.Inventory{"history": {"report"}, "biology": {"report", "notes"}, "statistics": {"revision"}, "literature": {"9007199254740993"}, "communication": {"talk"}, "ethics": {}})
	})
}

func TestServiceContracts(t *testing.T) {
	now := time.Date(2026, 12, 17, 12, 0, 0, 0, time.UTC)
	demoFactory := func(*testing.T) a.Source { return demo.NewCoursework(now) }
	synthetic := func(*testing.T) a.Source { return at.New(now) }
	at.RunServiceContract(t, demoFactory, now, "programming/inventory-01 research/draft programming/draft information/diagram research/proposal-01 programming/tests information/analysis", "programming/inventory-01 programming/draft", "research/draft information/diagram research/proposal-01", "information/analysis")
	at.RunServiceContract(t, synthetic, now, "biology/report statistics/revision communication/talk history/report literature/9007199254740993 biology/notes", "statistics/revision", "biology/report communication/talk history/report literature/9007199254740993", "biology/notes")
	at.RunRubricContract(t, demoFactory, now, "research", "proposal-01", "available")
	at.RunRubricContract(t, synthetic, now, "history", "report", "unsupported")
	for status, e := range map[string]error{"available": nil, "absent": a.ErrNotFound, "forbidden": a.ErrForbidden, "unavailable": a.ErrUnavailable} {
		at.RunRubricContract(t, func(*testing.T) a.Source {
			return at.WithRubric{Source: at.New(now), Read: func(context.Context, string, string) (a.Rubric, error) { return a.Rubric{}, e }}
		}, now, "communication", "talk", status)
	}
}

func TestSyntheticFailures(t *testing.T) {
	now := time.Unix(0, 0)
	for reason, cause := range map[string]error{"not_found": a.ErrNotFound, "forbidden": a.ErrForbidden, "unavailable": a.ErrUnavailable} {
		s := at.New(now)
		s.Fail["biology"] = fmt.Errorf("private: %w", cause)
		o, e := a.New(s, now).Overview(t.Context())
		if e != nil || o.Coverage.Reason("biology") != reason || o.Coverage.Loaded != 5 || o.Week.Coverage.Reason("biology") != reason || len(o.Tasks) != 4 {
			t.Fatal(reason)
		}
	}
	for _, cause := range []error{a.ErrExpired, context.Canceled} {
		for _, op := range []string{"courses", "list", "detail", "rubric"} {
			s := at.New(now)
			wrapped := fmt.Errorf("private: %w", cause)
			var err error
			switch op {
			case "courses", "list":
				if op == "courses" {
					s.CourseError = wrapped
				} else {
					s.Fail["statistics"] = wrapped
				}
				var o a.Overview
				o, err = a.New(s, now).Overview(t.Context())
				if o.Tasks != nil || o.Courses != nil {
					t.Fatal("retained snapshot")
				}
			default:
				if op == "detail" {
					s.DetailError = wrapped
				}
				src := at.WithRubric{Source: s, Read: func(context.Context, string, string) (a.Rubric, error) { return a.Rubric{}, wrapped }}
				_, err = a.New(src, now).Task(t.Context(), "history", "report")
			}
			if !errors.Is(err, cause) {
				t.Fatal(op)
			}
		}
	}
}

func TestEffectiveBoundaries(t *testing.T) {
	loc, e := time.LoadLocation(a.DefaultZone)
	if e != nil {
		t.Fatal(e)
	}
	now := time.Date(2026, 12, 14, 0, 0, 0, 0, loc)
	s := at.New(now)
	s.Courses = s.Courses[:1]
	s.Rows["history"] = nil
	for _, day := range []int{21, 14} {
		end := time.Date(2026, 12, day, 5, 0, 0, 0, time.UTC)
		before := end.Add(-time.Second)
		for _, d := range []time.Time{end, before} {
			s.Rows["history"] = append(s.Rows["history"], a.Assignment{CourseID: "history", ID: d.String(), Due: &d, Lock: &d, Unlock: &d, Submission: a.Submission{Status: "submitted", Late: true, Attempt: 2}})
		}
	}
	o, e := a.New(s, now).Overview(t.Context())
	if e != nil || len(o.Week.ThisWeek) != 2 || !o.Week.ThisWeek[0].Due.Equal(now) || o.Week.ThisWeek[1].Due.Second() != 59 || o.Pending != 0 {
		t.Fatal("calendar boundaries")
	}
	for _, v := range o.Tasks {
		if v.Due.Location() != loc || v.Lock.Location() != loc || v.Unlock.Location() != loc || !v.Submission.Late || v.Submission.Attempt != 2 {
			t.Fatal("lost metadata")
		}
	}
}

type brokenDetail struct {
	a.Source
	row    a.Assignment
	cancel context.CancelFunc
	called bool
}

func (b *brokenDetail) GetAssignment(context.Context, string, string) (a.Assignment, error) {
	b.called = true
	if b.cancel != nil {
		b.cancel()
	}
	return b.row, nil
}
func (b *brokenDetail) GetRubric(context.Context, string, string) (a.Rubric, error) {
	panic("unexpected rubric read")
}
func TestRejectForeignData(t *testing.T) {
	now := time.Unix(0, 0)
	s := at.New(now)
	s.Rows["history"] = append(s.Rows["history"], s.Rows["biology"][0])
	s.Fail["ethics"] = context.DeadlineExceeded
	r, e := a.New(s, now).Tasks(t.Context(), "")
	if e != nil || r.Coverage.Loaded != 4 || r.Coverage.Reason("history") != "unavailable" || r.Coverage.Reason("ethics") != "unavailable" || len(r.Tasks) != 5 {
		t.Fatal("invalid coverage")
	}
	for _, row := range []a.Assignment{{CourseID: "biology", ID: "report"}, {CourseID: "history", ID: "other"}} {
		b := &brokenDetail{Source: s, row: row}
		if _, e := a.New(b, now).Task(t.Context(), "history", "report"); !errors.Is(e, a.ErrUnavailable) {
			t.Fatal("foreign detail")
		}
	}
	for _, early := range []bool{true, false} {
		ctx, cancel := context.WithCancel(t.Context())
		b := &brokenDetail{Source: s, row: s.Rows["history"][0], cancel: cancel}
		if early {
			cancel()
		}
		d, e := a.New(b, now).Task(ctx, "history", "report")
		cancel()
		if !errors.Is(e, context.Canceled) || d.ID != "" || b.called == early {
			t.Fatal("cancellation boundary")
		}
	}
}

type combined struct {
	a.Source
	d a.Detail
}

func (c combined) GetDetail(context.Context, string, string) (a.Detail, error) { return c.d, nil }
func TestCombinedDetail(t *testing.T) {
	c := combined{d: a.Detail{Assignment: a.Assignment{ID: "1", CourseID: "2"}, RubricStatus: "available"}}
	d, e := a.New(c, time.Unix(0, 0)).Task(t.Context(), "2", "1")
	if e != nil || d.RubricStatus != "unavailable" || d.ID != "1" {
		t.Fatal("invalid fallback")
	}
	if _, e = a.New(c, time.Unix(0, 0)).Task(t.Context(), "2", "3"); e != a.ErrUnavailable {
		t.Fatal("foreign detail")
	}
}
