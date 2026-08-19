package punct

import "testing"

func TestNormalizeSpacing(t *testing.T) { if got := NormalizeSpacing("  Hello   world !  "); got != "Hello world!" { t.Fatalf("NormalizeSpacing() = %q", got) } }