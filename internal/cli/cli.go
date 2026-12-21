package cli

import (
	"context"
	"fmt"
	"github.com/Gatumbac/poliharness/internal/demo"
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
	case "auth":
		return campusAuth(ctx, args, out, diag, deps)
	case "ai":
		if len(args) == 1 {
			if !deps.allowed(ctx, diag) {
				return 1
			}
			if deps.Interactive == nil || !deps.Interactive() {
				return account(ctx, []string{"ai", "status"}, out, diag, deps)
			}
			fmt.Fprintln(diag, "Inteligencia artificial\n1. Consultar estado\n2. Conectar o cambiar proveedor\n3. Cambiar modelo\n4. Desconectar\n5. Volver")
			choice, err := deps.Read(false)
			if err != nil {
				return 130
			}
			switch choice {
			case "1":
				args = []string{"ai", "status"}
			case "2":
				args = []string{"ai", "login"}
			case "3":
				args = []string{"models", "select"}
			case "4":
				args = []string{"ai", "logout"}
			case "5":
				return 0
			default:
				fmt.Fprintln(diag, "Elige una opción del 1 al 5.")
				return 2
			}
		} else if args[1] == "models" {
			args = args[1:]
		}
		return account(ctx, args, out, diag, deps)
	case "models":
		return account(ctx, args, out, diag, deps)
	case "link", "unlink", "status":
		return links(ctx, args, out, diag, deps)
	case "courses", "tasks", "week":
		return coursework(ctx, args, out, diag, deps)
	}
	if len(args) == 1 {
		switch args[0] {
		case "-h", "--help":
			fmt.Fprintln(out, "Uso: poli [comando]\n  review    Revisar un trabajo o conversar con Poli [--help]\n  link      Vincular tarea [--source FUENTE] --course ID --id ID [--scope RUTA] [--replace] [--json]\n  unlink    Desvincular tarea [--source FUENTE] --course ID --id ID [--json]\n  status    Consultar vínculos [--source FUENTE] [--json]\n  courses   Listar materias [--source FUENTE] [--json]\n  tasks     Consultar tareas [--course ID [--id ID]] [--source FUENTE] [--timezone ZONA] [--json]\n  week      Consultar la semana [--source FUENTE] [--timezone ZONA] [--json]\n  version   Mostrar la versión\n  demo      Ver una revisión de ejemplo")
			fmt.Fprintln(out, "  auth --help   Administrar Aula Virtual Espol\n  ai            Administrar inteligencia artificial\n  ai login    Conectar un proveedor de IA\n  ai status   Consultar la credencial [--json]\n  ai logout   Eliminar la clave local\n  ai models        Consultar modelos [--json]\n  ai models select Elegir modelo")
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
	s, e := demo.Open(deps.NewDemo)
	if e != nil {
		fmt.Fprintln(diag, "No se pudo iniciar la demostración.")
		return 1
	}
	fmt.Fprintf(out, "Demostración de PoliHarness\n%s\n\n%s\n%s\n", demo.Notice, demo.Course, demo.Task)
	for _, q := range []string{demo.Review, demo.FollowUp} {
		r, e := s.Ask(ctx, q)
		if ctx.Err() != nil {
			fmt.Fprintln(diag, "Demostración cancelada.")
			return 130
		}
		if e != nil {
			fmt.Fprintln(diag, "No se pudo completar la demostración.")
			return 1
		}
		fmt.Fprintf(out, "\n%s\n%s\n", q, r)
	}
	return 0
}

func (d Dependencies) allowed(ctx context.Context, diag io.Writer) bool {
	if d.Accepted == nil {
		return true
	}
	ok, err := d.Accepted(ctx)
	if err != nil {
		fmt.Fprintln(diag, "No se pudo comprobar la aceptación. Revisa la configuración privada.")
		return false
	}
	if !ok {
		fmt.Fprintln(diag, "Antes de continuar, abre poli o poli --plain para revisar y aceptar los términos de uso y la política de privacidad.")
	}
	return ok
}
