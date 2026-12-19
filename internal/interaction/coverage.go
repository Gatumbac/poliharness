package interaction

import (
	"fmt"
	"github.com/Gatumbac/poliharness/internal/academic"
)

func CoverageNotice(c academic.Coverage) string {
	return fmt.Sprintf("Consultamos %d de %d materias. Puede haber más actividades.", c.Loaded, c.Total)
}

func CourseReason(reason string) string {
	switch reason {
	case "forbidden":
		return "Acceso restringido"
	case "not_found":
		return "Materia no encontrada"
	default:
		return "No disponible por ahora"
	}
}
