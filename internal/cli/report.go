package cli

import (
	"fmt"
	"github.com/Gatumbac/poliharness/internal/consent"
	"github.com/Gatumbac/poliharness/internal/review"
	"github.com/Gatumbac/poliharness/internal/workspace"
	"io"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

func (u *reviewUI) summary(w io.Writer, t consent.Target) {
	if u.info.Task != nil {
		fmt.Fprintf(w, "Datos académicos de ejemplo\nMateria: %s\nActividad: %s\n", clean(u.info.Course.Name), clean(u.info.Task.Title))
	}
	fmt.Fprintf(w, "Proveedor: %s\nModelo: %s\nDestino: %s\n", clean(t.Provider), clean(t.Model), clean(t.Endpoint))
}

type permission struct {
	ui              *reviewUI
	target          consent.Target
	root            string
	paths           []string
	asked, accepted bool
	err             error
}

func (p *permission) confirm(root string, paths []string) bool {
	if p.asked {
		return p.accepted && p.root == root && slices.Equal(paths, p.paths)
	}
	p.asked = true
	p.root = root
	p.paths = slices.Clone(paths)
	u := p.ui
	u.summary(u.diag, p.target)
	if u.info.Task != nil {
		fmt.Fprintln(u.diag, "Se incluirán las instrucciones y la rúbrica disponibles.")
	}
	if root != "" {
		fmt.Fprintln(u.diag, "Proyecto:", clean(filepath.Base(root)))
		fmt.Fprintln(u.diag, "Poli podrá leer y compartir archivos nuevos o modificados de este alcance:")
		for _, path := range paths {
			if path == "." {
				path = "Toda la carpeta permitida"
			}
			fmt.Fprintln(u.diag, " ", clean(path))
		}
	} else {
		fmt.Fprintln(u.diag, "Sin acceso a archivos.")
	}
	fmt.Fprintln(u.diag, "Poli enviará la conversación y el contexto disponible al proveedor.\nPueden incluir datos personales. El uso puede consumir cuota o generar cargos.")
	v, e := u.ask("¿Autorizar esta sesión? [s/N] ", false)
	p.err = e
	p.accepted = e == nil && (strings.EqualFold(v, "s") || strings.EqualFold(v, "sí"))
	return p.accepted
}
func (p *permission) approve(scope consent.Scope) bool {
	u := p.ui
	if scope.Target != p.target || string(scope.Mode) != string(u.req.Mode) || scope.Task.Course != u.req.Course || scope.Task.Assignment != u.req.Assignment {
		return false
	}
	return p.confirm(scope.Task.Workspace, scope.Paths)
}
func safeText(s string) string {
	if workspace.Sensitive(s) {
		return "Se omitió contenido que podría incluir credenciales."
	}
	return clean(s)
}
func number(v float64) string {
	return strings.ReplaceAll(strings.TrimRight(strings.TrimRight(strconv.FormatFloat(v, 'f', 2, 64), "0"), "."), ".", ",")
}
func (u *reviewUI) report(r review.Report) {
	w := u.out
	title := "Revisión del proyecto"
	if u.info.Task != nil {
		title = "Revisión de " + safeText(u.info.Task.Title)
	}
	fmt.Fprintln(w, title)
	if v := map[string]string{"absent": "La actividad no tiene rúbrica.", "forbidden": "No hay permiso para consultar la rúbrica.", "unsupported": "La plataforma no ofrece rúbricas.", "unavailable": "No se pudo consultar la rúbrica."}[r.RubricStatus]; v != "" {
		fmt.Fprintln(w, v)
	}
	if len(r.Findings) > 0 {
		fmt.Fprintf(w, "Requisitos cumplidos: %d de %d\n", r.Counts[review.Satisfied], len(r.Findings))
	}
	labels := map[review.Status]string{review.Satisfied: "✓ Cumplido", review.Partial: "◐ Parcial", review.Missing: "✗ Pendiente", review.Unverified: "Sin verificar", review.Unknown: "Sin determinar"}
	render := func(f review.Finding) {
		title := f.Criterion
		if f.Description != "" {
			title = f.Description
		}
		fmt.Fprintf(w, "\n%s: %s\n", labels[f.Status], safeText(title))
		if source := map[string]string{"rubric": "Rúbrica", "assignment": "Instrucciones de la actividad", "user": "Tus instrucciones", "reference": "Documento de referencia"}[f.Source]; source != "" {
			fmt.Fprintln(w, "Fuente:", source)
		}
		fmt.Fprintln(w, safeText(f.Explanation))
		cite := func(c review.Citation) { fmt.Fprintf(w, "  %s, líneas %d a %d\n", safeText(c.Path), c.Start, c.End) }
		if f.Reference != nil {
			cite(*f.Reference)
		}
		for _, c := range f.Evidence {
			cite(c)
		}
		fmt.Fprintln(w, safeText(f.Next))
	}
	for _, f := range r.Findings {
		render(f)
	}
	if len(r.Advice) > 0 {
		fmt.Fprintln(w, "\nRecomendaciones generales")
		for _, f := range r.Advice {
			render(f)
		}
	}
	for _, l := range r.Limitations {
		fmt.Fprintln(w, safeText(l))
	}
	if e := r.Estimate; e != nil {
		fmt.Fprintf(w, "\nPuntuación estimada: %s/%s\nLa calificación definitiva corresponde al docente.\n", number(e.Points), number(e.Maximum))
	} else if r.RubricStatus == "available" {
		fmt.Fprintln(w, "\nPuntuación estimada: No disponible")
	}
}
