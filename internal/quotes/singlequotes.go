package quotes

func NormalizeSingleQuotes(text string) string {
	result := make([]rune, 0, len(text))
	open := true
	for _, character := range text {
		if character != '\'' { result = append(result, character); continue }
		if open { result = append(result, '\u2018') } else { result = append(result, '\u2019') }
		open = !open
	}
	return string(result)
}