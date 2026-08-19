package ai

import "testing"

func TestDetectLanguage(t *testing.T) {
	if got := DetectLanguage("La casa es grande"); got != "es" { t.Fatalf("DetectLanguage() = %q", got) }
	if got := DetectLanguage("The house is large"); got != "en" { t.Fatalf("DetectLanguage() = %q", got) }
}