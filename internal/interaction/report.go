package interaction

import (
	"fmt"
	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/review"
	"github.com/Gatumbac/poliharness/internal/workspace"
	"io"
	"strconv"
	"strings"
	"unicode"
)

func ReportText(s string) string {
	if workspace.Sensitive(s) {
		return "Se omitió contenido que podría incluir credenciales."
	}
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return ' '
		}
		return r
	}, s)
}

func number(v float64) string {
	return strings.ReplaceAll(strings.TrimRight(strings.TrimRight(strconv.FormatFloat(v, 'f', 2, 64), "0"), "."), ".", ",")
}

// WriteReport renders consolidated findings. Interactive views expose source details.
func WriteReport(w io.Writer, r review.Report, assignment string, detailed bool) {
	title := "Revisión del proyecto"
	if r.Mode == review.Academic {
		title = "Revisión de " + ReportText(assignment)
	}
	fmt.Fprintln(w, title)
	if detailed && r.Targeted {
		fmt.Fprintln(w, "Revisión específica de tu pregunta.")
	}
	if v := map[string]string{"absent": "El detalle de la actividad no incluye una rúbrica.", "forbidden": "No hay permiso para consultar la rúbrica.", "unsupported": "La plataforma no ofrece rúbricas.", "unavailable": "No se pudo consultar la rúbrica."}[r.RubricStatus]; v != "" {
		fmt.Fprintln(w, v)
	}
	if len(r.Findings) > 0 && !(detailed && r.Targeted) {
		fmt.Fprintf(w, "Requisitos cumplidos: %d de %d\n", r.Counts[review.Satisfied], len(r.Findings))
	}
	for _, f := range r.Findings {
		WriteFinding(w, f, detailed)
	}
	if len(r.Advice) > 0 {
		fmt.Fprintln(w, "\nRecomendaciones generales")
		for _, f := range r.Advice {
			WriteFinding(w, f, detailed)
		}
	}
	for _, l := range r.Limitations {
		fmt.Fprintln(w, ReportText(l))
	}
	if e := r.Estimate; e != nil {
		fmt.Fprintf(w, "\nPuntuación estimada: %s/%s\nLa calificación definitiva corresponde al docente.\n", number(e.Points), number(e.Maximum))
	} else if r.RubricStatus == "available" && !(detailed && r.Targeted) {
		fmt.Fprintln(w, "\nPuntuación estimada: No disponible")
	}
}

// WriteFinding formats a single consolidated criterion without a report summary.
func WriteFinding(w io.Writer, f review.Finding, detailed bool) {
	title := FindingTitle(f)
	fmt.Fprintf(w, "\n%s: %s\n", FindingStatus(f.Status), title)
	if source := FindingSource(f, detailed); source != "" {
		fmt.Fprintln(w, "Fuente:", source)
		if detailed && f.Passage != "" {
			fmt.Fprintln(w, ReportText(f.Passage))
		}
	}
	fmt.Fprintln(w, ReportText(f.Explanation))
	cite := func(c review.Citation) { fmt.Fprintf(w, "  %s, líneas %d a %d\n", ReportText(c.Path), c.Start, c.End) }
	if f.Reference != nil {
		cite(*f.Reference)
	}
	for _, c := range f.Evidence {
		cite(c)
	}
	fmt.Fprintln(w, ReportText(f.Next))
}

func RubricNotice(r *academic.Rubric) string {
	switch {
	case r.PointsHidden:
		return "Las puntuaciones están ocultas. Puedes revisar los criterios sin calcular una nota."
	case r.GradingUnknown:
		return "No se ha confirmado si esta rúbrica se usa para calificar."
	case !r.Graded:
		return ""
	case !r.CanEstimate():
		return "Puedes revisar los criterios, pero esta escala no permite estimar una nota."
	}
	return ""
}

func FindingStatus(status review.Status) string {
	labels := map[review.Status]string{review.Satisfied: "✓ Cumplido", review.Partial: "◐ Parcial", review.Missing: "✗ Pendiente", review.Unverified: "Sin verificar", review.Unknown: "Sin determinar"}

	return labels[status]
}

func FindingTitle(f review.Finding) string {
	title := f.Criterion
	if f.Description != "" {
		title = f.Description
	}
	return ReportText(title)
}

func FindingSource(f review.Finding, detailed bool) string {
	source := map[string]string{"rubric": "Rúbrica", "assignment": "Instrucciones de la actividad", "user": "Tus instrucciones", "reference": "Documento de referencia"}[f.Source]
	if detailed && f.Source == "rubric" {
		source += " " + ReportText(f.Criterion)
	}
	return source
}
