package config

import (
	"os"
	"testing"
)

func TestDevelopmentProvider(t *testing.T) {
	t.Setenv("POLI_ENV_FILE", "")
	os.Unsetenv("POLI_ENV_FILE")
	t.Setenv("POLI_MODEL", "test")
	for _, tc := range []struct {
		provider, key string
		valid         bool
	}{{"gemini", "fake", true}, {"unknown", "fake", false}, {"gemini", "", false}} {
		t.Setenv("POLI_PROVIDER", tc.provider)
		t.Setenv("POLI_API_KEY", tc.key)
		if _, e := DevelopmentProvider(); (e == nil) != tc.valid {
			t.Fatal("unexpected configuration result")
		}
	}
}
