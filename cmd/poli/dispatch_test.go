package main

import "testing"

func TestDispatch(t *testing.T) {
	for _, in := range []bool{false, true} {
		for _, out := range []bool{false, true} {
			for _, term := range []string{"", "dumb", "xterm"} {
				want := modeCLI
				if in && out {
					want = modePlain
					if term == "xterm" {
						want = modeTUI
					}
				}
				if selectMode(nil, in, out, term) != want || selectMode([]string{"--plain"}, in, out, term) != modePlain {
					t.Fatalf("input=%v output=%v term=%q", in, out, term)
				}
				for _, args := range [][]string{{"--plain", "tasks"}, {"--help"}, {"review"}, {"tasks", "--json"}, {"unknown"}, {"auth", "login"}} {
					if selectMode(args, in, out, term) != modeCLI {
						t.Fatal(args)
					}
				}
			}
		}
	}
}
