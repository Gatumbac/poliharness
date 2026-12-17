package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/Gatumbac/poliharness/internal/academic"
	w "github.com/Gatumbac/poliharness/internal/workspace"
	"io"
	"strings"
	"time"
)

type association struct {
	w.Link
	Title     string `json:"title,omitempty"`
	Available bool   `json:"available"`
}

func links(ctx context.Context, args []string, out, diag io.Writer, deps Dependencies) int {
	cmd := args[0]
	flags := flag.NewFlagSet(cmd, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	machine := flags.Bool("json", false, "")
	var course, id string
	var scopes []string
	var replace bool
	if cmd != "status" {
		flags.StringVar(&course, "course", "", "")
		flags.StringVar(&id, "id", "", "")
	}
	if cmd == "link" {
		flags.BoolVar(&replace, "replace", false, "")
		flags.Func("scope", "", func(v string) error {
			if strings.HasPrefix(v, "--") || v == "" {
				return w.ErrDenied
			}
			scopes = append(scopes, v)
			return nil
		})
	}
	if flags.Parse(args[1:]) != nil || flags.NArg() != 0 || cmd != "status" && (course == "" || id == "" || strings.HasPrefix(course, "--") || strings.HasPrefix(id, "--")) {
		fmt.Fprintln(diag, "Argumentos inválidos. Consulta poli --help.")
		return 2
	}
	fail := func(e error) int {
		if ctx.Err() != nil {
			fmt.Fprintln(diag, "Operación cancelada.")
			return 130
		}
		message := map[error]string{w.ErrConflict: "La carpeta o el alcance cambió. Usa --replace para sustituirlo.", w.ErrMissing: "No hay un vínculo para esa tarea en esta carpeta.", academic.ErrNotFound: "No se encontró la tarea."}[e]
		if message == "" {
			message = "No se pudo gestionar el vínculo. Revisa los permisos, las rutas y la configuración."
		}
		fmt.Fprintln(diag, message)
		return 1
	}
	if ctx.Err() != nil {
		return fail(ctx.Err())
	}
	s, e := deps.Workspace()
	if e != nil {
		return fail(e)
	}
	var src academic.Source
	if cmd != "unlink" {
		zone, e := time.LoadLocation("America/Guayaquil")
		if e != nil {
			return fail(e)
		}
		src = deps.Source(deps.Now().In(zone))
	}
	result := map[string]any{"command": cmd}
	var b strings.Builder
	switch cmd {
	case "link":
		task, e := src.GetAssignment(ctx, course, id)
		if e != nil {
			return fail(e)
		}
		if e = s.Link(ctx, course, id, scopes, replace); e != nil {
			return fail(e)
		}
		fmt.Fprintf(&b, "Tarea vinculada · %s · %s\n", clean(course), clean(task.Title))
		if len(scopes) == 0 {
			fmt.Fprintln(&b, "Alcance de lectura pendiente de confirmación.")
		}
	case "unlink":
		if e = s.Unlink(ctx, course, id); e != nil {
			return fail(e)
		}
		fmt.Fprintln(&b, "Tarea desvinculada.")
	case "status":
		list, inherited, e := s.Status(ctx)
		if e != nil {
			return fail(e)
		}
		rows := []association{}
		if len(list) == 0 {
			fmt.Fprintln(&b, "Sin tareas vinculadas.")
		} else {
			fmt.Fprintf(&b, "Proyecto · %s\n", clean(list[0].Workspace))
			if inherited {
				fmt.Fprintln(&b, "Carpeta superior vinculada. Se requiere confirmación para leer.")
			}
		}
		for _, l := range list {
			task, err := src.GetAssignment(ctx, l.Course, l.Assignment)
			if ctx.Err() != nil {
				return fail(ctx.Err())
			}
			row := association{Link: l, Available: err == nil}
			title := "No disponible"
			if err == nil {
				row.Title = task.Title
				title = task.Title
			}
			rows = append(rows, row)
			scope := "Alcance pendiente de confirmación"
			if len(l.Scopes) > 0 {
				scope = strings.Join(l.Scopes, ", ")
			}
			fmt.Fprintf(&b, "%s · %s · %s\n  %s\n", clean(l.Course), clean(l.Assignment), clean(title), clean(scope))
		}
		result["links"] = rows
		result["inherited"] = inherited
	}
	if cmd != "status" {
		result["course_id"] = course
		result["assignment_id"] = id
	}
	if *machine {
		e = json.NewEncoder(out).Encode(result)
	} else {
		_, e = io.WriteString(out, b.String())
	}
	if e != nil {
		return fail(e)
	}
	return 0
}
