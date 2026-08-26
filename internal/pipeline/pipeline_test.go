package pipeline

import "testing"

func TestProcessUsageExample(t *testing.T) {
	in := "it (cap) was the best of times, it was the worst of times (up) , " +
		"it was the age of wisdom, it was the age of foolishness (cap, 6) , " +
		"it was the epoch of belief, it was the epoch of incredulity, " +
		"it was the season of Light, it was the season of darkness, " +
		"it was the spring of hope, IT WAS THE (low, 3) winter of despair."

	want := "It was the best of times, it was the worst of TIMES, " +
		"it was the age of wisdom, It Was The Age Of Foolishness, " +
		"it was the epoch of belief, it was the epoch of incredulity, " +
		"it was the season of Light, it was the season of darkness, " +
		"it was the spring of hope, it was the winter of despair."

	if got := Process(in); got != want {
		t.Errorf("Process() =\n%q\nwant\n%q", got, want)
	}
}

func TestProcessHexBin(t *testing.T) {
	in := "Simply add 42 (hex) and 10 (bin) and you will see the result is 68."
	want := "Simply add 66 and 2 and you will see the result is 68."
	if got := Process(in); got != want {
		t.Errorf("Process() = %q, want %q", got, want)
	}
}

func TestProcessArticle(t *testing.T) {
	in := "There is no greater agony than bearing a untold story inside you."
	want := "There is no greater agony than bearing an untold story inside you."
	if got := Process(in); got != want {
		t.Errorf("Process() = %q, want %q", got, want)
	}
}

func TestProcessPunctuation(t *testing.T) {
	in := "Punctuation tests are ... kinda boring ,what do you think ?"
	want := "Punctuation tests are... kinda boring, what do you think?"
	if got := Process(in); got != want {
		t.Errorf("Process() = %q, want %q", got, want)
	}
}
