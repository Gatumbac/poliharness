package cli

import (
	"strings"
	"testing"
)

func TestReviewArgs(t *testing.T) {
	for _, a := range []string{"--local --general", "--course a", "--id a", "--model=", "--local --course a --id b", "a b", "--bad"} {
		if new(reviewUI).parse(strings.Fields(a)) == nil {
			t.Fatal(a)
		}
	}
	var u reviewUI
	if u.parse([]string{"--model", "flash", "¿Está listo?"}) != nil || u.model != "flash" || u.question != "¿Está listo?" {
		t.Fatal("question")
	}
}
