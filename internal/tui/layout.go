package tui

type layout struct {
	margin, width     int
	artwork, spacious bool
}

func fit(w, h int) layout {
	margin := 0
	switch {
	case w >= 80:
		margin = 4
	case w >= 40:
		margin = 2
	}
	right := max(1, margin)
	return layout{margin, max(0, w-margin-right), w >= 60 && h >= 12, h >= 16}
}

func (m model) panelSpace() int {
	return max(1, m.height-2-m.bottomMargin()-len(m.statusBar(fit(m.width, m.height).width)))
}
