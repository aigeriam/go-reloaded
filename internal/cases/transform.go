package cases

import (
	"strings"
	"unicode"
)

func SentenceCase(text string) string {
	result := []rune(strings.ToLower(text))
	capitalizeNext := true
	for index, character := range result {
		if capitalizeNext && unicode.IsLetter(character) { result[index] = unicode.ToUpper(character); capitalizeNext = false }
		if character == '.' || character == '!' || character == '?' { capitalizeNext = true }
	}
	return string(result)
}