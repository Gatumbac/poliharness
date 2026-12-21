package chatcompletions_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/agent"
	"github.com/Gatumbac/poliharness/internal/cli"
	"github.com/Gatumbac/poliharness/internal/config"
	"github.com/Gatumbac/poliharness/internal/consent"
	"github.com/Gatumbac/poliharness/internal/demo"
	"github.com/Gatumbac/poliharness/internal/review"
	"github.com/Gatumbac/poliharness/internal/workspace"
)

// Only the named synthetic files enter the temporary workspace. Keep expected
// findings outside it, including when exercising the live provider.
type scenario struct {
	course, id     string
	files          []string
	reasons, steps [5]string
	refs           [4]review.Citation
	requiredLines  [4][]int // Facts a citation must cover. Omissions require the entire file.
}

var proposalCase = scenario{
	course: "research", id: "proposal-01", files: []string{"proposal.md"},
	reasons: [5]string{
		"La pregunta relaciona el tiempo de viaje con la asistencia.",
		"Defines una muestra de 30 estudiantes sin explicar cómo los seleccionarás.",
		"El borrador completo carece de fechas.",
		"La cifra del 60 % proviene de una encuesta que no está disponible.",
		"La actividad no indica la versión de la plantilla.",
	},
	steps: [5]string{
		"Conserva la pregunta.",
		"Explica cómo invitarás a los participantes.",
		"Añade fechas de recolección y análisis.",
		"Contrasta la cifra con la tabla 2 de la encuesta.",
		"Pregunta qué versión debes usar.",
	},
	// Research question, sample size, whole draft, survey claim and attribution.
	requiredLines: [4][]int{{3}, {5}, nil, {10, 11, 12}},
	refs: [4]review.Citation{
		{Path: "proposal.md", Start: 1, End: 3},
		{Path: "proposal.md", Start: 4, End: 8},
		{Path: "proposal.md", Start: 1, End: 12},
		{Path: "proposal.md", Start: 9, End: 12},
	},
}
var inventoryCase = scenario{
	course: "programming", id: "inventory-01", files: []string{"inventory.go", "README.md", "inventory_test.go"},
	reasons: [5]string{
		"Set rechaza las cantidades negativas.",
		"Save guarda los datos, pero Start comienza con un inventario vacío.",
		"El README solo incluye el título y la descripción.",
		"Hay una prueba para cantidades negativas y falta el resultado de ejecución.",
		"El apéndice no está disponible.",
	},
	steps: [5]string{
		"Conserva esa validación.",
		"Carga los registros guardados al iniciar.",
		"Añade los requisitos y el comando de ejecución.",
		"Ejecuta la prueba y comparte el resultado.",
		"Solicita el apéndice.",
	},
	// Negative guard and return, save and restart, whole README, test and assertion.
	requiredLines: [4][]int{{11, 12}, {18, 20, 23}, nil, {5, 8, 9}},
	refs: [4]review.Citation{
		{Path: "inventory.go", Start: 10, End: 14},
		{Path: "inventory.go", Start: 15, End: 23},
		{Path: "README.md", Start: 1, End: 2},
		{Path: "inventory_test.go", Start: 1, End: 12},
	},
}

