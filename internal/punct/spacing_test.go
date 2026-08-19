package punct

import "testing"

func TestFixSpacing(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{
			"I was sitting over there ,and then BAMM !!",
			"I was sitting over there, and then BAMM!!",
		},
		{
			"Punctuation tests are ... kinda boring ,what do you think ?",
			"Punctuation tests are... kinda boring, what do you think?",
		},
		{
			"of TIMES , it was",
			"of TIMES, it was",
		},
		{
			"no trailing punctuation here",
			"no trailing punctuation here",
		},
	}
	for _, c := range cases {
		if got := FixSpacing(c.in); got != c.want {
			t.Errorf("FixSpacing(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
