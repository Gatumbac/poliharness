package tui

import "github.com/Gatumbac/poliharness/internal/demo"

type screen uint8

const (
	welcome screen = iota
	setup
	local
	commands
	example
	home
	previous
	follow
	reviewActivity
	resetFilters
)

type choice struct {
	label  string
	target screen
}
type position struct {
	course        string
	category      int
	screen        screen
	focus, scroll int
}
type navigation struct {
	position
	history []position
}

func (n *navigation) visit(target screen) {
	switch target {
	case home:
		*n = navigation{}
	case previous:
		if i := len(n.history) - 1; i >= 0 {
			n.position = n.history[i]
			n.history = n.history[:i]
		}
	default:
		// Setup and local guides link to each other. Collapse cycles.
		for i, p := range n.history {
			if p.screen == target {
				n.position = p
				n.history = n.history[:i]
				return
			}
		}
		if n.screen != target {
			n.history = append(n.history, n.position)
		}
		n.position = position{screen: target}
	}
}

type page struct {
	body    string
	choices []choice
}

var (
	configure = choice{"Configurar Poli", setup}
	explore   = choice{"Explorar la demostración", example}
	skip      = choice{"Continuar sin configurar", local}
	goBack    = choice{"Volver", previous}
	goHome    = choice{"Volver al inicio", home}
)

func guide(s screen) page {
	switch s {
	case setup:
		return page{"Configura tus conexiones\n\nProveedor de IA\nPara conectar tu cuenta, sal de Poli y ejecuta en tu terminal\n\npoli ai login\n\nPlataforma académica\nPor ahora puedes explorar materias y actividades simuladas.\n\nAmbas conexiones son opcionales.", []choice{explore, skip, goBack}}
	case local:
		return page{"Puedes empezar sin conectar ninguna cuenta.\n\nExplora una revisión de ejemplo o consulta los comandos para ver materias y actividades simuladas.", []choice{explore, {"Ver comandos disponibles", commands}, configure}}
	case commands:
		return page{"Comandos disponibles\n\nEjecuta estos comandos desde tu terminal.\n\npoli courses   Consultar materias\npoli tasks     Consultar actividades\npoli week      Consultar la semana\npoli demo      Ver la demostración\npoli --help    Ver todos los comandos\n\nLos datos académicos son simulados.", []choice{goBack}}
	default:
		return page{"Bienvenido a Poli.\n\n¿Cómo quieres empezar?", []choice{configure, explore, skip}}
	}
}
func demoHeading() string {
	return "Demostración\n" + demo.Course + "\n" + demo.Task + "\n\n" + demo.Notice + "\n\n"
}
