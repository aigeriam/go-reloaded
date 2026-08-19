package punct

import (
	"regexp"
	"strings"
)

var whitespace = regexp.MustCompile(`\s+`)
var beforePunctuation = regexp.MustCompile(`\s+([,.!?;:])`)

func NormalizeSpacing(text string) string {
	text = whitespace.ReplaceAllString(strings.TrimSpace(text), " ")
	return beforePunctuation.ReplaceAllString(text, "$1")
}