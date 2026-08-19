package grammar

import "testing"

func TestFixArticles(t *testing.T) { if got := FixArticles("a apple and an pear"); got != "an apple and a pear" { t.Fatalf("FixArticles() = %q", got) } }