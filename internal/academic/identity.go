package academic

import "strings"

const (
	Demo        = "demo"
	ESPOL       = "canvas-espol"
	ESPOLOrigin = "https://aulavirtual.espol.edu.ec"
	DefaultZone = "America/Guayaquil"
)

// Identity is stable across credential changes. Account is the student ID.
type Identity struct{ Source, Account string }

func DemoIdentity() Identity { return Identity{Demo, Demo} }

func (id Identity) Valid(origin string) bool {
	switch id.Source {
	case Demo:
		return origin == "" && id == DemoIdentity()
	case ESPOL:
		return origin == ESPOLOrigin && id.Account != "" && strings.TrimSpace(id.Account) == id.Account && !strings.ContainsAny(id.Account, "\r\n\x00")
	}
	return false
}

func (id Identity) Label() string {
	switch id.Source {
	case Demo:
		return "Datos de demostración"
	case ESPOL:
		return "Aula Virtual Espol"
	}
	return ""
}
