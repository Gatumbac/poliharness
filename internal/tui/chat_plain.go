package tui

import (
	tea "charm.land/bubbletea/v2"
	"fmt"
	"io"
	"strconv"
)

func (m model) chatPlain() string {
	c := m.chat
	if p := c.ask; p != nil {
		s := p.text + "\n"
		for i, opt := range p.options {
			s += fmt.Sprintf("%d. %s\n", i+1, opt)
		}
		if p.approval {
			s += "Escribe el nombre completo de la opción para confirmar.\n"
		}
		return s
	}
	if c.multi {
		return "/send  Enviar    /cancel  Descartar\n"
	}
	return m.chatText() + "\nEscribe tu pregunta. /multiline permite varias líneas. /help muestra los comandos. /back abre el menú.\n"
}
func (m *model) plainTurn(line string, out io.Writer) error {
	defer func() {
		if m.chat.browsing {
			m.chat.notice = m.chat.reportText()
			m.chat.browsing = false
		}
	}()
	c := &m.chat
	var cmd tea.Cmd
	if p := c.ask; p != nil {
		n, e := strconv.Atoi(line)
		if p.approval {
			n = 1
			e = nil
			for i, opt := range p.options {
				if line == opt {
					n = i + 1
				}
			}
		}
		if e != nil || n < 1 || n > len(p.options) {
			return nil
		}
		cmd = m.decide(n - 1)
	} else if c.multi {
		switch line {
		case "/send":
			c.multi = false
			line = c.draft
			c.draft = ""
			c.cursor = 0
			cmd = m.chatLine(line)
		case "/cancel":
			c.multi = false
			c.draft = ""
			c.cursor = 0
		default:
			if c.draft != "" {
				line = "\n" + line
			}
			c.insert(line)
			if c.notice != "" {
				c.multi = false
				c.cursor = 0
				c.draft = ""
			}
		}
	} else if line == "/multiline" {
		c.multi = true
		c.notice = ""
	} else {
		c.notice = ""
		c.insert(line)
		if c.notice != "" {
			return nil
		}
		line = c.draft
		c.draft = ""
		c.cursor = 0
		cmd = m.chatLine(line)
	}
	return m.runPlainChat(cmd, out)
}
func (m *model) runPlainChat(cmd tea.Cmd, out io.Writer) error {
	for cmd != nil && !m.exiting {
		if m.loading && m.campusPanel() {
			return m.waitCampus(m.terminal, out, cmd)
		}
		next := cmd()
		cmd = nil
		switch v := next.(type) {
		case chatEvent:
			v.linear = true
			if v.activity != "" {
				if _, err := fmt.Fprintln(out, v.activity); err != nil {
					return err
				}
			}
			cmd = m.chatResult(v)
		case accountResult:
			m.applyAccount(v)
			cmd = m.ensurePanel()
		case outcome:
			m.receive(v)
		case panelResult:
			m.acceptPanel(v)
		}
	}
	return nil
}
