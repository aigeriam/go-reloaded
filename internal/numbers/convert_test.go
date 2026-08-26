package numbers

import "testing"


func TestHexToDecimal (t *testing.T) {
	// cases is a slice (not an array) of anonymous structs.
	cases := []struct {
		in string
		want string
	}{
		{"1E", "30"},
		{"2A", "42"},
		{"0", "0"},
		{"ff", "255"},

	}
	for _, c :=range cases {
		got, err:=HexToDecimal(c.in)
		if err !=nil{
			t.Fatalf("HexToDecimal(%q) returned error: %v", c.in, err)		}
		if got !=c.want{
			t.Errorf("HexToDecimal(%q) = %q, want %q", c.in, got, c.want)

		}

	}
}
func TestInvalidInput(t *testing.T) {
	if _, err := HexToDecimal("ZZZ"); err == nil {
		t.Error("expected error for invalid hex input")
	}
	if _, err := BinToDecimal("2"); err == nil {
		t.Error("expected error for invalid binary input")
	}
}
