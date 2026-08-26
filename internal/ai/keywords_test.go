package ai

import (
	"reflect"
	"testing"
)

func TestTopKeywordsWorkedExample(t *testing.T) {
	text := "It was the best of times, it was the worst of times, " +
		"it was the age of wisdom, it was the age of foolishness, " +
		"it was the epoch of belief, it was the epoch of incredulity, " +
		"it was the season of Light, it was the season of darkness, " +
		"it was the spring of hope, it was the winter of despair."

	got := TopKeywords(text)
	want := []string{"was", "age", "epoch", "season", "times"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("TopKeywords() = %v, want %v", got, want)
	}
}

func TestTopKeywordsNone(t *testing.T) {
	got := TopKeywords("the of to in a an")
	if len(got) != 0 {
		t.Errorf("expected no keywords, got %v", got)
	}
	if got := FormatKeywords(got); got != "Keywords: (none)" {
		t.Errorf("FormatKeywords = %q, want Keywords: (none)", got)
	}
}

func TestFormatKeywords(t *testing.T) {
	got := FormatKeywords([]string{"was", "age", "epoch", "season", "times"})
	want := "Keywords: was, age, epoch, season, times"
	if got != want {
		t.Errorf("FormatKeywords() = %q, want %q", got, want)
	}
}
