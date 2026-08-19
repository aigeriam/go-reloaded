package numbers

import (
	"regexp"
	"strings"
)

var numberWords = map[string]string{"zero": "0", "one": "1", "two": "2", "three": "3", "four": "4", "five": "5", "six": "6", "seven": "7", "eight": "8", "nine": "9", "ten": "10"}
var numberWordPattern = regexp.MustCompile(`(?i)\b(zero|one|two|three|four|five|six|seven|eight|nine|ten)\b`)

func Convert(text string) string {
	return numberWordPattern.ReplaceAllStringFunc(text, func(word string) string { return numberWords[strings.ToLower(word)] })
}