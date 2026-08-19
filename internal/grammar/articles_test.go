package grammar

import "testing"

func TestFixArticles(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{
			"There it was. A amazing rock!",
			"There it was. An amazing rock!",
		},
		{
			"There is no greater agony than bearing a untold story inside you.",
			"There is no greater agony than bearing an untold story inside you.",
		},
		{
			"a house on the hill",
			"an house on the hill",
		},
		{
			"a dog and a cat",
			"a dog and a cat",
		},
	}
	for _, c := range cases {
		if got := FixArticles(c.in); got != c.want {
			t.Errorf("FixArticles(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestNeedsAn(t *testing.T) {
	cases := map[string]bool{
		"amazing":  true,
		"untold":   true,
		"house":    true,
		"dog":      false,
		"cat":      false,
		"Elephant": true,
	}
	for word, want := range cases {
		if got := needsAn(word); got != want {
			t.Errorf("needsAn(%q) = %v, want %v", word, got, want)
		}
	}
}
