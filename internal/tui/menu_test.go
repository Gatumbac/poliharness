package tui

import "testing"

func TestGuides(t *testing.T) {
	var n navigation
	if guide(welcome).choices[1] != explore {
		t.Fatal("demo unreachable")
	}
	n.focus = 2
	n.visit(local)
	n.focus = 1
	n.visit(commands)
	n.visit(previous)
	if n.screen != local || n.focus != 1 {
		t.Fatal(n)
	}
	n.visit(setup)
	n.visit(local)
	n.visit(previous)
	if n.screen != welcome || n.focus != 2 {
		t.Fatal(n)
	}
}
