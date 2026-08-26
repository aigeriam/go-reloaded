package grammar

import (
	"strings"
	"unicode"
)

func needsAn(word string) bool {
	runes := []rune(word)

	for _, r := range runes {
		if unicode.IsLetter(r) {
			lr := unicode.ToLower(r)
			return lr == 'a' || lr == 'e' || lr == 'i' || lr == 'o' || lr == 'u' || lr == 'h'
		}
	}
	return false
}

func FixArticles(text string) string {
	words := strings.Split(text, " ")

	for i := 0; i < len(words)-1; i++ {
		w := words[i]
		if w != "a" && w != "A" {
			continue
		}
		if needsAn(words[i+1]) {
			if w == "A" {
				words[i] = "An"
			} else {
				words[i] = "an"
			}
		}
	}

	return strings.Join(words, " ")
}
