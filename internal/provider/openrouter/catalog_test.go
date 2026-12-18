package openrouter

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestList(t *testing.T) {
	for _, status := range []int{200, 302, 401, 403, 429, 503} {
		modelsCalled := false
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer synthetic" || r.Method != http.MethodGet {
				t.Error("invalid request")
			}
			switch r.URL.Path {
			case "/key":
				if status != 200 {
					w.WriteHeader(status)
					return
				}
				fmt.Fprint(w, `{"data":{"label":"dev"}}`)
			case "/models":
				modelsCalled = true
				fmt.Fprint(w, `{"data":[
					{"id":"openai/gpt-4.1-mini","supported_parameters":["tools","temperature"]},
					{"id":"google/gemini-2.5-flash","supported_parameters":["tools"]},
					{"id":"google/gemini-2.5-flash","supported_parameters":["tools"]},
					{"id":"vendor/no-tools","supported_parameters":["temperature"]},
					{"id":"vendor/synthetic-leak","supported_parameters":["tools"]},
					{"id":"bad-id-no-slash","supported_parameters":["tools"]},
					{"id":"vendor/../escape","supported_parameters":["tools"]}
				]}`)
			default:
				t.Errorf("unexpected path %s", r.URL.Path)
			}
		}))
		m, e := (Catalog{s.URL}).List(t.Context(), "synthetic")
		s.Close()
		if status == 200 {
			want := []string{"google/gemini-2.5-flash", "openai/gpt-4.1-mini"}
			if e != nil || !slices.Equal(m, want) {
				t.Fatalf("got (%v, %v), want %v", m, e, want)
			}
		} else {
			if e != Status(status) {
				t.Fatalf("status=%d got %v", status, e)
			}
			if modelsCalled {
				t.Fatalf("status=%d should stop after /key failure", status)
			}
		}
	}
}

func TestListRejectsInvalidModelsPayload(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/key" {
			fmt.Fprint(w, `{"data":{}}`)
			return
		}
		fmt.Fprint(w, `{}`)
	}))
	defer s.Close()
	if _, e := (Catalog{s.URL}).List(t.Context(), "synthetic"); e != ErrCatalog {
		t.Fatalf("got %v, want ErrCatalog", e)
	}
}
