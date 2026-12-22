package interaction

import (
	"strings"
	"testing"
)

func TestDisplayFragments(t *testing.T) {
	for _, raw := range []string{"api_key=example", "to\x1bken=example", "Bearer example"} {
		for i := 0; i <= len(raw); i++ {
			var d display
			d.write(raw[:i])
			d.write(raw[i:])
			if d.shown.Len() != 0 {
				t.Fatal("premature output")
			}
			d.write("\r\n你好\n")
			if strings.Contains(d.shown.String(), "example") || !strings.HasSuffix(d.shown.String(), "你好\n") {
				t.Fatal("bad filtering")
			}
		}
	}
	var d display
	d.write(strings.Repeat("x", displayLimit+1))
	if d.shown.String() != tooLong {
		t.Fatal("limit")
	}
}
