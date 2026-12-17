package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode"

	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/agent"
	"github.com/Gatumbac/poliharness/internal/workspace"
)

type Dependencies struct {
	Workspace func() (*workspace.Service, error)
	NewDemo   func() (*agent.Agent, error)
	Source    func(time.Time) a.Source
	Now       func() time.Time
}

func coursework(ctx context.Context, args []string, out, diag io.Writer, deps Dependencies) int {
	cmd := args[0]
	f := flag.NewFlagSet(cmd, flag.ContinueOnError)
	f.SetOutput(io.Discard)
	machine := f.Bool("json", false, "")
	var course, id string
	zone := "America/Guayaquil"
	if cmd != "courses" {
		f.StringVar(&zone, "timezone", zone, "")
	}
	if cmd == "tasks" {
		f.StringVar(&course, "course", "", "")
		f.StringVar(&id, "id", "", "")
	}
	invalid := func() int { fmt.Fprintln(diag, "Argumentos inválidos. Consulta poli --help."); return 2 }
	if f.Parse(args[1:]) != nil || f.NArg() != 0 || zone == "" || id != "" && course == "" {
		return invalid()
	}
	empty := false
	f.Visit(func(v *flag.Flag) {
		if v.Value.String() == "" || strings.HasPrefix(v.Value.String(), "--") {
			empty = true
		}
	})
	if empty {
		return invalid()
	}
	loc, err := time.LoadLocation(zone)
	if err != nil {
		return invalid()
	}
	base, err := time.LoadLocation("America/Guayaquil")
	if err != nil {
		fmt.Fprintln(diag, "No se pudo cargar la zona horaria de la demostración.")
		return 1
	}
	now := deps.Now()
	s := a.New(deps.Source(now.In(base)), now.In(loc))
	var result any
	key := cmd
	switch {
	case cmd == "courses":
		result, err = s.Courses(ctx)
	case cmd == "week":
		result, err = s.Week(ctx)
	case id != "":
		key = "task"
		result, err = s.Task(ctx, course, id)
	default:
		result, err = s.Tasks(ctx, course)
	}
	if ctx.Err() != nil {
		fmt.Fprintln(diag, "Consulta cancelada.")
		return 130
	}
	if err != nil {
		if errors.Is(err, a.ErrNotFound) {
			fmt.Fprintln(diag, "No se encontró la materia o tarea.")
		} else {
			fmt.Fprintln(diag, "No se pudo completar la consulta.")
		}
		return 1
	}
	if *machine {
		data := map[string]any{"source": "demo", key: result}
		if cmd != "courses" {
			data["timezone"] = zone
		}
		err = json.NewEncoder(out).Encode(data)
	} else {
		_, err = io.WriteString(out, render(result, zone))
	}
	if err != nil {
		fmt.Fprintln(diag, "No se pudo escribir el resultado.")
		return 1
	}
	return 0
}
func clean(text string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return ' '
		}
		return r
	}, text)
}
func render(result any, zone string) string {
	var b strings.Builder
	print := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }
	print("PoliHarness · Datos simulados")
	if _, ok := result.([]a.Course); !ok {
		print("Zona horaria · %s", clean(zone))
	}
	statuses := map[string]string{"pending": "Pendiente", "submitted": "Entregada", "resubmit": "Reentrega requerida", "excused": "Exonerada", "unknown": "Estado desconocido"}
	const layout = "02/01/2006 15:04"
	list := func(title string, tasks []a.Assignment) {
		print("\n%s", title)
		if len(tasks) == 0 {
			print("Sin tareas.")
		}
		for _, t := range tasks {
			due := "Sin fecha de entrega"
			if t.Due != nil {
				due = t.Due.Format(layout)
			}
			status := statuses[t.Submission.Status]
			if t.Submission.Late {
				status += " · tardía"
			}
			if t.Submission.Missing {
				status += " · faltante"
			}
			print("  %s · %s · %s", clean(t.CourseID), clean(t.ID), clean(t.Title))
			print("    %s · %s", status, due)
			if t.Unlock != nil {
				print("    Apertura · %s", t.Unlock.Format(layout))
			}
			if t.Lock != nil {
				print("    Cierre · %s", t.Lock.Format(layout))
			}
		}
	}
	switch v := result.(type) {
	case []a.Course:
		print("\nMaterias")
		if len(v) == 0 {
			print("Sin materias.")
		}
		for _, c := range v {
			print("  %-14s %s", clean(c.ID), clean(c.Name))
		}
	case []a.Assignment:
		list("Tareas", v)
	case a.Week:
		print("Semana del %s al %s", v.Start.Format("02/01/2006"), v.End.AddDate(0, 0, -1).Format("02/01/2006"))
		list("Vencidas", v.Overdue)
		list("Esta semana", v.ThisWeek)
		list("Sin fecha de entrega", v.Undated)
	case a.Detail:
		list("Tarea", []a.Assignment{v.Assignment})
		print("\nInstrucciones")
		if v.Instructions != nil {
			print("%s", clean(*v.Instructions))
		} else {
			print("No disponibles.")
		}
		if v.Rubric == nil {
			reason := map[string]string{"unsupported": "La fuente no admite rúbricas.", "absent": "La tarea no tiene rúbrica.", "forbidden": "Acceso a la rúbrica restringido.", "unavailable": "Rúbrica temporalmente no disponible."}
			print("\n%s Solo se muestra el enunciado.", reason[v.RubricStatus])
		} else {
			if v.Rubric.Graded {
				print("\nRúbrica calificable")
			} else {
				print("\nRúbrica orientativa")
			}
			for _, c := range v.Rubric.Criteria {
				print("  %s · %s (%g puntos)", clean(c.ID), clean(c.Description), c.Points)
				for _, r := range c.Ratings {
					print("    %g · %s", r.Points, clean(r.Description))
				}
			}
		}
	}
	return b.String()
}
