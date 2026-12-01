package cli

import "testing"

// TestLexicographicLessCaseAndUnicode pins how lexicographicLess orders
// strings that differ in case after the first rune, and non-ASCII letters:
// letters compare case-insensitively rune by rune, and on a tie the rune
// with the lower code point (upper case for ASCII) sorts first.
func TestLexicographicLessCaseAndUnicode(t *testing.T) {
	cases := []struct {
		i, j string
		want bool
	}{
		{"aB", "ab", true},
		{"ab", "aB", false},
		{"aB", "ac", true},
		{"Éa", "éb", true},
		{"éa", "Éa", false},
		{"é", "f", false},
		{"ä", "b", false},
	}
	for _, c := range cases {
		if got := lexicographicLess(c.i, c.j); got != c.want {
			t.Errorf("lexicographicLess(%q, %q) = %v, want %v", c.i, c.j, got, c.want)
		}
	}
}
