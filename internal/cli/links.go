package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/interaction"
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
	source := flags.String("source", "", "")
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
	if flags.Parse(args[1:]) != nil || *source != "" && *source != academic.Demo && *source != academic.ESPOL || flags.NArg() != 0 || cmd != "status" && (course == "" || id == "" || strings.HasPrefix(course, "--") || strings.HasPrefix(id, "--")) {
		fmt.Fprintln(diag, "Revisa los argumentos del comando. Consulta poli --help para ver las opciones.")
		return 2
	}
	if cmd != "unlink" && !deps.allowed(ctx, diag) {
		return 1
	}
	fail := func(e error) int {
		if ctx.Err() != nil {
			fmt.Fprintln(diag, "Operación cancelada.")
			return 130
		}
		if errors.Is(e, academic.ErrExpired) {
			fmt.Fprintln(diag, "La sesión de Aula Virtual Espol expiró. Vuelve a conectarte.")
			return 1
		}
		message := map[error]string{w.ErrConflict: "Cambió la carpeta o el permiso de lectura. Usa --replace para actualizar el vínculo.", w.ErrMissing: "No hay un vínculo para esa tarea en esta carpeta.", academic.ErrNotFound: "No encontramos la tarea. Revisa los identificadores de la materia y la tarea."}[e]
		if message == "" {
			message = "Revisa los permisos y la configuración de los vínculos."
			if cmd == "link" && len(scopes) > 0 {
				message = "No pudimos vincular la tarea. Comprueba que cada ruta exista dentro del proyecto y que tengas permiso para leerla."
			}
		}
		fmt.Fprintln(diag, message)
		return 1
	}
	if ctx.Err() != nil {
		return fail(ctx.Err())
	}
	access, closeSession, err := deps.bindSource(ctx, *source)
	if err != nil {
		if errors.Is(err, errCampusDisabled) {
			return unavailable(diag)
		}
		return campusError(diag, err)
	}
	defer closeSession()
	s, e := deps.Workspace()
	if e != nil {
		return fail(e)
	}
	k := s.Selection("", "")
	if !deps.Identity.Valid(deps.Origin) || k.Source != deps.Identity.Source || k.Account != deps.Identity.Account {
		return fail(w.ErrDenied)
	}
	var src academic.Source
	if cmd != "unlink" {
		zone, e := time.LoadLocation(academic.DefaultZone)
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
		fmt.Fprintf(&b, "Se vinculó la tarea %s.\nMateria: %s\n", clean(task.Title), clean(course))
		writeScopes(&b, scopes, "", false)
	case "unlink":
		if e = s.Unlink(ctx, course, id); e != nil {
			return fail(e)
		}
		fmt.Fprintln(&b, "Se desvinculó la tarea de esta carpeta.")
	case "status":
		list, inherited, e := s.Status(ctx)
		if e != nil {
			return fail(e)
		}
		rows := []association{}
		if len(list) == 0 {
			fmt.Fprintln(&b, "Esta carpeta todavía no tiene tareas vinculadas.")
		} else {
			fmt.Fprintf(&b, "Proyecto: %s\n", clean(list[0].Workspace))
			if inherited {
				fmt.Fprintln(&b, "El vínculo corresponde a una carpeta superior. Poli te pedirá permiso antes de leer sus archivos.")
			}
		}
		if len(list) > 0 {
			fmt.Fprintln(&b, "\nTareas vinculadas")
		}
		for _, l := range list {
			task, err := src.GetAssignment(ctx, l.Course, l.Assignment)
			if ctx.Err() != nil {
				return fail(ctx.Err())
			}
			if errors.Is(err, academic.ErrExpired) {
				return fail(err)
			}
			row := association{Link: l, Available: err == nil}
			title := "No disponible"
			if err == nil {
				row.Title = task.Title
				title = task.Title
			}
			rows = append(rows, row)
			fmt.Fprintf(&b, "\n  %s\n    Materia: %s\n    ID: %s\n", clean(title), clean(l.Course), clean(l.Assignment))
			writeScopes(&b, l.Scopes, "    ", inherited)
		}
		result["links"] = rows
		result["inherited"] = inherited
	}
	if cmd != "status" {
		result["course_id"] = course
		result["assignment_id"] = id
	}
	if access != nil {
		if err := access.Validate(ctx); err != nil {
			return fail(err)
		}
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

func writeScopes(b *strings.Builder, paths []string, indent string, inherited bool) {
	if len(paths) == 0 {
		if !inherited {
			fmt.Fprintf(b, "%sPoli te pedirá permiso antes de leer los archivos.\n", indent)
		}
		return
	}
	heading := "Archivos y carpetas autorizados"
	if inherited {
		heading = "Archivos y carpetas del vínculo"
	}
	fmt.Fprintf(b, "%s%s\n", indent, heading)
	for _, p := range paths {
		fmt.Fprintf(b, "%s  %s\n", indent, clean(p))
	}
}

func (d *Dependencies) bindSource(ctx context.Context, source string) (*interaction.AcademicAccess, func(), error) {
	if source == "" && d.Preferred != nil {
		var err error
		source, err = d.Preferred(ctx)
		if err != nil {
			return nil, nil, err
		}
	}
	if source == "" {
		return nil, func() {}, nil
	}
	if source == academic.Demo {
		if d.Identity.Source != academic.Demo {
			return nil, nil, academic.ErrUnavailable
		}
		return nil, func() {}, nil
	}
	if source == academic.ESPOL && d.Campus == nil {
		return nil, nil, errCampusDisabled
	}
	if source != academic.ESPOL || d.AccountWorkspace == nil {
		return nil, nil, academic.ErrUnavailable
	}
	session, err := d.Campus()
	if err != nil {
		return nil, nil, err
	}
	if err = session.Restore(ctx); err != nil {
		session.Close()
		return nil, nil, err
	}
	access, err := session.Access()
	if err != nil {
		session.Close()
		return nil, nil, err
	}
	d.Identity = access.Identity
	d.Origin = academic.ESPOLOrigin
	d.Source = func(time.Time) academic.Source { return access.Source }
	d.Workspace = func() (*w.Service, error) { return d.AccountWorkspace(access.Identity) }
	return &access, session.Close, nil
}
