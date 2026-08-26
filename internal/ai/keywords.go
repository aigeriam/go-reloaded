package ai

import (
	"regexp"
	"sort"
	"strings"
)

var stopwords = map[string]bool{
	"the": true, "and": true, "of": true, "to": true, "is": true,
	"in": true, "it": true, "that": true, "a": true, "an": true,
	"for": true, "on": true, "with": true, "as": true, "by": true,
	"at": true, "from": true, "this": true, "these": true, "those": true,
	"de": true, "la": true, "le": true, "les": true, "et": true,
	"un": true, "une": true, "des": true,
}

var keywordToken = regexp.MustCompile(`[a-z0-9']+`)

func TopKeywords(text string) []string {
	counts := map[string]int{}
	for _, tok := range keywordToken.FindAllString(strings.ToLower(text), -1) {
		if stopwords[tok] {
			continue
		}
		counts[tok]++
	}

	words := make([]string, 0, len(counts))
	for w := range counts {
		words = append(words, w)
	}

	sort.Slice(words, func(i, j int) bool {
		if counts[words[i]] != counts[words[j]] {
			return counts[words[i]] > counts[words[j]]
		}
		return words[i] < words[j]
	})

	if len(words) > 5 {
		words = words[:5]
	}
	return words
}

func FormatKeywords(words []string) string {
	if len(words) == 0 {
		return "Keywords: (none)"
	}
	return "Keywords: " + strings.Join(words, ", ")
}
