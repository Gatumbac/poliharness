package tui

import (
	tea "charm.land/bubbletea/v2"
	"unicode/utf8"
)

type secretInput struct {
	buf     [4096]byte
	n       int
	invalid bool
}

func (s *secretInput) String() string { return "[hidden]" }
func (s *secretInput) clear()         { clear(s.buf[:]); s.n = 0; s.invalid = false }
func (s *secretInput) mask() string {
	if s.invalid {
		return "Entrada inválida. Pulsa Esc."
	}
	if s.n > 0 {
		return "••••••"
	}
	return ""
}
func (s *secretInput) add(v string) {
	if !safeInput(v) || len(v)+s.n > len(s.buf) {
		s.clear()
		s.invalid = true
		return
	}
	s.n += copy(s.buf[s.n:], v)
}
func (s *secretInput) erase() {
	_, size := utf8.DecodeLastRune(s.buf[:s.n])
	clear(s.buf[s.n-size : s.n])
	s.n -= size
}
func (s *secretInput) take() []byte { b := append([]byte(nil), s.buf[:s.n]...); s.clear(); return b }

func (m *model) edit(k tea.KeyPressMsg) (bool, tea.Cmd) {
	if m.secretScreen() {
		switch k.Code {
		case tea.KeyEnter:
			if m.secret.n > 0 && !m.secret.invalid {
				return true, m.route(m.secretTarget())
			}
		case tea.KeyBackspace:
			m.secret.erase()
		case tea.KeyPgUp, tea.KeyPgDown:
			return false, nil
		default:
			m.secret.add(k.Text)
		}
		return true, nil
	}
	if m.screen == catalog {
		switch {
		case k.Code == tea.KeyEnter && len(m.matches()) == 0:
			return true, nil
		case k.Code == tea.KeyPgDown:
			if m.offset+4 < len(m.matches()) {
				m.offset += 4
				m.focus = 0
			}
			return true, nil
		case k.Code == tea.KeyPgUp:
			m.offset = max(0, m.offset-4)
			m.focus = 0
			return true, nil
		case k.Code == tea.KeyBackspace:
			_, size := utf8.DecodeLastRuneInString(m.filter)
			m.filter = m.filter[:len(m.filter)-size]
		case k.Text != "" && safeInput(k.Text) && len(m.filter)+len(k.Text) <= 128:
			m.filter += k.Text
		default:
			return false, nil
		}
		m.offset = 0
		m.focus = 0
		return true, nil
	}
	return false, nil
}
