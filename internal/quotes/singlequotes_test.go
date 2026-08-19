package quotes

import "testing"

func TestFixQuotes(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{
			"I am exactly how they describe me: ' awesome '",
			"I am exactly how they describe me: 'awesome'",
		},
		{
			"As Elton John said: ' I am the most well-known homosexual in the world '",
			"As Elton John said: 'I am the most well-known homosexual in the world'",
		},
		{
			"no quotes here",
			"no quotes here",
		},
	}
	for _, c := range cases {
		if got := FixQuotes(c.in); got != c.want {
			t.Errorf("FixQuotes(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
