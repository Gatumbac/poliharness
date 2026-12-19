package academic

import "testing"

func TestIdentityOrigin(t *testing.T) {
	student := Identity{ESPOL, "42"}
	if !student.Valid(ESPOLOrigin) || !DemoIdentity().Valid("") || student.Label() != "Aula Virtual Espol" {
		t.Fatal("valid identities")
	}
	for _, origin := range []string{"", "https://campus.example.org", ESPOLOrigin + ".example.org", ESPOLOrigin + "/path"} {
		if student.Valid(origin) {
			t.Fatal(origin)
		}
	}
	if (Identity{ESPOL, ""}).Valid(ESPOLOrigin) || DemoIdentity().Valid(ESPOLOrigin) || (Identity{Demo, "42"}).Valid("") {
		t.Fatal("invalid identity")
	}
}
