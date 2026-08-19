package cases

import "testing"

func TestSentenceCase(t *testing.T) { if got := SentenceCase("hELLO WORLD. HOW ARE YOU?"); got != "Hello world. How are you?" { t.Fatalf("SentenceCase() = %q", got) } }