package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	a "github.com/Gatumbac/poliharness/internal/academic"
	"github.com/Gatumbac/poliharness/internal/workspace"
)

type linkMenu struct {
	command  string
	identity a.Identity
	view     *workspace.Associations
	target   reviewTarget
	clear    bool
}

func (l linkMenu) label() string {
	if l.view.Inherited() && l.command != "/link" {
		return "Heredado de " + folderLabel(l.view.Records()[0].Workspace, nil)
	}
	return folderLabel(l.view.Folder(), nil)
}

func (m *model) openLinks(command string) {
	c := &m.chat
	if m.temporary || !m.active() || m.data.Workspace == nil {
		c.notice = "Selecciona una fuente académica en /connections."
		return
	}
	w, err := m.data.Workspace()
	c.notice = "No pudimos consultar los vínculos."
	if err != nil {
		return
	}
	k := w.Selection("", "")
	if k.Source != m.data.Identity.Source || k.Account != m.data.Identity.Account {
		return
	}
	v, err := w.Associations(m.ctx)
	if err != nil {
		return
	}
	c.notice = ""
	l := &linkMenu{command: command, identity: m.data.Identity, view: v}
	p := &decision{links: l, picker: true, options: []string{"Cancelar"}, text: map[string]string{"/link": "Vincular una actividad", "/links": "Actividades vinculadas", "/unlink": "Desvincular una actividad"}[command]}
	add := func(course, id, title string) {
		p.targets = append(p.targets, reviewTarget{course, id, title, false})
		p.options = append(p.options, title+"    "+m.courseName(course))
	}
	if command == "/link" {
		for _, t := range m.snap.Tasks {
			add(t.CourseID, t.ID, safeLabel(t.Title))
		}
		if len(p.targets) == 0 {
			c.notice = "No hay actividades disponibles. Usa /refresh."
			return
		}
	} else {
		for i, r := range v.Records() {
			t := m.linkTask(r.Course, r.Assignment)
			title := fmt.Sprintf("Actividad no disponible (%d)", i+1)
			if t != nil {
				title = safeLabel(t.Title)
			}
			if len(r.Scopes) > 0 {
				title += " (con permisos guardados)"
			}
			add(r.Course, r.Assignment, title)
		}
		if len(p.targets) == 0 {
			c.notice = "Esta carpeta aún no tiene actividades vinculadas. Usa /link para vincular una."
			return
		}
		if command == "/unlink" && len(p.targets) == 1 {
			m.chooseLink(p, 1)
			return
		}
		if command == "/links" {
			p.options[0] = "Volver"
		}
	}
	c.ask = p
	c.index = 0
}

func (m model) linkTask(course, id string) *a.Assignment {
	for i, t := range m.snap.Tasks {
		if t.CourseID == course && t.ID == id {
			return &m.snap.Tasks[i]
		}
	}
	return nil
}

func (m *model) chooseLink(p *decision, i int) {
	l := p.links
	if i == 0 || l.command == "/links" {
		return
	}
	if !m.active() || m.temporary || l.identity != m.data.Identity || !m.checkCampus() {
		return
	}
	if !p.picker {
		m.saveLink(l)
		return
	}
	next := *l
	next.target = p.targets[i-1]
	t := next.target
	action := "Vincular"
	note := "Poli te pedirá permiso antes de acceder a los archivos."
	if l.command == "/unlink" {
		action = "Desvincular"
		note = "Se quitará el vínculo y sus permisos. Tus archivos se conservarán."
		if l.view.Inherited() {
			note += "\nEsto afecta a la carpeta superior y sus subcarpetas."
		}
	} else if l.view.Inherited() {
		note += "\nLos vínculos de la carpeta superior dejarán de aplicarse aquí."
	} else {
		for _, r := range l.view.Records() {
			if r.Course == t.course && r.Assignment == t.id {
				if len(r.Scopes) == 0 {
					m.chat.notice = "Esta actividad ya está vinculada."
					return
				}
				next.clear = true
				action = "Quitar permisos guardados"
				note = "La actividad seguirá vinculada sin permisos guardados. Podrás autorizar toda la carpeta en otra conversación."
			}
		}
	}
	if m.chat.info.Files {
		note += "\nGuardar cerrará la conversación con archivos."
	}
	m.chat.ask = &decision{links: &next, text: strings.Join([]string{"¿" + action + "?", t.title, m.courseName(t.course), l.label(), "", note}, "\n"), options: []string{"Cancelar", action}}
}

func (m *model) saveLink(l *linkMenu) {
	t := l.target
	ctx, cancel := context.WithTimeout(m.ctx, 2*time.Second)
	defer cancel()
	var err error
	msg := "Actividad vinculada."
	if l.command == "/unlink" {
		err = l.view.Remove(ctx, t.course, t.id)
		msg = "Actividad desvinculada."
	} else {
		if m.linkTask(t.course, t.id) == nil {
			m.chat.notice = "Actividad no disponible. Usa /refresh."
			return
		}
		err = l.view.Add(ctx, t.course, t.id, l.clear)
		if l.clear {
			msg = "Se quitaron los permisos guardados."
		}
	}
	if err != nil {
		m.chat.notice = "No se guardaron los cambios. Revisa /links y vuelve a intentarlo."
		return
	}
	if m.chat.info.Files {
		m.endChat()
	}
	m.chat.notice = msg
	old := m.linked
	m.linked = nil
	m.snap.Links = nil
	w, err := m.data.Workspace()
	if err == nil {
		var rows []workspace.Link
		rows, m.snap.Inherited, err = w.Status(m.ctx)
		for _, r := range rows {
			task := m.linkTask(r.Course, r.Assignment)
			m.snap.Links = append(m.snap.Links, task)
			if task != nil && (len(rows) == 1 || old != nil && old.CourseID == r.Course && old.ID == r.Assignment) {
				m.linked = task
			}
		}
	}
	m.snap.LinkError = err != nil
	if err != nil {
		m.chat.notice += " Usa /refresh para actualizar los vínculos."
	}
}

func (m model) linkShortcut() bool {
	return m.screen == local && !m.chatConfigured() && !m.busy && !m.loading && !m.temporary && m.active() && m.data.Workspace != nil
}
