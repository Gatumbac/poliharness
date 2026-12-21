package academic

import (
	"context"
	"time"
)

type Filter int

const (
	All Filter = iota
	Pending
	Overdue
	Today
	Submitted
	Undated
)

func (a Assignment) Closed(now time.Time) bool { return a.Lock != nil && !now.Before(*a.Lock) }

func (a Assignment) Upcoming(now time.Time) bool {
	return !a.Closed(now) && a.Unlock != nil && now.Before(*a.Unlock)
}

func (f Filter) Matches(a Assignment, now time.Time) bool {
	pending := !a.Closed(now) && (a.Submission.Status == "pending" || a.Submission.Status == "resubmit")
	switch f {
	case All:
		return true
	case Pending:
		return pending
	case Overdue:
		return pending && a.Due != nil && a.Due.Before(now)
	case Today:
		if !pending || a.Due == nil {
			return false
		}
		d := a.Due.In(now.Location())
		return d.Year() == now.Year() && d.YearDay() == now.YearDay()
	case Submitted:
		return a.Submission.Status == "submitted"
	case Undated:
		return a.Due == nil
	}
	return false
}

type Overview struct {
	Coverage       Coverage
	Now            time.Time
	Courses        []Course
	Tasks          []Assignment
	Week           Week
	Pending, Today int
	Next           *Assignment
}

// Overview retains the course list when an assignment query fails.
func (s *Service) Overview(ctx context.Context) (o Overview, err error) {
	o.Now = s.now
	o.Courses, err = s.Courses(ctx)
	if err != nil {
		o.Courses = nil
		return
	}
	r, err := s.tasks(ctx, o.Courses)
	if err != nil && len(r.Coverage.Issues) == 0 {
		return Overview{}, err
	}
	o.Tasks, o.Coverage = r.Tasks, r.Coverage
	if err != nil {
		return
	}
	o.Recalculate(o.Now)
	return
}

// Recalculate updates time-dependent projections without consulting the source.
func (o *Overview) Recalculate(now time.Time) {
	o.Now = now
	o.Today, o.Pending, o.Next = 0, 0, nil
	o.Week = group(o.Tasks, o.Now)
	o.Week.Coverage = o.Coverage
	for i, a := range o.Tasks {
		if Today.Matches(a, o.Now) {
			o.Today++
		}
		if Pending.Matches(a, o.Now) {
			o.Pending++
			if o.Next == nil && a.Due != nil && !a.Due.Before(o.Now) {
				o.Next = &o.Tasks[i]
			}
		}
	}
	return
}
