package demo

import (
	"context"
	a "github.com/Gatumbac/poliharness/internal/academic"
	"strconv"
	"time"
)

type Coursework struct{ start time.Time }

func NewCoursework(now time.Time) Coursework { return Coursework{a.Monday(now)} }
func (c Coursework) ListCourses(ctx context.Context) ([]a.Course, error) {
	return []a.Course{{ID: "research", Name: "Metodología de la Investigación"}, {ID: "programming", Name: "Programación"}, {ID: "information", Name: "Sistemas de Información"}}, ctx.Err()
}
func (c Coursework) ListAssignments(ctx context.Context, course string) ([]a.Assignment, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	date := func(day int) *time.Time {
		t := c.start.AddDate(0, 0, day).Add(23*time.Hour + 59*time.Minute)
		return &t
	}
	var tasks []a.Assignment
	add := func(id, title, text, status string, day int) {
		tasks = append(tasks, a.Assignment{ID: id, CourseID: course, Title: title, Instructions: &text, Due: date(day), Submission: a.Submission{Status: status}})
	}
	switch course {
	case "research":
		add("proposal-01", "Propuesta de investigación", "Formula una pregunta sobre la relación entre el tiempo de viaje a la universidad y la asistencia. Indica el tamaño de la muestra y explica cómo invitarás a los participantes. Incluye un cronograma de recolección y análisis. Contrasta las cifras con sus fuentes originales. Sigue la plantilla del departamento.", "pending", 4)
		add("draft", "Borrador", "Entrega el primer borrador.", "submitted", 0)
		tasks[1].Submission = a.Submission{Status: "submitted", Late: true, Attempt: 1}
	case "programming":
		add("inventory-01", "Gestor de inventario", "Rechaza cantidades negativas. Guarda el inventario y recupera los registros al iniciar una nueva sesión. Documenta la instalación en el README. Comprueba que las pruebas automatizadas se ejecutan con éxito. Sigue los requisitos del apéndice.", "pending", -1)
		tasks[0].Submission.Missing = true
		add("draft", "Borrador", "Corrige el diseño inicial.", "resubmit", 2)
		add("tests", "Pruebas", "Entrega los resultados.", "pending", 8)
	case "information":
		add("analysis", "Análisis de procesos", "Documenta el proceso de matrícula.", "unknown", 9)
		tasks[0].Lock, tasks[0].Due = tasks[0].Due, nil
		add("diagram", "Diagrama", "Representa el flujo de datos.", "excused", 3)
	default:
		return nil, a.ErrNotFound
	}
	return tasks, nil
}
func (c Coursework) GetAssignment(ctx context.Context, course, id string) (a.Assignment, error) {
	tasks, err := c.ListAssignments(ctx, course)
	if err != nil {
		return a.Assignment{}, err
	}
	for _, task := range tasks {
		if task.ID == id {
			return task, nil
		}
	}
	return a.Assignment{}, a.ErrNotFound
}
func (c Coursework) GetRubric(ctx context.Context, course, id string) (a.Rubric, error) {
	if err := ctx.Err(); err != nil {
		return a.Rubric{}, err
	}
	var labels []string
	switch course + "/" + id {
	case "research/proposal-01":
		labels = []string{"Pregunta de investigación", "Muestra y reclutamiento", "Cronograma", "Verificación de estadísticas", "Plantilla departamental"}
	case "programming/inventory-01":
		labels = []string{"Rechazo de cantidades negativas", "Persistencia y recuperación", "Instalación en el README", "Pruebas aprobadas", "Cumplimiento del apéndice"}
	case "information/analysis":
		labels = []string{"Identificación de actores", "Secuencia del proceso"}
	default:
		return a.Rubric{}, a.ErrNotFound
	}
	r := a.Rubric{Graded: course != "research"}
	for i, label := range labels {
		levels := []a.Rating{{ID: "full", Description: "Completo", Points: new(2.5)}}
		if i%2 == 0 {
			levels = append(levels, a.Rating{ID: "partial", Description: "Parcial", Points: new(1.25)})
		}
		levels = append(levels, a.Rating{ID: "none", Points: new(0.0), Description: "Sin evidencia"})
		r.Criteria = append(r.Criteria, a.Criterion{ID: "R" + strconv.Itoa(i+1), Description: label, Points: new(2.5), Ratings: levels})
	}
	return r, nil
}
