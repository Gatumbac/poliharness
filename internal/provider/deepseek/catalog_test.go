package deepseek

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestList(t *testing.T) {
	for _, status := range []int{200, 302, 401, 403, 429, 503} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer synthetic" || r.Method != http.MethodGet {
				t.Error("invalid request")
			}
			if status != 200 {
				w.WriteHeader(status)
				return
			}
			fmt.Fprint(w, `{"data":[{"id":"deepseek-reasoner"},{"id":"deepseek-chat"},{"id":"deepseek-chat"},{"id":"synthetic-leak"},{"id":"bad/id"}]}`)
		}))
		m, e := (Catalog{s.URL}).List(t.Context(), "synthetic")
		s.Close()
		if status == 200 {
			want := []string{"deepseek-chat", "deepseek-reasoner"}
			if e != nil || !slices.Equal(m, want) {
				t.Fatalf("got (%v, %v), want %v", m, e, want)
			}
		} else if e != Status(status) {
			t.Fatalf("status=%d got %v", status, e)
		}
	}
}

func TestListRejectsInvalidPayload(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{}`)
	}))
	defer s.Close()
	if _, e := (Catalog{s.URL}).List(t.Context(), "synthetic"); e != ErrCatalog {
		t.Fatalf("got %v, want ErrCatalog", e)
	}
}
