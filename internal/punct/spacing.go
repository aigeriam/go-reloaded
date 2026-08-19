// Package punct fixes spacing around punctuation marks: a mark should sit
// directly against the word before it, and be separated by a single space
// from whatever follows -- except runs of punctuation (e.g. "...", "!?"),
// which must stay glued together as one group.
package punct

import "regexp"


const markClass = `.,!?:;`

var (
	// spaceBeforeMark matches one or more spaces sitting right before a
	// punctuation mark, e.g. "there ," or "think ?".
	spaceBeforeMark = regexp.MustCompile(`\s+([` + markClass + `])`)

	// markGroupNoSpace matches a run of one or more punctuation marks that
	// is directly glued (no space) to the next word character, e.g.
	// "TIMES,it" or "boring,what". The second group deliberately excludes
	// markClass itself: \S alone would let the regex backtrack and match
	// a mark's own trailing character as "the next character", splitting
	// grouped punctuation like "..." apart.
	markGroupNoSpace = regexp.MustCompile(`([` + markClass + `]+)([^\s` + markClass + `])`)
)

// FixSpacing normalizes punctuation spacing across text.
//
// Two passes:
//  1. Strip any whitespace immediately before a punctuation mark, so the
//     mark attaches to the preceding word. Because this only removes the
//     whitespace right before a mark, a run like " ..." only loses the
//     single leading space -- the dots themselves are already glued
//     together in the input, so the group stays intact.
//  2. Ensure exactly one space follows a punctuation group when it is
//     immediately followed by a non-space character (i.e. the next word).
func FixSpacing(text string) string {
	text = spaceBeforeMark.ReplaceAllString(text, "$1")
	text = markGroupNoSpace.ReplaceAllString(text, "$1 $2")
	return text
}
