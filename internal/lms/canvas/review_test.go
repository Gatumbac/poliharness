package canvas

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/agent"
	"github.com/Gatumbac/poliharness/internal/cli"
	"github.com/Gatumbac/poliharness/internal/config"
	"github.com/Gatumbac/poliharness/internal/credentials"
	"github.com/Gatumbac/poliharness/internal/interaction"
	cc "github.com/Gatumbac/poliharness/internal/provider/chatcompletions"
	"github.com/Gatumbac/poliharness/internal/workspace"
)

func TestCampusReviewCLI(t *testing.T) {
	for _, tc := range []struct {
		name   string
		files  []string
		ranges [][2]int
	}{
		{"Proposal", []string{"proposal.md", "proposal.md", "proposal.md", "proposal.md"}, [][2]int{{1, 3}, {4, 8}, {1, 12}, {9, 12}}},
		{"Inventory", []string{"inventory.go", "inventory.go", "README.md", "inventory_test.go"}, [][2]int{{10, 14}, {15, 23}, {1, 2}, {1, 12}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			t.Setenv("HOME", t.TempDir())
			t.Setenv("XDG_CONFIG_HOME", t.TempDir())
			var calls, findings, criteria []any
			add := func(name, args string) {
				calls = append(calls, map[string]any{"id": fmt.Sprint(len(calls) + 1), "type": "function", "function": map[string]string{"name": name, "arguments": args}})
			}
			add("get_assignment", "{}")
			seen := map[string]bool{}
			for i, status := range []string{"satisfied", "partial", "missing", "unverified", "unknown"} {
				id := fmt.Sprintf("R%d", i+1)
				criteria = append(criteria, map[string]string{"id": id, "description": id})
				evidence := []any{}
				if i < len(tc.files) {
					file := tc.files[i]
					if !seen[file] {
						b, err := os.ReadFile("../../provider/chatcompletions/testdata/review/" + file)
						if err != nil || os.WriteFile(root+"/"+file, b, 0600) != nil {
							t.Fatal("fixture")
						}
						add("read_file", fmt.Sprintf(`{"path":%q}`, file))
						seen[file] = true
					}
					evidence = append(evidence, map[string]any{"path": file, "start_line": tc.ranges[i][0], "end_line": tc.ranges[i][1]})
				}
				findings = append(findings, map[string]any{"criterion": id, "source": "rubric", "status": status, "evidence": evidence, "explanation": "Evidence " + id, "next_step": "Check " + id})
			}
			campus := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.URL.Path {
				case "/api/v1/users/self":
					fmt.Fprint(w, `{"id":987654}`)
				case route:
					fmt.Fprint(w, `[{"id":1,"name":"Course"}]`)
				case assignments("1") + "/2":
					json.NewEncoder(w).Encode(map[string]any{"id": 2, "course_id": 1, "name": tc.name, "description": "Published requirements", "due_at": "2026-12-21T12:00:00Z", "rubric": criteria, "use_rubric_for_grading": false})
				default:
					t.Error("unexpected campus operation")
					w.WriteHeader(404)
				}
			}))
			defer campus.Close()
			ai := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				b, _ := io.ReadAll(r.Body)
				body := string(b)
				for _, marker := range []string{root, "987654", "campus-secret", "course_id", "submission", "assignment_id", `\"course\":`, `\"assignment\":`} {
					if strings.Contains(body, marker) {
						t.Error("private academic data disclosed")
					}
				}
				msg := map[string]any{"role": "assistant"}
				finish := "stop"
				switch {
				case strings.Contains(body, "Previous validated report"):
					msg["content"] = "Follow-up"
				case strings.Contains(body, "Published requirements"):
					if !strings.Contains(body, "due_at") {
						t.Error("missing dates")
					}
					report, _ := json.Marshal(map[string]any{"findings": findings})
					msg["content"] = string(report)
				default:
					msg["tool_calls"] = calls
					finish = "tool_calls"
				}
				json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{"finish_reason": finish, "message": msg}}})
			}))
			defer ai.Close()
			store := new(credentials.AcademicMemoryStore)
			if _, err := store.Save(t.Context(), credentials.AcademicCredential{Source: a.ESPOL, AccountID: "987654", Token: "campus-secret"}); err != nil {
				t.Fatal(err)
			}
			answers := []string{"s", "s", "Explain", "/exit"}
			deps := cli.Dependencies{Now: time.Now, Interactive: func() bool { return true },
				Read: func(bool) (string, error) {
					if len(answers) == 0 {
						return "", io.EOF
					}
					s := answers[0]
					answers = answers[1:]
					return s, nil
				},
				Campus: func() (*interaction.AcademicSession, error) {
					return interaction.NewSyntheticSession(store, tlsAuthenticator(campus)), nil
				},
				AccountWorkspace: func(id a.Identity) (*workspace.Service, error) {
					links, err := config.New(root)
					if err != nil {
						return nil, err
					}
					return workspace.New(links, root, id.Source, id.Account)
				},
				ReviewClient: func(context.Context, string) (agent.Provider, error) {
					return cc.New(cc.Config{Provider: "test", Model: "offline", BaseURL: ai.URL, APIKey: "synthetic", DisableRetries: true})
				}}
			var out, diag strings.Builder
			for _, cmd := range []string{"link", "review --files"} {
				args := strings.Fields(cmd + " --source canvas-espol --course 1 --id 2")
				if cli.Run(t.Context(), args, &out, &diag, deps) != 0 {
					t.Fatal(cmd, diag.String())
				}
			}
			if len(answers) != 0 || !strings.Contains(out.String(), "Follow-up") || strings.Count(out.String(), "Evidence R") != 5 || strings.Count(diag.String(), "¿Autorizar") != 1 || strings.Count(diag.String(), "¿Permitir") != 1 {
				t.Fatal("incomplete campus assessment")
			}
		})
	}
}
