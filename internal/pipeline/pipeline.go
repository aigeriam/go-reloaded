package pipeline

import (
	"strconv"
	"strings"

	"go-refresh/internal/cases"
	"go-refresh/internal/grammar"
	"go-refresh/internal/numbers"
	"go-refresh/internal/punct"
	"go-refresh/internal/quotes"
)

func Process(text string) string {
	tokens := strings.Fields(text)
	tokens = resolveTags(tokens)
	result := strings.Join(tokens, " ")

	result = punct.FixSpacing(result)
	result = quotes.FixQuotes(result)
	result = grammar.FixArticles(result)

	return result
}

func resolveTags(tokens []string) []string {
	result := make([]string, 0, len(tokens))

	i := 0
	for i < len(tokens) {
		name, n, consumed, ok := parseTag(tokens, i)
		if !ok {
			result = append(result, tokens[i])
			i++
			continue
		}

		switch name {
		case "hex":
			applyToLast(result, numbers.HexToDecimal)
		case "bin":
			applyToLast(result, numbers.BinToDecimal)
		case "up":
			cases.ApplyToLastN(result, n, cases.ToUpper)
		case "low":
			cases.ApplyToLastN(result, n, cases.ToLower)
		case "cap":
			cases.ApplyToLastN(result, n, cases.ToCapitalized)
		}
		i += consumed
	}

	return result
}

func applyToLast(words []string, f func(string) (string, error)) {
	if len(words) == 0 {
		return
	}
	last := len(words) - 1
	if converted, err := f(words[last]); err == nil {
		words[last] = converted
	}
}

var simpleTags = map[string]string{
	"(hex)": "hex",
	"(bin)": "bin",
	"(up)":  "up",
	"(low)": "low",
	"(cap)": "cap",
}

var numberedTagPrefixes = map[string]string{
	"(up,":  "up",
	"(low,": "low",
	"(cap,": "cap",
}

func parseTag(tokens []string, i int) (name string, n int, consumed int, ok bool) {
	tok := tokens[i]

	if simpleName, found := simpleTags[tok]; found {
		return simpleName, 1, 1, true
	}

	if prefixName, found := numberedTagPrefixes[tok]; found {

		numStr := ""
		j := i + 1
		for j < len(tokens) {
			numStr += tokens[j]
			if strings.HasSuffix(tokens[j], ")") {
				break
			}
			j++
		}
		numStr = strings.TrimSuffix(numStr, ")")
		count, err := strconv.Atoi(numStr)
		if err != nil {
			return "", 0, 0, false
		}
		return prefixName, count, j - i + 1, true
	}

	return "", 0, 0, false
}
