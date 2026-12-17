package review

import "testing"

func TestSources(t *testing.T) {
	r := requirements{manual: "add a timeline"}
	f := Finding{Criterion: "dates", Source: "user", Passage: "timeline"}
	if !r.recognizes(f) {
		t.Fatal("manual")
	}
	f.Source = "assignment"
	if r.recognizes(f) {
		t.Fatal("misattributed")
	}
	r.task.Instructions = &r.manual
	if !r.recognizes(f) {
		t.Fatal("assignment")
	}
	f.Source = "reference"
	f.Reference = &Citation{Path: "guide.md", Quote: f.Passage}
	if r.recognizes(f) {
		t.Fatal("unselected reference")
	}
	r.request.References = []string{"guide.md"}
	if !r.recognizes(f) {
		t.Fatal("reference")
	}
}
