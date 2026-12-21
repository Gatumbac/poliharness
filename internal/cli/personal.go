//go:build acceptance

package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/credentials"
	"github.com/Gatumbac/poliharness/internal/interaction"
)

// CampusCheck owns one temporary connection. No configuration is read or saved.
func CampusCheck(ctx context.Context, out io.Writer, read func(bool) (string, error), auth interaction.AcademicAuthenticator) int {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	zone, err := time.LoadLocation(a.DefaultZone)
	if err != nil {
		fmt.Fprintln(out, "No pude cargar la zona horaria de Ecuador.")
		return 1
	}
	session := interaction.NewAcademicSession(new(credentials.AcademicMemoryStore), auth)
	defer session.Close()
	ask := func(prompt string, hidden bool) string {
		if ctx.Err() != nil {
			return ""
		}
		if _, err := fmt.Fprint(out, prompt); err != nil {
			cancel()
			return ""
		}
		v, e := read(hidden)
		fmt.Fprintln(out)
		if e != nil || ctx.Err() != nil {
			cancel()
			return ""
		}
		return v
	}
	approve := func(action string) bool {
		return strings.EqualFold(strings.TrimSpace(ask(action+" [s/N] ", false)), "s")
	}
	fmt.Fprintln(out, "Prueba individual de Aula Virtual Espol\nSolo lectura en https://aulavirtual.espol.edu.ec. Sin IA ni almacenamiento del token.\nUsa una terminal privada. Los datos pueden quedar en el historial de pantalla.\nNunca introduzcas tu contraseña institucional. Ctrl+C cancela la sesión.")
	token := []byte(ask("Token personal (oculto): ", true))
	defer clear(token)
	if len(token) == 0 || !approve("¿Comprobar tu cuenta en Aula Virtual Espol?") {
		return 130
	}
	g, err := session.BeginLogin(ctx, token)
	if err == nil {
		err = session.CommitLogin(ctx, g, false)
	}
	fail := func(e error) int {
		if errors.Is(e, a.ErrExpired) {
			fmt.Fprintln(out, "El token fue rechazado o expiró. Inicia una nueva sesión para volver a intentarlo.")
			return 1
		}
		return campusError(out, e)
	}
	if err != nil {
		return fail(err)
	}
	access, err := session.Access()
	if err != nil {
		return fail(err)
	}
	fmt.Fprintln(out, "Cuenta verificada. El token se usará solo durante esta sesión.")
	service := a.New(access.Source, time.Now().In(zone))
	var courses []a.Course
	var course a.Course
	var tasks []a.Assignment
	choose := func(n int) int {
		v, e := strconv.Atoi(ask("Elige un número o 0 para volver: ", false))
		if e != nil || v < 1 || v > n {
			return -1
		}
		return v - 1
	}
	for ctx.Err() == nil {
		if err := access.Validate(ctx); err != nil {
			return fail(err)
		}
		menu := "1. Mis materias\n2. Estado de la conexión\n3. Desconectar y salir\n"
		if course.ID != "" {
			menu += "4. Actualizar tareas de " + clean(course.Name) + "\n"
		}
		if len(tasks) > 0 {
			menu += "5. Consultar una tarea y su rúbrica\n"
		}
		option := ask(menu+"Elige una opción: ", false)
		switch option {
		case "1":
			if !approve("¿Consultar todas las páginas de tus materias activas como estudiante?") {
				continue
			}
			courses, err = service.Courses(ctx)
			if err != nil {
				return fail(err)
			}
			if len(courses) == 0 {
				fmt.Fprintln(out, "Sin materias activas.")
				continue
			}
			for i, c := range courses {
				fmt.Fprintf(out, "%d. %s\n", i+1, clean(c.Name))
			}
			index := choose(len(courses))
			if index < 0 {
				continue
			}
			if course.ID != "" && course.ID != courses[index].ID {
				fmt.Fprintln(out, "Esta prueba abarca una sola materia. Desconecta para cambiarla.")
				continue
			}
			selected := courses[index]
			if !approveTasks(approve, selected) {
				continue
			}
			course = selected
			fallthrough
		case "4":
			if option == "4" && (course.ID == "" || !approveTasks(approve, course)) {
				continue
			}
			result, e := service.Tasks(ctx, course.ID)
			if e != nil {
				return fail(e)
			}
			tasks = result.Tasks
			fmt.Fprint(out, render(tasks, a.DefaultZone, nil, access.Identity, false, time.Now().In(zone)))
		case "5":
			if len(tasks) == 0 {
				continue
			}
			for i, t := range tasks {
				fmt.Fprintf(out, "%d. %s\n", i+1, clean(t.Title))
			}
			index := choose(len(tasks))
			if index < 0 {
				continue
			}
			task := tasks[index]
			if !approve("¿Consultar instrucciones, fechas, entrega y rúbrica de " + clean(task.Title) + "?") {
				continue
			}
			detail, e := service.Task(ctx, course.ID, task.ID)
			if e != nil {
				return fail(e)
			}
			fmt.Fprint(out, render(detail, a.DefaultZone, nil, access.Identity, false, time.Now().In(zone)))
			if detail.Submission.Attempt > 0 {
				fmt.Fprintf(out, "Intento de entrega: %d\n", detail.Submission.Attempt)
			}
		case "2":
			fmt.Fprintln(out, "Sesión temporal abierta. No se ha vuelto a comprobar el token.")
		case "3":
			if e := session.Logout(ctx); e != nil {
				return fail(e)
			}
			fmt.Fprintln(out, "Sesión local cerrada. El token podría seguir vigente en Aula Virtual Espol.")
			return 0
		case "":
			return 130
		default:
			fmt.Fprintln(out, "Elige una opción del menú.")
		}
	}
	return 130
}

func approveTasks(approve func(string) bool, course a.Course) bool {
	return approve("Consultaré las tareas, fechas y entregas de " + clean(course.Name) + ". Incluye todas las páginas y hasta diez consultas de detalle para aclarar fechas. ¿Continuar?")
}
