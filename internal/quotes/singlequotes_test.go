package quotes

import "testing"

func TestNormalizeSingleQuotes(t *testing.T) { if got := NormalizeSingleQuotes("'hello' 'world'"); got != "‘hello’ ‘world’" { t.Fatalf("NormalizeSingleQuotes() = %q", got) } }