package prices

import "testing"

func TestParseHundredths(t *testing.T) {
	good := map[string]int64{"17.06": 1706, "17.6": 1760, "120": 12000, "-0.5": -50, "0": 0, "-3.01": -301}
	for in, want := range good {
		if got, err := ParseHundredths(in); err != nil || got != want {
			t.Errorf("ParseHundredths(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"", "abc", "1.234", "1.", ".5", "1e3"} {
		if _, err := ParseHundredths(in); err == nil {
			t.Errorf("ParseHundredths(%q) accepted bad input", in)
		}
	}
}
