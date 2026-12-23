package tui

type screen uint8

const (
	welcome screen = iota
	setup
	local
	commands
	home
	previous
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
	skip      = choice{"Continuar sin configurar", local}
	goBack    = choice{"Volver", previous}
)

func guide(s screen) page {
	switch s {
	case setup:
		return page{"Configura tus conexiones\n\nProveedor de IA\nPara conectar tu cuenta, sal de Poli y ejecuta en tu terminal\n\npoli ai login\n\nAmbas conexiones son opcionales.", []choice{skip, goBack}}
	case local:
		return page{"Puedes empezar sin conectar ninguna cuenta.", []choice{{"Ver comandos disponibles", commands}, configure}}
	case commands:
		return page{"Comandos disponibles\n\nEjecuta estos comandos desde tu terminal.\n\npoli courses   Consultar materias\npoli tasks     Consultar actividades\npoli week      Consultar la semana\npoli --help    Ver todos los comandos", []choice{goBack}}
	default:
		return page{"Bienvenido a Poli.\n\nConfigura tus conexiones para empezar.", []choice{configure, skip}}
	}
}
