package interaction

import (
	"github.com/Gatumbac/poliharness/internal/workspace"
	"strings"
	"unicode"
)

const displayLimit = 512 << 10
const tooLong = "El mensaje supera el límite de visualización."

type display struct {
	emit           func(string)
	pending, shown strings.Builder
	truncated      bool
}

func (d *display) write(s string) {
	for len(s) > 0 && !d.truncated {
		line, rest, complete := strings.Cut(s, "\n")
		if len(line) > displayLimit-d.pending.Len() {
			d.truncate()
			return
		}
		d.pending.WriteString(line)
		if !complete {
			return
		}
		d.flush("\n")
		s = rest
	}
}

func (d *display) truncate() {
	d.truncated = true
	d.pending.Reset()
	d.send(tooLong)
}

func (d *display) send(s string) {
	d.shown.WriteString(s)
	if d.emit != nil && s != "" {
		d.emit(s)
	}
}

func (d *display) flush(end string) {
	raw := d.pending.String()
	d.pending.Reset()
	line := strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, strings.TrimSuffix(raw, "\r"))
	if workspace.Sensitive(raw) || workspace.Sensitive(line) {
		line = "Se omitió contenido que podría incluir credenciales."
	}
	if d.shown.Len()+len(line)+len(end) > displayLimit-len(tooLong) {
		d.truncate()
		return
	}
	d.send(line + end)
}
