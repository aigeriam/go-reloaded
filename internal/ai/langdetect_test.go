package ai

import "testing"

func TestCountSignalsEnglishOnly(t *testing.T) {
	eng, fr := CountSignals("It was the best of times, it was the worst of times.")
	if fr != 0 {
		t.Errorf("expected 0 French signals, got %d", fr)
	}
	if eng == 0 {
		t.Errorf("expected some English signals, got 0")
	}
}

func TestDetectLanguageUnknown(t *testing.T) {
	if got := DetectLanguage(0, 0); got != "Language: Unknown" {
		t.Errorf("DetectLanguage(0,0) = %q, want Language: Unknown", got)
	}
}

func TestDetectLanguageEnglish100(t *testing.T) {
	if got := DetectLanguage(4, 0); got != "Language: English (100%)" {
		t.Errorf("got %q, want Language: English (100%%)", got)
	}
}

func TestDetectLanguageMixedWorkedExample(t *testing.T) {
	text := "the menu is in the café and the prices are à la carte"
	eng, fr := CountSignals(text)
	if eng != 6 {
		t.Errorf("engCount = %d, want 6", eng)
	}
	if fr != 3 {
		t.Errorf("frCount = %d, want 3", fr)
	}
	got := DetectLanguage(eng, fr)
	want := "Language: English (67%)"
	if got != want {
		t.Errorf("DetectLanguage(%d,%d) = %q, want %q", eng, fr, got, want)
	}
}
