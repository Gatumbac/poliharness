package tui

import (
	"context"
	"encoding/json"
	"fmt"
	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/agent"
	"github.com/Gatumbac/poliharness/internal/interaction"
	"github.com/Gatumbac/poliharness/internal/provider/chatcompletions"
	"github.com/Gatumbac/poliharness/internal/review"
	"github.com/Gatumbac/poliharness/internal/workspace"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
)

type fixtureLinks []workspace.Link

func (s *fixtureLinks) Load(context.Context) ([]workspace.Link, error) { return *s, nil }
func (s *fixtureLinks) Update(_ context.Context, fn func([]workspace.Link) ([]workspace.Link, error)) error {
	next, err := fn(*s)
	if err == nil {
		*s = next
	}
	return err
}

func reviewPanel() interaction.Coursework {
	d := panelData()
	root := os.Getenv("XDG_CONFIG_HOME") + "/work"
	if _, err := os.Stat(root); err == nil {
		d.Workspace = func() (*workspace.Service, error) {
			w, err := workspace.New(new(fixtureLinks), root, d.Identity.Source, d.Identity.Account)
			if err == nil {
				if _, e := os.Stat(root + "/linked.md"); e == nil {
					err = w.Link(context.Background(), "research", "proposal-01", []string{"linked.md"}, false)
				}
			}
			return w, err
		}
	}
	return d
}

// Drive real tools through the isolated PTY transport. The test owns all files.
func scriptedResponse(req *http.Request) string {
	var input struct {
		Messages []struct{ Role, Content string }
	}
	if json.NewDecoder(req.Body).Decode(&input) != nil || len(input.Messages) == 0 {
		return ""
	}
	last := input.Messages[len(input.Messages)-1]
	msg := map[string]any{"role": "assistant", "content": "Respuesta sintética"}
	finish := "stop"
	if strings.Contains(last.Content, "Evaluate the request") {
		finish = "tool_calls"
		calls := []any{}
		add := func(name, args string) {
			calls = append(calls, map[string]any{"id": fmt.Sprint(len(calls) + 1), "type": "function", "function": map[string]string{"name": name, "arguments": args}})
		}
		add("get_assignment", "{}")
		for _, file := range []string{"proposal.md", "inventory.go", "README.md", "inventory_test.go"} {
			if _, e := os.Stat(os.Getenv("XDG_CONFIG_HOME") + "/work/" + file); e == nil {
				add("read_file", fmt.Sprintf(`{"path":%q}`, file))
			}
		}
		msg["tool_calls"] = calls
		delete(msg, "content")
	} else if last.Role == "tool" {
		msg["content"] = scriptedFindings(strings.Contains(last.Content, "proposal.md"), strings.Contains(last.Content, "Updated") || strings.Contains(fmt.Sprint(input.Messages), "Updated"))
	}
	data, _ := json.Marshal(map[string]any{"choices": []any{map[string]any{"finish_reason": finish, "message": msg}}})
	return string(data)
}
func scriptedFindings(proposal, updated bool) string {
	refs := []review.Citation{{Path: "inventory.go", Start: 10, End: 14}, {Path: "inventory.go", Start: 15, End: 23}, {Path: "README.md", Start: 1, End: 2}, {Path: "inventory_test.go", Start: 1, End: 12}}
	reasons := []string{"Rechazas cantidades negativas.", "Guardas los registros, pero inicias sin datos.", "El README no explica la instalación.", "Hay una prueba sin resultado de ejecución.", "Falta el apéndice."}
	steps := []string{"Conserva la validación.", "Recupera los registros al iniciar.", "Documenta la instalación.", "Comparte el resultado.", "Solicita el apéndice."}
	if proposal {
		refs = []review.Citation{{Path: "proposal.md", Start: 1, End: 3}, {Path: "proposal.md", Start: 4, End: 8}, {Path: "proposal.md", Start: 1, End: 12}, {Path: "proposal.md", Start: 9, End: 12}}
		reasons = []string{"Relacionas el viaje con la asistencia.", "Mencionas 30 estudiantes sin explicar su selección.", "Falta el cronograma.", "La encuesta original no está disponible.", "Se desconoce la versión de la plantilla."}
		steps = []string{"Conserva la pregunta.", "Explica el reclutamiento.", "Añade fechas.", "Comparte la encuesta.", "Consulta la versión con tu docente."}
	}
	statuses := []review.Status{review.Satisfied, review.Partial, review.Missing, review.Unverified, review.Unknown}
	if updated {
		statuses[2] = review.Satisfied
		refs[2].Start = refs[2].End + 1
		refs[2].End++
		reasons[2] = "Corrección comprobada."
		steps[2] = "Conserva el cambio."
	}
	var findings []review.Finding
	for i, status := range statuses {
		f := review.Finding{Criterion: fmt.Sprintf("R%d", i+1), Source: "rubric", Status: status, Explanation: reasons[i], Next: steps[i], Evidence: []review.Citation{}}
		if i < 4 {
			f.Evidence = append(f.Evidence, refs[i])
		}
		findings = append(findings, f)
	}
	b, _ := json.Marshal(map[string]any{"findings": findings})
	return string(b)
}

