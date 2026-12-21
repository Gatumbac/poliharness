package tools

import (
	"encoding/json"
	"github.com/Gatumbac/poliharness/internal/academic"
	"strings"
	"testing"
)

func TestAssignmentPages(t *testing.T) {
	text := strings.Repeat("á😀 <& ", 6000)
	c := academic.Criterion{ID: "A", LongDescription: text, Ratings: []academic.Rating{{Description: text}}}
	d := academic.Detail{Assignment: academic.Assignment{Instructions: &text}, Rubric: &academic.Rubric{Criteria: []academic.Criterion{c}}}
	for _, section := range []string{"instructions", "rubric"} {
		var got strings.Builder
		offset, fragment := 0, 0
		for i := 0; i < 100; i++ {
			a := map[string]json.RawMessage{"section": []byte(encodePage(section)), "offset": []byte(encodePage(offset))}
			if fragment > 0 {
				a["fragment"] = []byte(encodePage(fragment))
			}
			out := assignmentPage(pageMap{"instructions": text}, d, a, outputLimit)
			var p struct {
				Instructions string
				Criterion    string `json:"criterion_json"`
				Next         int    `json:"next_offset"`
				Fragment     int    `json:"next_fragment"`
				Partial      bool
			}
			if len(out) > outputLimit || json.Unmarshal([]byte(out), &p) != nil {
				t.Fatal("bad page")
			}
			got.WriteString(p.Instructions + p.Criterion)
			if !p.Partial {
				break
			}
			offset, fragment = p.Next, p.Fragment
		}
		want := text
		if section == "rubric" {
			want = encodePage(c)
		}
		if got.String() != want {
			t.Fatal(section)
		}
	}
	text += "password=synthetic"
	if !strings.Contains(assignmentPage(pageMap{}, d, nil, outputLimit), "restricted") {
		t.Fatal("secret")
	}
}
