package canvas

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"
)

func TestPages(t *testing.T) {
	c := fixture(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.RawQuery {
		case "per_page=100":
			w.Header().Add("Link", `<?first>; rel="first", <?cursor=a%2Bb,c>; title="x,y"; rel="next last"`)
			fmt.Fprint(w, "[1]")
		case "cursor=a%2Bb,c":
			w.Header().Add("Link", "<?end>; rel=next")
			fmt.Fprint(w, "[]")
		case "end":
			fmt.Fprint(w, "[2]")
		default:
			t.Error("query changed")
		}
	})
	rows, e := c.list(t.Context(), route, nil)
	if e != nil || len(rows) != 2 || string(rows[1]) != "2" {
		t.Fatal("pagination")
	}
}
func TestInvalidNext(t *testing.T) {
	for _, link := range []string{"</api/v1/other>;rel=next", "<https://example.invalid/>;rel=next", "<?per_page=100>;rel=next", "<?x>;rel=next,<?y>;rel=next", "<bad"} {
		c := fixture(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Link", link)
			fmt.Fprint(w, "[1]")
		})
		if rows, e := c.list(t.Context(), route, nil); e == nil || rows != nil {
			t.Fatal("incomplete collection")
		}
	}
}
func FuzzNext(f *testing.F) {
	f.Add("<?cursor=1>;rel=next")
	base, _ := url.Parse("https://example.invalid" + route)
	c := Client{origin: "https://example.invalid"}
	f.Fuzz(func(t *testing.T, line string) {
		u, _ := c.next(base, []string{line})
		if u != nil && (!c.valid(u) || u.Path != route) {
			t.Fatal("unsafe link")
		}
	})
}
