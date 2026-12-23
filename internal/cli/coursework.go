package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"github.com/Gatumbac/poliharness/internal/interaction"
	"github.com/Gatumbac/poliharness/internal/provider"
	"io"
	"strings"
	"time"
	"unicode"

	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/agent"
	"github.com/Gatumbac/poliharness/internal/workspace"
)

type Dependencies struct {
	OpenCampusSettings func()
	Accepted           func(context.Context) (bool, error)
	LocalWorkspace     func() (*workspace.Service, error)
	AccountWorkspace   func(a.Identity) (*workspace.Service, error)
	Campus             func() (*interaction.AcademicSession, error)
	Preferred          func(context.Context) (string, error)
	SelectCampus       func(context.Context, bool) error
	Identity           a.Identity
	Origin             string
	Version            string
	Interactive        func() bool
	ReviewFailure      func(stage, reason string) // Optional diagnostics for development tests.
	ReviewClient       func(context.Context, string) (agent.Provider, error)
	Provider           func() (*provider.Service, error)
	Read               func(bool) (string, error)
	Workspace          func() (*workspace.Service, error)
	NewDemo            func() (*agent.Agent, error)
	Source             func(time.Time) a.Source
	Now                func() time.Time
}

func coursework(ctx context.Context, args []string, out, diag io.Writer, deps Dependencies) int {
	cmd := args[0]
	f := flag.NewFlagSet(cmd, flag.ContinueOnError)
	f.SetOutput(io.Discard)
	machine := f.Bool("json", false, "")
	source := f.String("source", "", "")
	var course, id string
	zone := a.DefaultZone
	if cmd != "courses" {
		f.StringVar(&zone, "timezone", zone, "")
	}
	if cmd == "tasks" {
		f.StringVar(&course, "course", "", "")
		f.StringVar(&id, "id", "", "")
	}
	invalid := func() int {
		fmt.Fprintln(diag, "Revisa los argumentos del comando. Consulta poli --help para ver las opciones.")
		return 2
	}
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
	base, err := time.LoadLocation(a.DefaultZone)
	if err != nil {
		fmt.Fprintln(diag, "No se pudo cargar la zona horaria académica.")
		return 1
	}
	if *source != "" && *source != a.Demo && *source != a.ESPOL {
		return invalid()
	}
	if !deps.allowed(ctx, diag) {
		return 1
	}
	if *source == "" && deps.Preferred != nil {
		*source, err = deps.Preferred(ctx)
		if err != nil {
			return campusError(diag, err)
		}
	}
	var validate func(context.Context) error
	if *source == a.ESPOL {
		if deps.Campus == nil {
			return unavailable(diag)
		}
		session, e := deps.Campus()
		if e != nil {
			return campusError(diag, e)
		}
		defer session.Close()
		if e = session.Restore(ctx); e != nil {
			return campusError(diag, e)
		}
		access, e := session.Access()
		if e != nil {
			return campusError(diag, e)
		}
		validate = access.Validate
		deps.Identity, deps.Origin = access.Identity, a.ESPOLOrigin
		deps.Source = func(time.Time) a.Source { return access.Source }
	} else if *source != "" && deps.Identity.Source != *source {
		return invalid()
	}
	if !deps.Identity.Valid(deps.Origin) {
		fmt.Fprintln(diag, "Revisa la conexión académica.")
		return 1
	}
	now := deps.Now()
	s := a.New(deps.Source(now.In(base)), now.In(loc))
	var result any
	key := cmd
	var o a.Overview
	names := map[string]string{}
	switch {
	case cmd == "courses":
		result, err = s.Courses(ctx)
	case course == "":
		o, err = s.Overview(ctx)
		result = o.Tasks
		if cmd == "week" {
			result = o.Week
		}
		if cmd == "week" || o.Coverage.Partial() {
			for _, c := range o.Courses {
				names[c.ID] = c.Name
			}
		}
	case id != "":
		key = "task"
		result, err = s.Task(ctx, course, id)
	default:
		var r a.TaskResult
		r, err = s.Tasks(ctx, course)
		result = r.Tasks
	}
	if ctx.Err() != nil || errors.Is(err, context.Canceled) {
		fmt.Fprintln(diag, "Consulta cancelada.")
		return 130
	}
	if err != nil {
		if deps.Identity.Source == a.ESPOL && !errors.Is(err, a.ErrNotFound) {
			return campusError(diag, err)
		}
		if errors.Is(err, a.ErrExpired) {
			fmt.Fprintln(diag, campusExpiredCLI)
		} else if errors.Is(err, a.ErrForbidden) {
			fmt.Fprintln(diag, "Acceso restringido. Revisa tus permisos en Aula Virtual Espol.")
		} else if errors.Is(err, a.ErrNotFound) {
			fmt.Fprintln(diag, "No encontramos la materia o la tarea. Revisa los identificadores.")
		} else {
			fmt.Fprintln(diag, "No pudimos consultar la información. Inténtalo de nuevo.")
		}
		return 1
	}
	var payload bytes.Buffer
	if *machine {
		data := map[string]any{"source": deps.Identity.Source, key: result}
		if o.Coverage.Partial() {
			data["status"] = "partial"
			data["coverage"] = o.Coverage
		}
		if cmd != "courses" {
			data["timezone"] = zone
		}
		err = json.NewEncoder(&payload).Encode(data)
	} else {
		_, err = io.WriteString(&payload, render(result, zone, names, deps.Identity, o.Coverage.Partial(), now.In(loc)))
	}
	if err == nil && validate != nil {
		if e := validate(ctx); e != nil {
			return campusError(diag, e)
		}
	}
	if err == nil {
		_, err = payload.WriteTo(out)
	}
	if err != nil {
		fmt.Fprintln(diag, "No se pudo escribir el resultado.")
		return 1
	}
	if o.Coverage.Partial() {
		fmt.Fprintln(diag, interaction.CoverageNotice(o.Coverage))
		for _, issue := range o.Coverage.Issues {
			name := names[issue.CourseID]
			if name == "" {
				name = issue.CourseID
			}
			fmt.Fprintf(diag, "%s: %s.\n", clean(name), interaction.CourseReason(issue.Reason))
		}
		return 3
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
func render(result any, zone string, names map[string]string, id a.Identity, partial bool, now time.Time) string {
	var b strings.Builder
	print := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }
	const layout = "02/01/2006 15:04"
	list := func(title string, tasks []a.Assignment) {
		print("\n%s", title)
		if len(tasks) == 0 {
			if partial {
				print("Sin tareas en las materias consultadas.")
			} else {
				print("Sin tareas.")
			}
		}
		for _, t := range tasks {
			due := "Sin fecha de entrega"
			if t.Due != nil {
				due = t.Due.Format(layout)
			}
			status := interaction.AssignmentStatus(t, now)
			course := clean(t.CourseID)
			if name := names[t.CourseID]; name != "" {
				course = fmt.Sprintf("%s (%s)", clean(name), course)
			}
			print("\n  %s", clean(t.Title))
			print("    Materia: %s", course)
			print("    ID: %s", clean(t.ID))
			print("    Estado: %s", status)
			if !t.Submission.GradedWithoutSubmission && t.Submission.Late && t.Submission.Status != "submitted" {
				print("    Se entregó fuera de plazo.")
			}
			if t.Submission.Missing {
				print("    Marcada como faltante.")
			}
			if t.Due == nil {
				print("    %s", due)
			} else {
				print("    Entrega: %s", due)
			}
			if t.Unlock != nil {
				print("    Apertura: %s", t.Unlock.Format(layout))
			}
			if t.Lock != nil {
				print("    Cierre: %s", t.Lock.Format(layout))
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
		print("%s", weekTitle(v.Start, v.End.AddDate(0, 0, -1)))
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
			reason := map[string]string{"unsupported": "La fuente no admite rúbricas.", "absent": "El detalle de la actividad no incluye una rúbrica.", "forbidden": "Acceso a la rúbrica restringido.", "unavailable": "Rúbrica temporalmente no disponible."}
			print("\n%s Solo se muestra el enunciado.", reason[v.RubricStatus])
		} else {
			if v.Rubric.GradingUnknown {
				print("\nRúbrica de la actividad")
			} else if v.Rubric.Graded {
				print("\nRúbrica calificable")
			} else {
				print("\nRúbrica orientativa")
			}
			if note := interaction.RubricNotice(v.Rubric); note != "" {
				print("%s", note)
			}
			for _, c := range v.Rubric.Criteria {
				if c.Points == nil {
					print("  %s  %s", clean(c.ID), clean(c.Description))
				} else {
					print("  %s  %s (%g puntos)", clean(c.ID), clean(c.Description), *c.Points)
				}
				if c.LongDescription != "" {
					print("    %s", clean(c.LongDescription))
				}
				for _, r := range c.Ratings {
					if r.Points == nil {
						print("    %s", clean(r.Description))
					} else {
						print("    %g  %s", *r.Points, clean(r.Description))
					}
					if r.LongDescription != "" {
						print("      %s", clean(r.LongDescription))
					}
				}
			}
		}
	}
	if id.Source == a.Demo {
		print("\nDatos simulados")
	} else {
		print("\n" + id.Label())
	}
	if _, ok := result.([]a.Course); !ok {
		print("Zona horaria: %s", clean(zone))
	}
	return strings.TrimPrefix(b.String(), "\n")
}

func weekTitle(start, end time.Time) string {
	months := []string{"", "enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto", "septiembre", "octubre", "noviembre", "diciembre"}
	first := fmt.Sprint(start.Day())
	if start.Month() != end.Month() {
		first += " de " + months[start.Month()]
	}
	if start.Year() != end.Year() {
		first += fmt.Sprintf(" de %d", start.Year())
	}
	return fmt.Sprintf("Semana del %s al %d de %s de %d", first, end.Day(), months[end.Month()], end.Year())
}
