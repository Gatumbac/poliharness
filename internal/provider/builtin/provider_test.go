package builtin

import (
	"github.com/Gatumbac/poliharness/internal/provider/deepseek"
	"github.com/Gatumbac/poliharness/internal/provider/gemini"
	"github.com/Gatumbac/poliharness/internal/provider/openrouter"

	"os"
	"testing"
)

func TestDevelopmentProvider(t *testing.T) {
	t.Setenv("POLI_ENV_FILE", "")
	os.Unsetenv("POLI_ENV_FILE")
	t.Setenv("POLI_MODEL", "test")
	for _, tc := range []struct {
		provider, key, endpoint string
		valid                   bool
	}{
		{"gemini", "fake", gemini.BaseURL + "/chat/completions", true},
		{"openrouter", "fake", openrouter.BaseURL + "/chat/completions", true},
		{"deepseek", "fake", deepseek.BaseURL + "/chat/completions", true},
		{"unknown", "fake", "", false},
		{"gemini", "", "", false},
		{"openrouter", "", "", false},
		{"deepseek", "", "", false},
	} {
		t.Setenv("POLI_PROVIDER", tc.provider)
		t.Setenv("POLI_API_KEY", tc.key)
		if tc.provider == "openrouter" {
			t.Setenv("POLI_MODEL", "vendor/test")
		} else {
			t.Setenv("POLI_MODEL", "test")
		}
		c, e := DevelopmentProvider()
		if (e == nil) != tc.valid {
			t.Fatalf("provider=%s unexpected configuration result: %v", tc.provider, e)
		}
		if tc.valid && (c.Target().Provider != tc.provider || c.Target().Endpoint != tc.endpoint) {
			t.Fatalf("unexpected target: %+v", c.Target())
		}
	}
}
