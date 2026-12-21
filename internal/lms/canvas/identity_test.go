package canvas

import (
	"fmt"
	a "github.com/Gatumbac/poliharness/internal/academic"
	"net/http"
	"testing"
)

func TestCurrentIdentity(t *testing.T) {
	for i, body := range []string{`{"id":"9007199254740993"}`, `{"id":9007199254740993}`, `{}`, `{"id":null}`, `{"id":0}`, `{"id":1.2}`, `{"id":"x"}`} {
		c := fixture(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "GET" || r.URL.RequestURI() != "/api/v1/users/self" {
				t.Error("identity request")
			}
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, body)
		})
		id, err := c.identify(t.Context())
		if i < 2 {
			if err != nil || id.Source != a.ESPOL || id.Account != "9007199254740993" || c.account != id.Account {
				t.Fatal("binding")
			}
		} else if err != a.ErrUnavailable || c.account != "" {
			t.Fatal("invalid identity")
		}
	}
}
