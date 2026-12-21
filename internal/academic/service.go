package academic

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"sync"
	"time"
)

type Course struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Code string `json:"code,omitempty"`
}
type Submission struct {
	// Grading alone does not establish submission. Keep the JSON status unchanged.
	GradedWithoutSubmission bool   `json:"-"`
	Status                  string `json:"status"`
	Attempt                 int    `json:"attempt,omitempty"`
	Late                    bool   `json:"late"`
	Missing                 bool   `json:"missing"`
}

func (s Submission) Unconfirmed() bool { return s.Status == "unknown" && !s.GradedWithoutSubmission }

type Assignment struct {
	ID           string     `json:"id"`
	CourseID     string     `json:"course_id"`
	Title        string     `json:"title"`
	Instructions *string    `json:"instructions,omitempty"`
	Due          *time.Time `json:"due_at"`
	Unlock       *time.Time `json:"unlock_at"`
	Lock         *time.Time `json:"lock_at"`
	Submission   Submission `json:"submission"`
}
type Rating struct {
	LongDescription string   `json:"long_description,omitempty"`
	ID              string   `json:"id"`
	Description     string   `json:"description"`
	Points          *float64 `json:"points"`
}
type Criterion struct {
	LongDescription string   `json:"long_description,omitempty"`
	UseRange        bool     `json:"use_range,omitempty"`
	ID              string   `json:"id"`
	Description     string   `json:"description"`
	Points          *float64 `json:"points"`
	Ratings         []Rating `json:"ratings"`
}
type Rubric struct {
	PointsHidden   bool        `json:"points_hidden,omitempty"`
	FreeForm       bool        `json:"free_form,omitempty"`
	GradingUnknown bool        `json:"grading_unknown,omitempty"`
	Graded         bool        `json:"graded"`
	Criteria       []Criterion `json:"criteria"`
}
type Detail struct {
	Assignment
	Rubric       *Rubric `json:"rubric"`
	RubricStatus string  `json:"rubric_status"`
}
type Week struct {
	Coverage Coverage     `json:"-"`
	Start    time.Time    `json:"start"`
	End      time.Time    `json:"end"`
	Overdue  []Assignment `json:"overdue"`
	ThisWeek []Assignment `json:"this_week"`
	Undated  []Assignment `json:"undated"`
}

var ErrNotFound = errors.New("not found")
var ErrForbidden = errors.New("forbidden")
var ErrAccessInvalid = errors.New("academic access invalidated")
var ErrExpired = errors.New("academic access expired")

type CourseReader interface {
	ListCourses(context.Context) ([]Course, error)
}
type AssignmentReader interface {
	ListAssignments(context.Context, string) ([]Assignment, error)
	GetAssignment(context.Context, string, string) (Assignment, error)
}
type DetailReader interface {
	GetDetail(context.Context, string, string) (Detail, error)
}
type RubricReader interface {
	GetRubric(context.Context, string, string) (Rubric, error)
}

// ConcurrentReader is an optional Source capability for bounded parallel course reads.
type ConcurrentReader interface {
	Concurrency() int
}

type Source interface {
	CourseReader
	AssignmentReader
}
type Service struct {
	source Source
	now    time.Time
}

// WithSource preserves the academic clock while binding a verified reader.
func (s *Service) WithSource(source Source) *Service { return New(source, s.now) }

func New(source Source, now time.Time) *Service { return &Service{source, now} }
func (s *Service) Courses(ctx context.Context) ([]Course, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	courses, err := s.source.ListCourses(ctx)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, err
	}
	if courses == nil {
		courses = []Course{}
	}
	return courses, err
}
func (s *Service) Tasks(ctx context.Context, course string) (TaskResult, error) {
	courses := []Course{{ID: course}}
	if course == "" {
		var err error
		courses, err = s.Courses(ctx)
		if err != nil {
			return TaskResult{}, err
		}
	}
	return s.tasks(ctx, courses)
}
func (s *Service) tasks(ctx context.Context, courses []Course) (TaskResult, error) {
	workers := 1
	if cr, ok := s.source.(ConcurrentReader); ok && cr.Concurrency() > 1 {
		workers = min(cr.Concurrency(), len(courses))
	}
	if workers <= 1 || len(courses) <= 1 {
		return s.tasksSequential(ctx, courses)
	}
	return s.tasksConcurrent(ctx, courses, workers)
}

