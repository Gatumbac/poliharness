package tui

import (
	"charm.land/lipgloss/v2"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestLayouts(t *testing.T) {
	for _, d := range [][2]int{{120, 40}, {100, 30}, {80, 24}, {60, 20}, {40, 16}, {32, 12}} {
		name := fmt.Sprintf("testdata/golden/%dx%d.txt", d[0], d[1])
		got := model{version: "dev", width: d[0], height: d[1]}.View().Content + "\n"
		if os.Getenv("UPDATE_POLI_GOLDEN") == "1" {
			if err := os.WriteFile(name, []byte(got), 0644); err != nil {
				t.Fatal(err)
			}
		}
		want, err := os.ReadFile(name)
		if err != nil || string(want) != got {
			t.Fatalf("%s: %v\n%s", name, err, got)
		}
	}
	for w := 0; w <= 121; w++ {
		for h := 0; h <= 17; h++ {
			s := model{width: w, height: h, version: "dev"}.View().Content
			if lipgloss.Width(s) > w || s != "" && strings.Count(s, "\n")+1 > h || strings.Contains(s, "█") != (w >= 60 && h >= 12) {
				t.Fatal(w, h, s)
			}
		}
	}
}
