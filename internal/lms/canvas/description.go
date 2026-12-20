package canvas

import (
	"strings"
	"unicode"

	a "github.com/Gatumbac/poliharness/internal/academic"
	"golang.org/x/net/html"
)

func description(raw string) (string, error) {
	if len(raw) > 1<<20 {
		return "", a.ErrUnavailable
	}
	root, e := html.Parse(strings.NewReader(raw))
	if e != nil {
		return "", a.ErrUnavailable
	}
	var out strings.Builder
	line, space := true, false
	newline := func() {
		if !line {
			out.WriteByte('\n')
		}
		line = true
		space = false
	}
	write := func(s string, pre bool) {
		for _, r := range s {
			if unicode.Is(unicode.Cf, r) {
				continue
			}
			if !pre && unicode.IsSpace(r) {
				space = !line
				continue
			}
			if unicode.IsControl(r) && r != '\n' && r != '\t' {
				continue
			}
			if space {
				out.WriteByte(' ')
				space = false
			}
			out.WriteRune(r)
			line = r == '\n'
		}
	}
	var walk func(*html.Node, int, bool) error
	walk = func(n *html.Node, depth int, pre bool) error {
		if depth > 128 {
			return a.ErrUnavailable
		}
		if n.Type == html.TextNode {
			write(n.Data, pre)
			return nil
		}
		if n.Type != html.ElementNode && n.Type != html.DocumentNode {
			return nil
		}
		alt := ""
		for _, attr := range n.Attr {
			switch attr.Key {
			case "hidden":
				return nil
			case "aria-hidden":
				if strings.EqualFold(attr.Val, "true") {
					return nil
				}
			case "alt", "alttext":
				alt = attr.Val
			case "style":
				style := strings.Join(strings.Fields(strings.ToLower(attr.Val)), "")
				if strings.Contains(style, "display:none") || strings.Contains(style, "visibility:hidden") {
					return nil
				}
			}
		}
		switch n.Data {
		case "head", "script", "style", "iframe", "object", "embed", "form", "input", "button", "select", "textarea", "template", "noscript":
			return nil
		case "img":
			write(alt, pre)
			return nil
		case "math":
			if alt != "" {
				write(alt, pre)
				return nil
			}
		case "br":
			newline()
			return nil
		case "td", "th":
			space = !line
		case "pre":
			pre = true
			newline()
			defer newline()
		case "li":
			newline()
			write("- ", false)
			defer newline()
		case "p", "div", "section", "article", "blockquote", "h1", "h2", "h3", "h4", "h5", "h6", "tr", "ul", "ol":
			newline()
			defer newline()
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			if err := walk(child, depth+1, pre); err != nil {
				return err
			}
			if out.Len() > 256<<10 {
				return a.ErrUnavailable
			}
		}
		return nil
	}
	if e := walk(root, 0, false); e != nil {
		return "", e
	}
	return strings.TrimSuffix(out.String(), "\n"), nil
}
