package review

import (
	"github.com/Gatumbac/poliharness/internal/academic"
	"math"
	"testing"
)

func TestScores(t *testing.T) {
	r := &academic.Rubric{Graded: true}
	d := academic.Detail{Rubric: r, RubricStatus: "available"}
	var out Report
	for _, id := range []string{"a", "b", "c", "d"} {
		r.Criteria = append(r.Criteria, academic.Criterion{ID: id, Points: new(2.5), Ratings: []academic.Rating{{ID: "full", Points: new(2.5)}, {ID: "mid", Points: new(1.25)}, {ID: "none", Points: new(0.0)}}})
		out.Findings = append(out.Findings, Finding{Source: "rubric", Criterion: id, Rating: "full", Status: Satisfied})
	}
	f := &out.Findings[0]
	f.Rating = "mid"
	f.Status = Partial
	if e := estimate(d, out); e == nil || e.Points != 8.75 || e.Maximum != 10 {
		t.Fatal(e)
	}
	invalid := func() {
		t.Helper()
		if estimate(d, out) != nil {
			t.Fatal("unexpected score")
		}
	}
	out.Targeted = true
	invalid()
	out.Targeted = false
	r.Graded = false
	invalid()
	r.Graded = true
	f.Rating = "invented"
	invalid()
	f.Rating = "none"
	invalid()
	for i := range out.Findings {
		out.Findings[i].Rating = "none"
		out.Findings[i].Status = Missing
	}
	if e := estimate(d, out); e == nil || e.Points != 0 {
		t.Fatal("valid zero")
	}
	f.Status = Unverified
	invalid()
	f.Status = Missing
	for _, v := range []float64{-1, 3, math.NaN(), math.Inf(1)} {
		r.Criteria[0].Ratings[2].Points = new(v)
		invalid()
	}
}

func TestQualitativeScales(t *testing.T) {
	for _, change := range []func(*academic.Rubric){
		func(r *academic.Rubric) { r.PointsHidden = true },
		func(r *academic.Rubric) { r.FreeForm = true },
		func(r *academic.Rubric) { r.GradingUnknown = true },
		func(r *academic.Rubric) { r.Criteria[0].UseRange = true },
		func(r *academic.Rubric) { r.Criteria[0].Ratings[1].Points = nil },
	} {
		r := &academic.Rubric{Graded: true, Criteria: []academic.Criterion{{ID: "a", Points: new(2.5), Ratings: []academic.Rating{{ID: "full", Points: new(2.5)}, {ID: "zero", Points: new(0.0)}}}}}
		d := academic.Detail{Rubric: r, RubricStatus: "available"}
		report := Report{Findings: []Finding{{Source: "rubric", Criterion: "a", Rating: "full", Status: Satisfied}}}
		if estimate(d, report) == nil {
			t.Fatal("baseline")
		}
		change(r)
		if estimate(d, report) != nil {
			t.Fatal("invalid numeric estimate")
		}
	}
}
