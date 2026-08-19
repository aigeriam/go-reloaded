package pipeline

import "testing"

func TestRefresh(t *testing.T) {
	input := "  hELLO   world !  a apple with one pear.  "
	want := "Hello world! An apple with 1 pear."
	if got := Refresh(input); got != want { t.Fatalf("Refresh() = %q, want %q", got, want) }
}