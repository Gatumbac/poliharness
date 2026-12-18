package interaction

import (
	"strings"
)

// A bare request for another pass has the same scope as /review.
// Keep any specific question intact so it cannot trigger a full estimate.
func ReviewRequest(line string) (string, bool) {
	if line == "/review" || strings.HasPrefix(line, "/review ") {
		return strings.TrimSpace(strings.TrimPrefix(line, "/review")), true
	}
	if strings.HasPrefix(line, "/") {
		return line, false
	}
	normalized := strings.Trim(strings.ToLower(line), " ¿?¡!.,")
	normalized = strings.TrimPrefix(normalized, "ya terminé, ")
	normalized = strings.TrimPrefix(normalized, "por favor, ")
	normalized = strings.TrimSuffix(normalized, ", por favor")
	for _, phrase := range []string{"revísalo otra vez", "revisalo otra vez", "revisa los cambios", "vuelve a evaluar", "revísalo nuevamente"} {
		if normalized == phrase {
			return "", true
		}
		if strings.Contains(normalized, phrase) {
			return line, true
		}
	}
	return line, false
}