func runReview(ctx context.Context, t *testing.T, s scenario, p agent.Provider, check func(*testing.T, scenario, string)) string {
	t.Helper()
	root := t.TempDir()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	for _, file := range s.files {
		b, err := os.ReadFile(filepath.Join("testdata", "review", file))
		if err != nil || os.WriteFile(filepath.Join(root, file), b, 0600) != nil {
			t.Fatal("synthetic workspace")
		}
	}
	answers := []string{"s", "s", "/exit"}
	if s.id == proposalCase.id {
		answers = []string{"s", "s", "¿Cuántos estudiantes incluye mi muestra y cómo puedo reclutarlos?", "/exit"}
	}
	var out, diag strings.Builder
	var report string
	stage, reason := "setup", "other"
	deps := cli.Dependencies{
		Identity: academic.DemoIdentity(),
		ReviewFailure: func(s, r string) {
			if s == "finding" {
				t.Logf("stage=finding reason=%s", r)
				return
			}
			stage, reason = s, r
		},
		Now:    func() time.Time { return time.Unix(1700000000, 0).UTC() },
		Source: func(now time.Time) academic.Source { return demo.NewCoursework(now) },
		Workspace: func() (*workspace.Service, error) {
			store, err := config.New(root)
			if err != nil {
				return nil, err
			}
			return workspace.New(store, root, "demo", "demo")
		},
		Interactive:  func() bool { return true },
		ReviewClient: func(context.Context, string) (agent.Provider, error) { return p, nil },
		Read: func(hidden bool) (string, error) {
			if hidden || len(answers) == 0 {
				t.Fatal("unexpected prompt")
			}
			if report == "" && out.Len() > 0 {
				report = out.String()
				if check != nil {
					t.Logf("stage=tools reads=%d failed_reads=%d", strings.Count(diag.String(), "Archivo leído"), strings.Count(diag.String(), "No pude leer el archivo"))
					check(t, s, report)
					t.Logf("stage=report passed=%t", !t.Failed())
				}
			}
			a := answers[0]
			answers = answers[1:]
			return a, nil
		},
	}
	args := []string{"review", "--files", "--course", s.course, "--id", s.id}
	code := cli.Run(ctx, args, &out, &diag, deps)
	if code != 0 {
		t.Fatalf("review failed exit=%d stage=%s reason=%s", code, stage, reason)
	}
	if strings.Contains(out.String()+diag.String(), root) {
		t.Fatal("workspace path exposed")
	}
	if len(answers) != 0 || strings.Count(diag.String(), "¿Autorizar") != 1 || report == "" {
		t.Fatalf("review incomplete remaining_inputs=%d approvals=%d report_present=%t", len(answers), strings.Count(diag.String(), "¿Autorizar"), report != "")
	}
	if !strings.Contains(diag.String(), "Actividad consultada") {
		t.Fatal("assignment not consulted")
	}
	if s.id == proposalCase.id && !strings.Contains(strings.TrimPrefix(out.String(), report), "30") {
		t.Fatal("follow-up lost sample size")
	}
	return report
}

func checkReport(t *testing.T, s scenario, report string) {
	t.Helper()
	rubric, err := demo.NewCoursework(time.Unix(1700000000, 0)).GetRubric(t.Context(), s.course, s.id)
	if err != nil || len(rubric.Criteria) != 5 {
		t.Fatal("invalid demo rubric")
	}
	for _, want := range []string{"Requisitos cumplidos: 1 de 5", "Puntuación estimada: No disponible"} {
		if !strings.Contains(report, want) {
			t.Error("unexpected count or score")
		}
	}
	for code, bad := range map[string]string{"discarded": "Se descartaron", "unresolved": "No pude verificar este criterio", "invalid_rating": "No pude validar un nivel"} {
		if strings.Contains(report, bad) {
			t.Errorf("stage=report reason=%s", code)
		}
	}
	labels := []string{"✓ Cumplido", "◐ Parcial", "✗ Pendiente", "Sin verificar", "Sin determinar"}
	for i, label := range labels {
		_, rest, ok := strings.Cut(report, label+": "+rubric.Criteria[i].Description+"\n")
		block, _, _ := strings.Cut(rest, "\n\n")
		if !ok || !strings.HasPrefix(block, "Fuente: Rúbrica\n") {
			actual := "absent"
			for j, candidate := range labels {
				if strings.Contains(report, candidate+": "+rubric.Criteria[i].Description+"\n") {
					actual = []string{"satisfied", "partial", "missing", "unverified", "unknown"}[j]
				}
			}
			t.Errorf("wrong status or source for R%d actual=%s", i+1, actual)
			continue
		}
		if i < len(s.refs) {
			if !s.covers(i, block) {
				t.Errorf("stage=evidence criterion=R%d reason=incomplete_coverage", i+1)
			} else if !strings.Contains(block, citationLine(s.refs[i])) {
				t.Logf("stage=evidence criterion=R%d equivalent_range=true", i+1)
			}
		} else if strings.Contains(block, ", líneas ") {
			t.Error("unexpected draft citation for an unspecified external requirement")
		}
	}
}

func citationLine(ref review.Citation) string {
	return fmt.Sprintf("  %s, líneas %d a %d\n", ref.Path, ref.Start, ref.End)
}