func TestReviewNavigation(t *testing.T) {
	m := chatModel(t, new(chatProvider))
	defer m.endChat()
	m.snap = m.data.Load(context.Background(), true)
	m.chatLine("/review")
	if m.chat.ask == nil {
		t.Fatal("missing selector")
	}
	m.decide(0)
	if m.chat.intent != "" {
		t.Fatal("retained intent")
	}
	m.chatLine("/review")
	m.decide(1)
	m.chatLine("")
	if !m.chat.manual {
		t.Fatal("empty requirements")
	}
	m.endChat()
	var r review.Report
	if err := json.Unmarshal([]byte(scriptedFindings(true, false)), &r); err != nil {
		t.Fatal(err)
	}
	m.chat.report = &r
	m.chatLine("/report 2")
	chatGolden(t, m, "review-detail")
	m.reportKey("right")
	if m.chat.criterion != 3 {
		t.Fatal("next")
	}
	m.width, m.height = 40, 12
	chatGolden(t, m, "review-small")
	m.reportKey("esc")
	m.reportKey("end")
	if m.chat.scroll == 0 {
		t.Fatal("scroll")
	}
	m.reportKey("esc")
	m.plainTurn("/report 4", io.Discard)
	if !strings.Contains(m.chat.notice, "Sin verificar") || m.chat.live != nil {
		t.Fatal("local report")
	}
	m.chatLine("/new")
	if m.chat.report != nil {
		t.Fatal("stale report")
	}
}

func TestReviewScenarios(t *testing.T) {
	for _, tc := range []struct {
		course, id string
		files      []string
	}{
		{"research", "proposal-01", []string{"proposal.md"}},
		{"programming", "inventory-01", []string{"inventory.go", "README.md", "inventory_test.go"}},
	} {
		t.Run(tc.id, func(t *testing.T) {
			root := t.TempDir()
			t.Setenv("XDG_CONFIG_HOME", root)
			if err := os.Mkdir(root+"/work", 0700); err != nil {
				t.Fatal(err)
			}
			for _, name := range tc.files {
				data, err := os.ReadFile("../provider/chatcompletions/testdata/review/" + name)
				if err != nil || os.WriteFile(root+"/work/"+name, data, 0600) != nil {
					t.Fatal("fixture")
				}
			}
			m := chatModel(t, new(chatProvider))
			defer m.endChat()
			m.data = reviewPanel()
			m.snap = m.data.Load(t.Context(), true)
			m.chatCoordinator = interaction.New(interaction.Dependencies{Workspace: m.data.Workspace, Academic: func() *a.Service { return m.snap.Service }, ReviewClient: func(context.Context, string) (agent.Provider, error) {
				return chatcompletions.New(chatcompletions.Config{Provider: "fake4", BaseURL: "https://example.invalid", HTTPClient: &http.Client{Transport: fakeTransport{}}, APIKey: "sample-token", Model: "alpha"})
			}})
			m.detail.Assignment = a.Assignment{ID: tc.id, CourseID: tc.course}
			m.syncAction(reviewActivity)
			send := func(line string) {
				t.Helper()
				if err := m.plainTurn(line, io.Discard); err != nil {
					t.Fatal(err)
				}
			}
			send("Actividad y carpeta")
			r := m.chat.report
			if r == nil || len(r.Findings) != 5 || r.Estimate != nil || len(r.Rejections) != 0 {
				t.Fatal("invalid assessment", m.chat.notice)
			}
			for i, status := range []review.Status{review.Satisfied, review.Partial, review.Missing, review.Unverified, review.Unknown} {
				f := r.Findings[i]
				if f.Status != status || f.Source != "rubric" || len(f.Evidence) != map[bool]int{true: 1}[i < 4] {
					t.Fatal(i, f.Status)
				}
			}
			m.height = 60
			m.width = 120
			m.chatLine("/report")
			chatGolden(t, m, "review-"+tc.id)
			m.reportKey("esc")
			send("Explica")
			if m.chat.report != r {
				t.Fatal("follow-up lost report")
			}
			send("/review Comprueba la muestra")
			if m.chat.report == nil || !m.chat.report.Targeted || m.chat.report.Estimate != nil {
				t.Fatal("targeted")
			}
			send("/new")
			if m.chat.report != nil {
				t.Fatal("scope leak")
			}
		})
	}
}

