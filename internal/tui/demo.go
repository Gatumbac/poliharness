package tui

import (
	tea "charm.land/bubbletea/v2"
	"context"
	"github.com/Gatumbac/poliharness/internal/demo"
)

type outcome struct {
	id              uint64
	session         *demo.Session
	question, reply string
	err             error
}

func turn(ctx context.Context, f demo.Factory, r outcome) outcome {
	if r.question == demo.Review {
		r.session, r.err = demo.Open(f)
	}
	if r.err == nil {
		r.reply, r.err = r.session.Ask(ctx, r.question)
	}
	return r
}
func (m *model) discard() {
	if m.cancel != nil {
		m.cancel()
		m.cancel = nil
	}
	m.id++
	m.result = outcome{}
	m.syncSpinner()
}
func (m *model) choose(target screen) tea.Cmd {
	session := m.result.session
	if m.screen == example && target == setup {
		m.visit(previous)
		if m.screen == setup {
			m.discard()
			return nil
		}
	}
	m.discard()
	if target != follow {
		m.visit(target)
	}
	if target != example && target != follow {
		return nil
	}
	m.position = position{screen: example}
	r := outcome{id: m.id, question: demo.Review}
	if target == follow {
		r.question = demo.FollowUp
		r.session = session
	}
	ctx, cancel := context.WithCancel(m.ctx)
	m.cancel = cancel
	factory := m.factory
	// A buffered delivery lets shutdown join work even when Tea stops receiving.
	done := make(chan outcome, 1)
	m.workers.Go(func() { done <- turn(ctx, factory, r) })
	return m.withSpinner(func() tea.Msg { return <-done })
}
func (m *model) receive(r outcome) {
	if m.cancel == nil || m.id != r.id {
		return
	}
	m.cancel()
	m.cancel = nil
	m.result = r
	m.syncSpinner()
}
func (m model) page() page {
	if m.screen >= policies {
		return documents(m.screen, m.firstDecision, m.notice)
	}
	p := m.standardPage()
	if m.service != nil && !m.busy && !m.loading && (m.screen == welcome || m.screen == local) {
		p.choices = append(p.choices, choice{"Términos y privacidad", policies})
	}
	return p
}
func (m model) standardPage() page {
	if m.onPanel() && !m.busy {
		return m.panelPage()
	}
	if m.service != nil {
		if m.busy || m.screen == setup || m.screen >= academic {
			return m.accountPage()
		}
		if m.screen == local {
			p := guide(local)
			p.body = "Opciones locales\n\n" + m.summary()
			if m.notice != "" {
				p.body += "\n" + m.notice
			}
			p.choices[2].label = "Administrar conexiones"
			return p
		}
		if m.screen == welcome && m.notice != "" {
			p := guide(welcome)
			p.body += "\n" + m.notice
			return p
		}
	}
	if m.screen != example {
		return guide(m.screen)
	}
	heading := demoHeading()
	if m.cancel != nil {
		return page{body: heading + m.statusLine("Revisando el ejemplo…")}
	}
	if m.result.err != nil {
		return page{heading + "No se pudo completar la demostración.", []choice{{"Reintentar", example}, goHome}}
	}
	body := heading + m.result.question + "\n\n" + m.result.reply
	if m.result.question == demo.Review {
		return page{body, []choice{{demo.FollowUp, follow}, goHome}}
	}
	return page{body, []choice{configure, {"Repetir la demostración", example}, goHome}}
}
