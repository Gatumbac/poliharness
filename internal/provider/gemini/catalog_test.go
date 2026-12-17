package gemini

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestList(t *testing.T) {
	for _, status := range []int{200, 302, 401, 403, 429, 503} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("x-goog-api-key") != "synthetic" || r.Method != "GET" {
				t.Error("invalid request")
			}
			if status != 200 {
				w.WriteHeader(status)
				return
			}
			if r.URL.Query().Get("pageToken") == "" {
				fmt.Fprint(w, `{"models":[],"nextPageToken":"two"}`)
				return
			}
			fmt.Fprint(w, `{"models":[{"name":"models/flash","supportedGenerationMethods":["generateContent"]},{"name":"models/embed"}]}`)
		}))
		m, e := (Catalog{s.URL}).List(t.Context(), "synthetic")
		s.Close()
		if status == 200 {
			if e != nil || len(m) != 1 || m[0] != "flash" {
				t.Fatal(e)
			}
		} else if e != Status(status) {
			t.Fatal(e)
		}
	}
}
