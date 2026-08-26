package ai

import (
	"fmt"
	"math"
	"regexp"
	"strings"
)

var englishSignals = map[string]bool{
	"the": true, "and": true, "of": true, "to": true, "is": true,
	"in": true, "you": true, "it": true, "that": true,
}

var frenchSignals = map[string]bool{
	"le": true, "la": true, "les": true, "de": true, "et": true,
	"un": true, "une": true, "est": true, "dans": true, "vous": true,
}

const frenchAccents = "éèàçôîû"

var wordPattern = regexp.MustCompile(`[A-Za-z]+`)

func CountSignals(text string) (engCount, frCount int) {
	for _, w := range wordPattern.FindAllString(text, -1) {
		lw := strings.ToLower(w)
		if englishSignals[lw] {
			engCount++
		}
		if frenchSignals[lw] {
			frCount++
		}
	}
	for _, r := range text {
		if strings.ContainsRune(frenchAccents, r) {
			frCount++
		}
	}
	return engCount, frCount
}

func DetectLanguage(engCount, frCount int) string {
	total := engCount + frCount
	if total == 0 {
		return "Language: Unknown"
	}

	if engCount >= frCount {
		pct := roundPercent(engCount, total)
		return fmt.Sprintf("Language: English (%d%%)", pct)
	}
	pct := roundPercent(frCount, total)
	return fmt.Sprintf("Language: French (%d%%)", pct)
}

func roundPercent(part, total int) int {
	return int(math.Round(float64(part) * 100 / float64(total)))
}
