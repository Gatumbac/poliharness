package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestCommands(t *testing.T) {
	for _, tc := range []struct {
		args string
		want string
		code int
	}{{"", "Bienvenido", 0}, {"-h", "Uso", 0}, {"--help", "Uso", 0}, {"version", "poli dev", 0}, {"bad", "", 2}, {"version extra", "", 2}} {
		var out, diag bytes.Buffer
		if Run(t.Context(), strings.Fields(tc.args), &out, &diag) != tc.code || !strings.Contains(out.String(), tc.want) || (diag.Len() > 0) != (tc.code != 0) || tc.code != 0 && out.Len() != 0 {
			t.Errorf("unexpected output for %q", tc.args)
		}
	}
}
