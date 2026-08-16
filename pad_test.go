package pad

import "testing"

func TestPad(t *testing.T) {
	if got := PadRight("ab", '*', 5); got != "ab***" {
		t.Errorf("PadRight=%q", got)
	}
	if got := PadLeft("ab", '*', 5); got != "***ab" {
		t.Errorf("PadLeft=%q", got)
	}
	if got := PadCenter("ab", '*', 6); got != "**ab**" {
		t.Errorf("PadCenter=%q", got)
	}
	if got := PadRight("abcdef", '*', 4); got != "abcdef" {
		t.Errorf("PadRight no shrink=%q", got)
	}
}