func BenchmarkReviewNavigation(b *testing.B) {
	m := chatModel(b, new(chatProvider))
	defer m.endChat()
	var r review.Report
	json.Unmarshal([]byte(scriptedFindings(true, false)), &r)
	m.chat.report = &r
	m.chatLine("/report 1")
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		m.reportKey("right")
		m.chatView()
		m.reportKey("left")
	}
}

func TestReviewRestrictedScopes(t *testing.T) {
	for _, localOnly := range []bool{true, false} {
		t.Run(fmt.Sprint(localOnly), func(t *testing.T) {
			p := new(chatProvider)
			m := chatModel(t, p)
			defer m.endChat()
			send := func(line string) {
				t.Helper()
				if err := m.plainTurn(line, io.Discard); err != nil {
					t.Fatal(err)
				}
			}
			if localOnly {
				p.answer = `{"findings":[{"criterion":"Objetivos","source":"user","passage":"Incluye objetivos","status":"unknown","explanation":"Falta el documento.","next_step":"Comparte el informe.","evidence":[]}]}`
				send("/review")
				send("2")
				send("Incluye objetivos")
			} else {
				p.answer = `{"findings":[{"criterion":"R1","source":"rubric","status":"unknown","explanation":"No tengo el borrador.","next_step":"Incluye tu carpeta.","evidence":[]}]}`
				m.chat.scope = activityRequest(a.Assignment{CourseID: "research", ID: "proposal-01"}, false)
				send("/review")
			}
			if p.calls != 0 || m.chat.ask == nil {
				t.Fatal("approval")
			}
			if localOnly {
				send("Autorizar esta sesión")
				r := m.chat.report
				if r == nil || len(r.Findings) == 0 || r.Findings[0].Status != review.Unknown || r.Estimate != nil || len(r.Rejections) > 0 {
					t.Fatal("invalid limited report", m.chat.notice)
				}
				if p.tools != 3 || r.Findings[0].Source != "user" {
					t.Fatal("local source")
				}
				p.answer = "invalid-marker"
				send("Revisa los cambios")
				if m.chat.report != nil || !strings.Contains(m.chat.notice, "validar") || strings.Contains(m.chatText(), p.answer) {
					t.Fatal("invalid reassessment retained")
				}
				return
			}
			send("Solo actividad")
			if m.chat.report != nil || p.calls != 0 || !strings.Contains(m.chat.notice, "carpeta") || m.chat.live == nil {
				t.Fatalf("expected files-required notice with live session, report=%v calls=%d notice=%q live=%v", m.chat.report, p.calls, m.chat.notice, m.chat.live != nil)
			}
			p.answer = "Explicación de la actividad."
			send("¿Qué pide esta tarea?")
			if p.calls != 1 || p.tools != 1 || m.chat.info.Files || !strings.Contains(m.chatText(), p.answer) {
				t.Fatalf("expected conversational follow-up on same session, calls=%d tools=%d text=%q", p.calls, p.tools, m.chatText())
			}
			send("/review")
			if p.calls != 1 || !strings.Contains(m.chat.notice, "carpeta") || !strings.Contains(m.chatText(), p.answer) {
				t.Fatalf("expected /review notice without clearing history, calls=%d notice=%q", p.calls, m.chat.notice)
			}
		})
	}
}

