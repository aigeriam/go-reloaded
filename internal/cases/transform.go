
package cases

import (
	"strings"
	"unicode"
)


func ToUpper(word string) string {
	return strings.ToUpper(word)
}


func ToLower(word string) string {
	return strings.ToLower(word)
}


func ToCapitalized(word string) string {
	runes := []rune(word)

	firstLetter := -1
	for i, r := range runes {
		if unicode.IsLetter(r) {
			firstLetter = i
			break
		}
	}
	if firstLetter == -1 {
		return word
	}

	var b strings.Builder
	for i, r := range runes {
		switch {
		case i < firstLetter:
			b.WriteRune(r)
		case i == firstLetter:
			b.WriteRune(unicode.ToUpper(r))
		default:
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}

func ApplyToLastN(words []string, n int, f func(string) string) {
	if n > len(words) {
		n = len(words)
	}
	start := len(words) - n
	for i := start; i < len(words); i++ {
		words[i] = f(words[i])
	}
}