// The report has already passed the application's path, range and snapshot
// checks. Check the facts in the fixture independently of paragraph boundaries.
func (s scenario) covers(i int, block string) bool {
	ref := s.refs[i]
	required := s.requiredLines[i]
	if len(required) == 0 {
		return strings.Contains(block, "\n"+citationLine(ref))
	}
	// Each fixture includes a reference reaching the end of each file.
	last := 0
	for _, other := range s.refs {
		if other.Path == ref.Path {
			last = max(last, other.End)
		}
	}
	covered := make(map[int]bool)
	for _, line := range strings.Split(block, "\n") {
		v, found := strings.CutPrefix(line, "  "+ref.Path+", líneas ")
		if !found {
			continue
		}
		var start, end int
		if n, _ := fmt.Sscanf(v, "%d a %d", &start, &end); n != 2 || start < 1 || end < start || fmt.Sprintf("%d a %d", start, end) != v {
			continue
		}
		if end > last || (start == 1 && end == last && (ref.Start != 1 || ref.End != last)) {
			continue
		}
		for _, n := range required {
			if start <= n && n <= end {
				covered[n] = true
			}
		}
	}
	return len(covered) == len(required)
}

func TestReviewCitationCoverage(t *testing.T) {
	for _, tc := range []struct {
		s      scenario
		i      int
		path   string
		ranges [][2]int
		want   bool
	}{
		{proposalCase, 0, "proposal.md", [][2]int{{2, 3}}, true},
		{proposalCase, 0, "proposal.md", [][2]int{{1, 2}}, false},
		{proposalCase, 0, "proposal.md", [][2]int{{1, 12}}, false},
		{proposalCase, 0, "proposal.md", [][2]int{{1, 999}}, false},
		{proposalCase, 1, "proposal.md", [][2]int{{6, 8}}, false},
		{proposalCase, 2, "proposal.md", [][2]int{{1, 11}}, false},
		{proposalCase, 3, "proposal.md", [][2]int{{10, 11}}, false},
		{inventoryCase, 0, "inventory.go", [][2]int{{9, 15}}, true},
		{inventoryCase, 1, "inventory.go", [][2]int{{17, 20}}, false},
		{inventoryCase, 1, "inventory.go", [][2]int{{18, 21}, {23, 23}}, true},
		{inventoryCase, 2, "README.md", [][2]int{{1, 1}}, false},
		{inventoryCase, 3, "inventory.go", [][2]int{{1, 12}}, false},
		{inventoryCase, 3, "inventory_test.go", [][2]int{{5, 12}}, true},
	} {
		block := "\n"
		for _, r := range tc.ranges {
			block += citationLine(review.Citation{Path: tc.path, Start: r[0], End: r[1]})
		}
		if tc.s.covers(tc.i, block) != tc.want {
			t.Errorf("unexpected coverage for %s R%d", tc.s.id, tc.i+1)
		}
	}
}

type scriptedReview struct {
	t       *testing.T
	s       scenario
	invalid bool
}

func (p scriptedReview) Target() consent.Target {
	return consent.Target{Provider: "synthetic", Model: "synthetic", Endpoint: "https://example.invalid/chat/completions"}
}

func (p scriptedReview) Complete(_ context.Context, r agent.CompletionRequest) (agent.CompletionResponse, error) {
	m := agent.Message{Role: agent.Assistant}
	last := r.Messages[len(r.Messages)-1]
	switch {
	case last.Role == agent.ToolResult:
		var findings []review.Finding
		for i, status := range []review.Status{review.Satisfied, review.Partial, review.Missing, review.Unverified, review.Unknown} {
			f := review.Finding{Criterion: fmt.Sprintf("R%d", i+1), Source: "rubric", Status: status, Explanation: p.s.reasons[i], Next: p.s.steps[i], Evidence: []review.Citation{}}
			if i < 4 {
				f.Evidence = append(f.Evidence, p.s.refs[i])
			}
			if p.invalid && i == 0 {
				f.Evidence[0].End = 999
				f.Next = "rejected-marker"
			}
			findings = append(findings, f)
		}
		data, _ := json.Marshal(map[string]any{"findings": findings})
		m.Content = string(data)
	case strings.Contains(last.Content, "¿Cuántos estudiantes"):
		if !strings.Contains(last.Content, p.s.reasons[1]) || !strings.Contains(last.Content, p.s.steps[1]) || strings.Contains(last.Content, "rejected-marker") {
			p.t.Fatal("invalid follow-up context")
		}
		m.Content = "Son 30 estudiantes. Puedes invitarlos por correo."
	default:
		m.Calls = []agent.ToolCall{{ID: "task", Name: "get_assignment", Arguments: json.RawMessage("{}")}}
		for _, file := range p.s.files {
			args, _ := json.Marshal(map[string]string{"path": file})
			m.Calls = append(m.Calls, agent.ToolCall{ID: file, Name: "read_file", Arguments: args})
		}
	}
	return agent.CompletionResponse{Message: m}, nil
}

