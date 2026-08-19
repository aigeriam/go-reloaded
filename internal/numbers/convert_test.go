package numbers

import "testing"

func TestConvert(t *testing.T) { if got := Convert("One apple and ten pears"); got != "1 apple and 10 pears" { t.Fatalf("Convert() = %q", got) } }