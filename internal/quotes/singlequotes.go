
package quotes

import "strings"


func FixQuotes(text string) string {
	parts := strings.Split(text, "'")
	for i := 1; i < len(parts); i += 2 {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return strings.Join(parts, "'")
}