func (s *Service) tasksSequential(ctx context.Context, courses []Course) (TaskResult, error) {
	coverage := Coverage{Total: len(courses)}
	tasks := []Assignment{}
	allForbidden := true
	for _, c := range courses {
		if ctx.Err() != nil {
			return TaskResult{}, ctx.Err()
		}
		list, err := s.source.ListAssignments(ctx, c.ID)
		if err == nil && slices.ContainsFunc(list, func(v Assignment) bool { return v.CourseID != c.ID }) {
			err = ErrUnavailable
		}
		if ctx.Err() != nil {
			return TaskResult{}, ctx.Err()
		}
		if err != nil {
			if errors.Is(err, ErrAccessInvalid) || errors.Is(err, ErrExpired) || errors.Is(err, context.Canceled) {
				return TaskResult{}, err
			}
			reason := issueReason(err)
			coverage.Issues = append(coverage.Issues, CourseIssue{c.ID, reason})
			allForbidden = allForbidden && reason == "forbidden"
			if len(courses) == 1 && reason == "not_found" {
				return TaskResult{Coverage: coverage}, ErrNotFound
			}
			continue
		}
		coverage.Loaded++
		for _, a := range list {
			tasks = append(tasks, s.local(a))
		}
	}
	return finishTasks(tasks, coverage, allForbidden)
}

func (s *Service) tasksConcurrent(ctx context.Context, courses []Course, workers int) (TaskResult, error) {
	type courseResult struct {
		list []Assignment
		err  error
	}
	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	results := make([]courseResult, len(courses))
	jobs := make(chan int, len(courses))
	for i := range courses {
		jobs <- i
	}
	close(jobs)
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				if runCtx.Err() != nil {
					results[i].err = runCtx.Err()
					continue
				}
				c := courses[i]
				list, err := s.source.ListAssignments(runCtx, c.ID)
				if err == nil && slices.ContainsFunc(list, func(v Assignment) bool { return v.CourseID != c.ID }) {
					err = ErrUnavailable
				}
				if err != nil && (errors.Is(err, ErrAccessInvalid) || errors.Is(err, ErrExpired) || errors.Is(err, context.Canceled)) {
					cancel()
				}
				results[i] = courseResult{list: list, err: err}
			}
		}()
	}
	wg.Wait()
	if ctx.Err() != nil {
		return TaskResult{}, ctx.Err()
	}
	// Prioritize terminal auth errors over sibling cancellations caused by cancel().
	var canceledErr error
	for _, r := range results {
		if r.err == nil {
			continue
		}
		if errors.Is(r.err, ErrAccessInvalid) || errors.Is(r.err, ErrExpired) {
			return TaskResult{}, r.err
		}
		if errors.Is(r.err, context.Canceled) && canceledErr == nil {
			canceledErr = r.err
		}
	}
	if canceledErr != nil {
		return TaskResult{}, canceledErr
	}
	coverage := Coverage{Total: len(courses)}
	tasks := []Assignment{}
	allForbidden := true
	for i, c := range courses {
		r := results[i]
		if r.err != nil {
			reason := issueReason(r.err)
			coverage.Issues = append(coverage.Issues, CourseIssue{c.ID, reason})
			allForbidden = allForbidden && reason == "forbidden"
			continue
		}
		coverage.Loaded++
		for _, a := range r.list {
			tasks = append(tasks, s.local(a))
		}
	}
	return finishTasks(tasks, coverage, allForbidden)
}

