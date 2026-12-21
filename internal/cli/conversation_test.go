package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/agent"
	"github.com/Gatumbac/poliharness/internal/config"
	"github.com/Gatumbac/poliharness/internal/demo"
	cc "github.com/Gatumbac/poliharness/internal/provider/chatcompletions"
	"github.com/Gatumbac/poliharness/internal/workspace"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestInteractiveReview(t *testing.T) {
	root := t.TempDir()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	path := filepath.Join(root, "draft.md")
	write := func(v string) {
		if e := os.WriteFile(path, []byte(v), 0600); e != nil {
			t.Fatal(e)
		}
	}
	write("initial text")
	var count atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		body := string(b)
		if strings.Contains(body, root) || strings.Contains(body, "synthetic-key") {
			t.Error("private content")
		}
		n := count.Add(1)
		switch n {
		case 1, 4:
			if n == 4 && (strings.Contains(body, "Revisa los cambios") || strings.Contains(body, "initial text")) {
				t.Error("full reassessment inherited a question or stale evidence")
			}
			io.WriteString(w, `{"choices":[{"finish_reason":"tool_calls","message":{"role":"assistant","content":null,"tool_calls":[{"type":"function","id":"a","function":{"name":"read_file","arguments":"{\"path\":\"draft.md\"}"}}]}}]}`)
			return
		case 2, 5:
			want := "initial text"
			if n == 5 {
				want = "changed text"
			}
			if !strings.Contains(body, want) {
				t.Error("stale draft")
			}
			result := `{"findings":[{"criterion":"scope","source":"user","passage":"intro","status":"satisfied","explanation":"Incluye el objetivo.","evidence":[{"path":"draft.md","start_line":1,"end_line":1}],"next_step":"Conserva el objetivo."}]}`
			if n == 5 {
				result = "```json\n" + result + "\n```"
			}
			json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"finish_reason": "stop", "message": map[string]string{"role": "assistant", "content": result}}}})
			return
		case 3:
			if strings.Count(body, "Conserva el objetivo.") != 1 {
				t.Error("missing report")
			}
		case 7, 9:
			io.WriteString(w, `{"choices":[{"finish_reason":"tool_calls","message":{"role":"assistant","content":null,"tool_calls":[{"type":"function","id":"task","function":{"name":"get_assignment","arguments":"{}"}}]}}]}`)
			return
		case 8, 10:
			if !strings.Contains(body, "rubric_status") {
				t.Error("missing assignment")
			}
			result := `{"findings":[{"criterion":"R1","source":"rubric","status":"unknown","explanation":"Falta evidencia.","next_step":"Comparte el documento.","evidence":[]}]}`
			json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"finish_reason": "stop", "message": map[string]string{"role": "assistant", "content": result}}}})
			return
		case 6:
			w.WriteHeader(429)
			io.WriteString(w, "private-body")
			return
		default:
			t.Error("extra generation")
		}
		io.WriteString(w, `{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"respuesta"}}]}`)
	}))
	defer srv.Close()
	var out, diag bytes.Buffer
	d := Dependencies{Interactive: func() bool { return true }, Now: time.Now, Identity: academic.DemoIdentity(), Source: func(now time.Time) academic.Source { return demo.NewCoursework(now) },
		Workspace: func() (*workspace.Service, error) {
			store, e := config.New(root)
			if e != nil {
				return nil, e
			}
			return workspace.New(store, root, "demo", "demo")
		},
		ReviewClient: func(_ context.Context, m string) (agent.Provider, error) {
			return cc.New(cc.Config{Provider: "gemini", APIKey: "synthetic-key", Model: m, BaseURL: srv.URL, DisableRetries: true})
		}}
	run := func(mode string, code int, answers ...string) {
		t.Helper()
		out.Reset()
		diag.Reset()
		d.Read = func(bool) (string, error) {
			if len(answers) == 0 {
				t.Fatal("unexpected prompt")
			}
			v := answers[0]
			answers = answers[1:]
			if v == "Revisa los cambios." {
				write("changed text")
			}
			return v, nil
		}
		got := Run(t.Context(), []string{"review", mode, "--model", "flash", "question"}, &out, &diag, d)
		if got != code || len(answers) != 0 {
			t.Fatalf("exit %d, remaining %d calls %d", got, len(answers), count.Load())
		}
		for _, secret := range []string{root, "synthetic-key", "private-body", "initial text", "changed text"} {
			if strings.Contains(out.String()+diag.String(), secret) {
				t.Fatal("leak")
			}
		}
	}
	run("--general", 1, "n")
	run("--local", 0, "intro", "s", "/status", "/help", "¿Por dónde empiezo?", "Revisa los cambios.", "/exit")
	if count.Load() != 5 || strings.Count(diag.String(), "Archivo leído") != 2 || !strings.Contains(out.String(), "respuesta") {
		t.Fatal("missing conversation")
	}
	run("--general", 1, "s")
	if !strings.Contains(diag.String(), "cuota") {
		t.Fatal("quota")
	}

	for _, item := range [][3]string{{"research", "proposal-01", "Pregunta de investigación"}, {"programming", "inventory-01", "Rechazo de cantidades negativas"}} {
		out.Reset()
		diag.Reset()
		inputs := []string{"2", "/exit"}
		d.Read = func(bool) (string, error) {
			if len(inputs) == 0 {
				t.Fatal("extra approval")
			}
			v := inputs[0]
			inputs = inputs[1:]
			return v, nil
		}
		code := Run(t.Context(), []string{"review", "--files", "--course", item[0], "--id", item[1], "--model", "flash"}, &out, &diag, d)
		if code != 0 || !strings.Contains(out.String(), item[2]) || strings.Count(diag.String(), "¿Autorizar") != 1 {
			t.Fatal("academic review", code, diag.String())
		}
	}
}

func TestReviewDevelopmentDiagnostics(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, `{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"{\"private-marker\":true}"}}]}`)
	}))
	defer srv.Close()
	var stage, reason string
	inputs := []string{"intro", "s"}
	d := Dependencies{
		Interactive: func() bool { return true },
		Now:         time.Now,
		Identity:    academic.DemoIdentity(), Source: func(now time.Time) academic.Source { return demo.NewCoursework(now) },
		Workspace: func() (*workspace.Service, error) {
			root := t.TempDir()
			store, err := config.New(root)
			if err != nil {
				return nil, err
			}
			return workspace.New(store, root, "demo", "demo")
		},
		ReviewClient: func(context.Context, string) (agent.Provider, error) {
			return cc.New(cc.Config{BaseURL: srv.URL, APIKey: "synthetic-key", Model: "flash", DisableRetries: true})
		},
		ReviewFailure: func(s, r string) { stage, reason = s, r },
		Read: func(bool) (string, error) {
			if len(inputs) == 0 {
				return "", io.EOF
			}
			v := inputs[0]
			inputs = inputs[1:]
			return v, nil
		},
	}
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	var output bytes.Buffer
	code := Run(t.Context(), []string{"review", "--local"}, &output, &output, d)
	if code != 1 || stage != "assessment" || reason != "envelope_unknown_field" {
		t.Fatal("missing development diagnostic")
	}
	if !strings.Contains(output.String(), "No pude validar el informe") || strings.Contains(output.String(), "private-marker") || strings.Contains(output.String(), reason) {
		t.Fatal("unsafe terminal diagnostic")
	}
}
