package demo

import (
	"strings"
	"testing"
)

func TestSequence(t *testing.T) {
	s, err := Open(New)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Ask(t.Context(), FollowUp); err == nil {
		t.Fatal("early follow-up")
	}
	for _, q := range []string{Review, FollowUp} {
		reply, err := s.Ask(t.Context(), q)
		if err != nil || !strings.Contains(reply, "participantes") {
			t.Fatal(err, reply)
		}
		if _, err = s.Ask(t.Context(), q); err == nil {
			t.Fatal("duplicate")
		}
	}
}
