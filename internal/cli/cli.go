package cli

import (
	"context"
	"fmt"
	"io"
)

const DefaultVersion = "dev"

func Run(ctx context.Context, args []string, out, diag io.Writer, deps Dependencies) int {
	if len(args) == 0 {
		fmt.Fprintln(out, "Bienvenido a PoliHarness")
		args = []string{"--help"}
	}
	switch args[0] {
	case "review":
		return runReview(ctx, args[1:], out, diag, deps)
	case "auth", "models":
		return account(ctx, args, out, diag, deps)
	case "link", "unlink", "status":
		return links(ctx, args, out, diag, deps)
	case "courses", "tasks", "week":
		return coursework(ctx, args, out, diag, deps)
	}
	if len(args) == 1 {
		switch args[0] {
		case "-h", "--help":
			fmt.Fprintln(out, "Uso: poli [comando]\n  review    Revisar un trabajo o conversar con Poli [--help]\n  link      Vincular tarea --course ID --id ID [--scope RUTA] [--replace] [--json]\n  unlink    Desvincular tarea --course ID --id ID [--json]\n  status    Consultar vínculos [--json]\n  courses   Listar materias [--json]\n  tasks     Consultar tareas [--course ID [--id ID]] [--timezone ZONA] [--json]\n  week      Consultar la semana [--timezone ZONA] [--json]\n  version   Mostrar la versión\n  demo      Ver una revisión de ejemplo")
			fmt.Fprintln(out, "  auth login    Conectar un proveedor de IA\n  auth status   Consultar la credencial [--json]\n  auth logout   Eliminar la clave local\n  models        Consultar modelos [--json]\n  models select Elegir modelo")
			return 0
		case "demo":
			return runDemo(ctx, out, diag, deps)
		case "version":
			version := deps.Version
			if version == "" {
				version = DefaultVersion
			}
			fmt.Fprintln(out, "poli", version)
			return 0
		}
	}
	fmt.Fprintln(diag, "Revisa los argumentos del comando. Consulta poli --help para ver las opciones.")
	return 2
}

func runDemo(ctx context.Context, out, diag io.Writer, deps Dependencies) int {
	a, e := deps.NewDemo()
	if e != nil {
		fmt.Fprintln(diag, "No se pudo iniciar la demostración.")
		return 1
	}
	s := a.NewSession()
	fmt.Fprintln(out, "Demostración de PoliHarness\nUsamos datos simulados y no nos conectamos a una IA externa.\n\nMetodología de la Investigación\nPropuesta de investigación")
	for _, q := range []string{"¿Qué me falta para completar esta actividad?", "¿Por dónde empiezo?"} {
		r, e := s.Send(ctx, q)
		if ctx.Err() != nil {
			fmt.Fprintln(diag, "Demostración cancelada.")
			return 130
		}
		if e != nil {
			fmt.Fprintln(diag, "No se pudo completar la demostración.")
			return 1
		}
		fmt.Fprintf(out, "\n%s\n%s\n", q, r.Reply)
	}
	return 0
}
