package pipeline

import (
	"go-refresh/internal/cases"
	"go-refresh/internal/grammar"
	"go-refresh/internal/numbers"
	"go-refresh/internal/punct"
	"go-refresh/internal/quotes"
)

func Refresh(text string) string {
	text = punct.NormalizeSpacing(text)
	text = quotes.NormalizeSingleQuotes(text)
	text = grammar.FixArticles(text)
	text = numbers.Convert(text)
	return cases.SentenceCase(text)
}