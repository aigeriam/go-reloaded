package cases

import (
	"reflect"
	"testing"
)

func TestToUpper(t *testing.T) {
	if got := ToUpper("go"); got != "GO" {
		t.Errorf("ToUpper(go) = %q, want GO", got)
	}
}

func TestToLower(t *testing.T) {
	if got := ToLower("SHOUTING"); got != "shouting" {
		t.Errorf("ToLower(SHOUTING) = %q, want shouting", got)
	}
}

func TestToCapitalized(t *testing.T) {
	cases := map[string]string{
		"fOOLISH": "Foolish",
		"bridge":  "Bridge",
		"NYC":     "Nyc",
	}
	for in, want := range cases {
		if got := ToCapitalized(in); got != want {
			t.Errorf("ToCapitalized(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestApplyToLastN(t *testing.T) {
	words := []string{"this", "is", "so", "exciting"}
	ApplyToLastN(words, 2, ToUpper)
	want := []string{"this", "is", "SO", "EXCITING"}
	if !reflect.DeepEqual(words, want) {
		t.Errorf("ApplyToLastN got %v, want %v", words, want)
	}
}

func TestApplyToLastNClamps(t *testing.T) {
	words := []string{"a", "b"}
	ApplyToLastN(words, 10, ToUpper)
	want := []string{"A", "B"}
	if !reflect.DeepEqual(words, want) {
		t.Errorf("ApplyToLastN got %v, want %v", words, want)
	}
}