func TestReportScorePresentation(t *testing.T) {
	m := chatModel(t, new(chatProvider))
	for _, points := range []float64{0, 5} {
		m.chat.report = &review.Report{Estimate: &review.Estimate{Points: points, Maximum: 5}}
		text := m.chat.renderReport(0)
		if !strings.Contains(text, fmt.Sprintf("%.0f/5", points)) || !strings.Contains(text, "docente") {
			t.Fatal("missing estimate")
		}
	}
}

func TestReviewProgress(t *testing.T) {
	step := message{messageReviewStep, "Actividad consultada"}
	events := []message{step, step, {messageActivity, "Reintentando la consulta…"}, {messageError, "Error"}}
	got := (theme{}).transcript(events, 80)
	if !strings.Contains(got, "✓ Actividad consultada (×2)") || strings.Contains(got, "✓ Error") || strings.Contains(got, "✓ Reintentando") {
		t.Fatal(got)
	}
	if strings.Count((theme{}).transcript(events, 0), step.content) != 2 {
		t.Fatal("linear activity lost")
	}
}

func TestLongReviewIndex(t *testing.T) {
	m := chatModel(t, new(chatProvider))
	m.width, m.height = 32, 12
	m.chat.report = &review.Report{}
	m.openReport("/report")
	if strings.Contains(m.View().Content, "ver detalle") {
		t.Fatal("empty index")
	}
	for i := 0; i < 25; i++ {
		m.chat.report.Findings = append(m.chat.report.Findings, review.Finding{Description: "Criterio extenso de investigación", Status: review.Partial, Explanation: "detail only"})
	}
	for i := 1; i < 25; i++ {
		m.reportKey("down")
	}
	if got := m.View().Content; !strings.Contains(got, "› 25.") || strings.Contains(got, "detail only") {
		t.Fatal(got)
	}
}

func TestCriterionReferences(t *testing.T) {
	m := chatModel(t, new(chatProvider))
	m.chat.report = &review.Report{Findings: []review.Finding{{Criterion: "R1", Reference: &review.Citation{Path: "guide.md", Start: 1, End: 2}, Evidence: []review.Citation{{Path: "work.md", Start: 5, End: 7}, {Path: "notes.md", Start: 2, End: 3}}}}}
	m.openReport("/report 1")
	got := m.criterionDetail()
	if strings.Count(got, "líneas") != 3 || strings.Contains(got, "Qué puedes mejorar") {
		t.Fatal(got)
	}
}

func TestReviewSummaryAndDraft(t *testing.T) {
	m := chatModel(t, new(chatProvider))
	c := &m.chat
	c.draft = "Pregunta pendiente"
	c.report = &review.Report{Targeted: true, Findings: []review.Finding{{Criterion: "R1", Status: review.Partial}}, Estimate: &review.Estimate{Points: 1, Maximum: 2}}
	c.reassessing = true
	if got := c.reviewSummary(); !strings.Contains(got, "Reevaluación") || !strings.Contains(got, "específica") {
		t.Fatal(got)
	}
	m.openReport("/report")
	text, _ := m.reportIndex(80)
	if strings.Contains(text, "Puntuación") || strings.Contains(text, "Requisitos evaluados") {
		t.Fatal(text)
	}
	m.reportKey("enter")
	m.reportKey("esc")
	m.reportKey("esc")
	if c.draft != "Pregunta pendiente" || c.browsing || c.live != nil {
		t.Fatal("local report changed conversation")
	}
}