func finishTasks(tasks []Assignment, coverage Coverage, allForbidden bool) (TaskResult, error) {
	slices.SortFunc(tasks, func(a, b Assignment) int {
		if a.Due == nil && b.Due != nil {
			return 1
		}
		if b.Due == nil && a.Due != nil {
			return -1
		}
		if a.Due != nil {
			if n := a.Due.Compare(*b.Due); n != 0 {
				return n
			}
		}
		return cmp.Or(cmp.Compare(a.CourseID, b.CourseID), cmp.Compare(a.ID, b.ID))
	})
	if coverage.Total > 0 && coverage.Loaded == 0 {
		err := ErrUnavailable
		if allForbidden {
			err = ErrForbidden
		}
		return TaskResult{Coverage: coverage}, err
	}
	return TaskResult{Tasks: tasks, Coverage: coverage}, nil
}
func (s *Service) local(a Assignment) Assignment {
	for _, p := range []**time.Time{&a.Due, &a.Unlock, &a.Lock} {
		if *p != nil {
			t := (*p).In(s.now.Location())
			*p = &t
		}
	}
	return a
}
func (s *Service) Task(ctx context.Context, course, id string) (Detail, error) {
	if err := ctx.Err(); err != nil {
		return Detail{}, err
	}
	if reader, ok := s.source.(DetailReader); ok {
		d, e := reader.GetDetail(ctx, course, id)
		if ctx.Err() != nil {
			return Detail{}, ctx.Err()
		}
		if e != nil {
			return Detail{}, e
		}
		if d.ID != id || d.CourseID != course {
			return Detail{}, ErrUnavailable
		}
		d.Assignment = s.local(d.Assignment)
		switch d.RubricStatus {
		case "available":
			if d.Rubric == nil || len(d.Rubric.Criteria) == 0 {
				d.Rubric = nil
				d.RubricStatus = "unavailable"
			}
		case "unsupported", "absent", "forbidden", "unavailable":
			d.Rubric = nil
		default:
			d.Rubric = nil
			d.RubricStatus = "unavailable"
		}
		return d, nil
	}
	a, err := s.source.GetAssignment(ctx, course, id)
	if ctx.Err() != nil {
		return Detail{}, ctx.Err()
	}
	if err != nil {
		return Detail{}, err
	}
	if a.ID != id || a.CourseID != course {
		return Detail{}, ErrUnavailable
	}
	d := Detail{Assignment: s.local(a), RubricStatus: "unsupported"}
	if r, ok := s.source.(RubricReader); ok {
		if ctx.Err() != nil {
			return Detail{}, ctx.Err()
		}
		rubric, e := r.GetRubric(ctx, course, id)
		if ctx.Err() != nil {
			return Detail{}, ctx.Err()
		}
		switch {
		case e == nil:
			d.Rubric = &rubric
			d.RubricStatus = "available"
		case errors.Is(e, ErrNotFound):
			d.RubricStatus = "absent"
		case errors.Is(e, ErrForbidden):
			d.RubricStatus = "forbidden"
		case errors.Is(e, ErrAccessInvalid) || errors.Is(e, ErrExpired) || errors.Is(e, context.Canceled) || errors.Is(e, context.DeadlineExceeded):
			return Detail{}, e
		default:
			d.RubricStatus = "unavailable"
		}
	}
	if ctx.Err() != nil {
		return Detail{}, ctx.Err()
	}
	return d, nil
}
func Monday(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location()).AddDate(0, 0, -(int(t.Weekday())+6)%7)
}
func (s *Service) Week(ctx context.Context) (Week, error) {
	tasks, err := s.Tasks(ctx, "")
	if err != nil {
		return Week{}, err
	}
	w := group(tasks.Tasks, s.now)
	w.Coverage = tasks.Coverage
	return w, nil
}
func group(tasks []Assignment, now time.Time) Week {
	start := Monday(now)
	w := Week{Start: start, End: start.AddDate(0, 0, 7), Overdue: []Assignment{}, ThisWeek: []Assignment{}, Undated: []Assignment{}}
	for _, a := range tasks {
		switch {
		case a.Due == nil:
			w.Undated = append(w.Undated, a)
		case Overdue.Matches(a, now):
			w.Overdue = append(w.Overdue, a)
		case !a.Due.Before(start) && a.Due.Before(w.End):
			w.ThisWeek = append(w.ThisWeek, a)
		}
	}
	return w
}
