package canvas

import (
	"strings"
	"testing"
	"unicode"
)

func TestDescription(t *testing.T) {
	for raw, want := range map[string]string{
		`<h2>Historia</h2><p>A &amp; B</p><ol><li>Uno<li>Dos</ol>`: "Historia\nA & B\n- Uno\n- Dos",
		`<table><tr><td>X<td>Y</table><pre>  a
    b</pre>`: "X    Y\n  a\n    b",
		"<table><tr><th><p>A</p></th><th>B</th></tr><tr><td><div>C</div></td><td><p>D</p></td></tr></table>":                                           "A    B\nC    D",
		`<script>secret</script><p hidden>secret</p><style>secret</style><a href="https://example.invalid/?token=secret">Guía</a><img alt=" fórmula">`: "Guía fórmula",
		"<p>Control\x1b\u202e": "Control",
	} {
		if got, e := description(raw); e != nil || got != want {
			t.Fatalf("%q", got)
		}
	}
	for _, raw := range []string{strings.Repeat("<div>", 130), strings.Repeat("x", 256<<10+1), strings.Repeat(" ", 1<<20+1)} {
		if _, e := description(raw); e == nil {
			t.Fatal("limit")
		}
	}
	for _, v := range []string{"null", `""`, `"<b>Test</b>"`} {
		row, _, e := new(Client).decode([]byte(`{"id":1,"course_id":2,"name":"x","description":`+v+"}"), "2", "1")
		if e != nil || (row.Instructions == nil) != (v == "null") {
			t.Fatal("missing description")
		}
	}
}
func FuzzDescription(f *testing.F) {
	f.Add("<p>Lectura &amp; análisis</p>")
	f.Fuzz(func(t *testing.T, s string) {
		out, _ := description(s)
		if strings.IndexFunc(out, func(r rune) bool { return unicode.IsControl(r) && r != '\n' && r != '\t' }) >= 0 {
			t.Fatal("control")
		}
	})
}
