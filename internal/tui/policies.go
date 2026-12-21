package tui

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/Gatumbac/poliharness/internal/interaction"
	"github.com/muesli/cancelreader"
)

const (
	policies screen = 110 + iota
	termsPage
	privacyPage
	acceptDocuments
	leaveDocuments
)

func documents(s screen, first bool, notice string) page {
	switch s {
	case termsPage:
		return page{interaction.Terms(), []choice{goBack}}
	case privacyPage:
		return page{interaction.Privacy(), []choice{goBack}}
	}
	p := page{"Términos y privacidad", []choice{{"Ver términos de uso", termsPage}, {"Ver política de privacidad", privacyPage}}}
	if !first {
		p.choices = append(p.choices, goBack)
		return p
	}
	p.body = "Antes de empezar\n\nPara usar Poli, debes aceptar los términos de uso y la política de privacidad. Puedes consultarlos en cualquier momento desde el menú." + notice
	p.choices = append(p.choices, choice{"Aceptar y continuar", acceptDocuments}, choice{"Salir", leaveDocuments})
	return p
}

// Keep the first decision separate from account and dashboard initialization.
type gate struct {
	model
	accepted bool
}

func (g *gate) chooseDocument(target screen) bool {
	switch target {
	case leaveDocuments:
		return true
	case acceptDocuments:
		if interaction.Accept(g.ctx) != nil {
			g.notice = "\nNo se pudo guardar la aceptación. Revisa la configuración privada e inténtalo de nuevo."
			g.focus = 0
			return false
		}
		g.accepted = true
		return true
	default:
		g.visit(target)
	}
	return false
}
func (g *gate) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		g.width, g.height = v.Width, v.Height
	case tea.KeyPressMsg:
		p := g.page()
		switch v.String() {
		case "ctrl+c", "ctrl+d":
			return g, tea.Quit
		case "esc":
			if g.screen == policies {
				return g, tea.Quit
			}
			g.visit(previous)
		case "enter":
			if g.width >= 12 && g.height >= 4+len(p.choices) && g.chooseDocument(p.choices[g.focus].target) {
				return g, tea.Quit
			}
		case "pgdown":
			g.scroll = min(g.maxScroll(), g.scroll+g.pageSize())
		case "pgup":
			g.scroll = max(0, min(g.scroll, g.maxScroll())-g.pageSize())
		case "down", "tab":
			g.focus = (g.focus + 1) % len(p.choices)
		case "up", "shift+tab":
			g.focus = (g.focus + len(p.choices) - 1) % len(p.choices)
		}
	}
	return g, nil
}

func RequireAcceptance(ctx context.Context, in, out *os.File, plainMode bool) (bool, error) {
	ok, err := interaction.Accepted(ctx)
	if ok || err != nil {
		return ok, err
	}
	g := &gate{model: model{ctx: ctx, firstDecision: true, theme: theme{noColor: true}}}
	g.screen = policies
	if !plainMode {
		_, err = tea.NewProgram(g, tea.WithContext(ctx), tea.WithInput(terminalInput{in}), tea.WithOutput(out), tea.WithoutSignalHandler()).Run()
		if errors.Is(err, errInputClosed) {
			return false, nil
		}
		return g.accepted, err
	}
	reader, err := cancelreader.NewReader(in)
	if err != nil {
		return false, err
	}
	defer reader.Close()
	stop := context.AfterFunc(ctx, func() { reader.Cancel() })
	defer stop()
	r := bufio.NewReader(singleByte{reader})
	for ctx.Err() == nil {
		if _, err = fmt.Fprint(out, g.linear()+"> "); err != nil {
			return false, err
		}
		line, e := r.ReadSlice('\n')
		if e == io.EOF {
			return false, nil
		}
		if e != nil {
			return false, e
		}
		input := strings.TrimSpace(string(line))
		switch input {
		case "/quit", "/exit":
			return false, nil
		case "/back":
			if g.screen == policies {
				return false, nil
			}
			g.visit(previous)
			continue
		}
		n, e := strconv.Atoi(input)
		options := g.page().choices
		if e != nil || n < 1 || n > len(options) {
			fmt.Fprintln(out, "Elige un número del menú.")
			continue
		}
		if g.chooseDocument(options[n-1].target) {
			return g.accepted, nil
		}
	}
	return false, ctx.Err()
}
