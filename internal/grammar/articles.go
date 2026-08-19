package grammar

import (
	"regexp"
	"strings"
)

var articlePattern = regexp.MustCompile(`(?i)\b(a|an)\s+([a-z])`)

func FixArticles(text string) string {
	return articlePattern.ReplaceAllStringFunc(text, func(match string) string {
		parts := strings.Fields(match)
		article := "a"
		if strings.Contains("aeiou", strings.ToLower(parts[1][:1])) { article = "an" }
		if parts[0] == strings.ToUpper(parts[0]) { article = strings.ToUpper(article) }
		return article + " " + parts[1]
	})
}