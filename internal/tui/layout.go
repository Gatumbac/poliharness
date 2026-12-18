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
	return layout{margin, min(56, max(0, w-margin-1)), w >= 60 && h >= 12, h >= 16}
}
