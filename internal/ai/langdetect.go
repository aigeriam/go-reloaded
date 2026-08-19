package ai

import "strings"

func DetectLanguage(text string) string {
	lower := strings.ToLower(text)
	for _, marker := range []string{" el ", " la ", " que ", " una ", " los "} {
		if strings.Contains(" "+lower+" ", marker) { return "es" }
	}
	return "en"
}