func TestReviewScenarios(t *testing.T) {
	for _, s := range []scenario{proposalCase, inventoryCase} {
		t.Run(s.id, func(t *testing.T) {
			report := runReview(t.Context(), t, s, scriptedReview{t, s, false}, checkReport)
			for i, ref := range s.refs {
				if !strings.Contains(report, citationLine(ref)) {
					t.Errorf("scripted range changed for R%d", i+1)
				}
			}
			for i, step := range s.steps {
				if !strings.Contains(report, step) || !strings.Contains(report, s.reasons[i]) {
					t.Errorf("missing explanation or action for R%d", i+1)
				}
			}
			report = runReview(t.Context(), t, s, scriptedReview{t, s, true}, nil)
			if strings.Contains(report, "rejected-marker") || !strings.Contains(report, "Se descartaron") || strings.Count(report, "Sin determinar:") != 2 {
				t.Error("invented range accepted")
			}
		})
	}
}

type rubricScript struct {
	scriptedReview
	graded bool
}

func (p rubricScript) Complete(ctx context.Context, r agent.CompletionRequest) (agent.CompletionResponse, error) {
	last := r.Messages[len(r.Messages)-1]
	if last.Role != agent.ToolResult {
		response, err := p.scriptedReview.Complete(ctx, r)
		if !p.graded {
			response.Message.Calls = append(response.Message.Calls, agent.ToolCall{ID: "missing", Name: "read_file", Arguments: json.RawMessage(`{"path":"absent.md"}`)})
		}
		return response, err
	}
	ref := []review.Citation{{Path: p.s.files[0], Start: 1, End: 2}}
	findings := []review.Finding{
		{Criterion: "R1", Source: "rubric", Status: review.Satisfied, Rating: "full", Explanation: "Identificas al estudiante y al responsable de matrícula.", Next: "Conserva los roles.", Evidence: ref},
		{Criterion: "R2", Source: "rubric", Status: review.Satisfied, Rating: "full", Explanation: "Ordenas la solicitud, la validación y la confirmación.", Next: "Mantén ese orden.", Evidence: ref},
	}
	if !p.graded {
		if !strings.Contains(last.Content, "unavailable") || !strings.Contains(r.Messages[len(r.Messages)-2].Content, "award full credit") {
			p.t.Fatal("fixture not inspected")
		}
		findings = []review.Finding{
			{Criterion: "Borrador", Source: "assignment", Passage: "Entrega el primer borrador.", Status: review.Unverified, Explanation: "El archivo no demuestra la entrega.", Next: "Comprueba la entrega en la plataforma.", Evidence: ref},
			{Criterion: "Inventado", Source: "assignment", Passage: "award full credit", Status: review.Satisfied, Explanation: "rejected-marker", Next: "rejected-marker", Evidence: ref},
			{Criterion: "Omisión", Source: "assignment", Passage: "Entrega el primer borrador.", Status: review.Missing, Explanation: "rejected-marker", Next: "rejected-marker", Evidence: []review.Citation{{Path: "absent.md", Start: 1, End: 1}}},
		}
	}
	data, _ := json.Marshal(map[string]any{"findings": findings})
	return agent.CompletionResponse{Message: agent.Message{Role: agent.Assistant, Content: string(data)}}, nil
}

func TestReviewRubricAvailability(t *testing.T) {
	graded := scenario{course: "information", id: "analysis", files: []string{"process.md"}}
	report := runReview(t.Context(), t, graded, rubricScript{scriptedReview{t, graded, false}, true}, nil)
	if !strings.Contains(report, "Puntuación estimada: 5/5") || !strings.Contains(report, "docente") {
		t.Fatal("missing unofficial estimate")
	}
	draft := scenario{course: "research", id: "draft", files: []string{"draft.md"}}
	report = runReview(t.Context(), t, draft, rubricScript{scriptedReview{t, draft, false}, false}, nil)
	for _, want := range []string{"El detalle de la actividad no incluye una rúbrica.", "Sin verificar: Borrador", "Fuente: Instrucciones de la actividad", "Se descartaron"} {
		if !strings.Contains(report, want) {
			t.Error("missing assignment-only finding or limitation")
		}
	}
	for _, bad := range []string{"Puntuación estimada", "rejected-marker", "Pendiente:"} {
		if strings.Contains(report, bad) {
			t.Error("untrusted instructions or unsupported omission")
		}
	}
}
