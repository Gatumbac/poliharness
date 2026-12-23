package tui

import (
	"fmt"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

type slashCommand struct {
	name, description, keywords, alias, argument string
}

var commandsList = []slashCommand{
	{"/context", "Cambiar el contexto de la conversación", "carpeta actividad", "", ""},
	{"/review", "Evaluar tu trabajo", "revisar revisión", "", "pregunta"},
	{"/report", "Consultar el último informe", "reporte criterio", "", "n"},
	{"/new", "Iniciar una nueva conversación", "nuevo chat", "", ""},
	{"/status", "Consultar los permisos actuales", "estado autorización", "", ""},
	{"/week", "Consultar tu semana", "agenda", "", ""},
	{"/tasks", "Ver tus actividades", "tareas pendientes", "", ""},
	{"/courses", "Ver tus materias", "cursos", "", ""},
	{"/refresh", "Actualizar los datos académicos", "recargar", "", ""},
	{"/connections", "Administrar tus conexiones", "configurar aula", "", ""},
	{"/models", "Cambiar el modelo de IA", "modelos", "", ""},
	{"/home", "Abrir el menú principal", "inicio volver", "/back", ""},
	{"/demo", "Explorar una demostración", "ejemplo", "", ""},
	{"/help", "Consultar los comandos disponibles", "ayuda", "", ""},
	{"/exit", "Salir de Poli", "cerrar", "/quit", ""},
	{"/link", "Vincular esta carpeta con una actividad", "asociar proyecto", "", ""},
	{"/links", "Consultar actividades vinculadas", "vínculos asociaciones", "", ""},
	{"/unlink", "Desvincular una actividad", "quitar vínculo", "", ""},
	{"/cancel", "Cancelar la consulta", "cancelar", "", ""},
}

func commandHelp() string {
	var b strings.Builder
	for _, cmd := range commandsList {
		b.WriteString(cmd.name)
		if cmd.alias != "" {
			b.WriteString(" o " + cmd.alias)
		}
		if cmd.argument != "" {
			b.WriteString(" [" + cmd.argument + "]")
		}
		b.WriteString("  " + cmd.description + "\n")
	}
	return b.String() + "Usa // para enviar un mensaje que empiece con /."
}

func commandRank(name, query string) int {
	name = strings.TrimPrefix(name, "/")
	switch {
	case name == query:
		return 0
	case strings.HasPrefix(name, query):
		return 1
	case strings.Contains(name, query):
		return 2
	}
	for _, r := range query {
		i := strings.IndexRune(name, r)
		if i < 0 {
			return 5
		}
		name = name[i+1:] // Command names are ASCII.
	}
	return 3
}

func commandMatches(query string, active bool) []slashCommand {
	query = foldSearch(query)
	var groups [5][]slashCommand
	for _, cmd := range commandsList {
		if cmd.name == "/cancel" && !active && query == "" {
			continue
		}
		rank := commandRank(cmd.name, query)
		if cmd.alias != "" && query != "" && commandRank(cmd.alias, query) < rank {
			cmd.name = cmd.alias
			rank = commandRank(cmd.name, query)
		}
		if rank == 5 && strings.Contains(foldSearch(cmd.description+" "+cmd.keywords), query) {
			rank = 4
		}
		if rank < 5 {
			groups[rank] = append(groups[rank], cmd)
		}
	}
	var result []slashCommand
	for _, group := range groups {
		result = append(result, group...)
	}
	return result
}

type commandState struct {
	index     int
	dismissed bool
}
type commandPopup struct {
	items       []slashCommand
	index, size int
}

func (m model) commandPopup() *commandPopup {
	c := m.chat
	if !m.writing() || c.pending || c.manual || c.browsing || c.ask != nil || c.commands.dismissed || c.cursor != len(c.draft) || !strings.HasPrefix(c.draft, "/") || strings.ContainsAny(c.draft[1:], "/") || strings.IndexFunc(c.draft, unicode.IsSpace) >= 0 {
		return nil
	}
	width := fit(m.width, m.height).width
	room := m.contentHeight() - 1 - m.folderHeight() - m.bottomMargin() - len(m.composer(width)) - len(m.statusBar(width)) - 1
	if room < 1 || m.width < 20 {
		return nil
	}
	items := commandMatches(c.draft[1:], c.live != nil)
	if c.linksOnly {
		filtered := items[:0]
		for _, item := range items {
			if item.name == "/link" || item.name == "/links" || item.name == "/unlink" {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}
	return &commandPopup{items, max(0, min(c.commands.index, len(items)-1)), min(8, room, len(items))}
}

func (m *model) commandKey(p *commandPopup, key string) (bool, tea.Cmd) {
	c := &m.chat
	delta := 0
	switch key {
	case "esc":
		c.commands.dismissed = true
	case "up", "wheelup":
		delta = -1
	case "down", "wheeldown":
		delta = 1
	case "pgup":
		delta = -p.size
	case "pgdown":
		delta = p.size
	case "tab", "enter":
		if len(p.items) == 0 {
			return key == "tab", nil
		}
		cmd := p.items[p.index]
		if key == "tab" {
			c.draft = cmd.name
			if cmd.argument != "" {
				c.draft += " "
			}
			c.cursor = len(c.draft)
			c.commands = commandState{dismissed: true}
			return true, nil
		}
		c.draft, c.cursor, c.commands = "", 0, commandState{}
		return true, m.chatLine(cmd.name)
	default:
		return false, nil
	}
	if delta != 0 {
		c.commands.index = max(0, min(len(p.items)-1, p.index+delta))
	}
	return true, nil
}

// Overlay only the transcript. Its scroll offset and the editor stay fixed.
func (m model) drawCommands(p *commandPopup, lines []string, editor, width int) {
	t := m.theme
	start := min(max(0, p.index-p.size/2), len(p.items)-p.size)
	if p.size == 0 {
		lines[editor-1] = ansi.Truncate("Sin coincidencias.", width, "…")
	}
	for i, cmd := range p.items[start : start+p.size] {
		label := cmd.name
		if width >= 24 {
			desc := ansi.Truncate(cmd.description, width-17, "…")
			if i+start != p.index {
				desc = t.tint(t.colors.secondary, desc)
			}
			label = fmt.Sprintf("%-15s", cmd.name) + desc
		}
		lines[editor-p.size+i] = t.option(label, i+start == p.index)
	}
	count := ""
	if len(p.items) > p.size {
		count = fmt.Sprintf("%d/%d  ", p.index+1, len(p.items))
	}
	hint := t.hints(width-len(count), shortcut{"↑↓", "navegar"}, shortcut{"Enter", "ejecutar"}, shortcut{"Tab", "completar"}, shortcut{"Esc", "cerrar"})
	lines[len(lines)-1-m.bottomMargin()] = count + hint
}
