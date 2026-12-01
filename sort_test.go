package cli

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

var lexicographicLessTests = []struct {
	i        string
	j        string
	expected bool
}{
	{"", "a", true},
	{"a", "", false},
	{"a", "a", false},
	{"a", "A", false},
	{"A", "a", true},
	{"aa", "a", false},
	{"a", "aa", true},
	{"a", "b", true},
	{"a", "B", true},
	{"A", "b", true},
	{"A", "B", true},
	// case differences after the first letter
	{"aB", "ab", true},
	{"ab", "aB", false},
	{"aB", "aB", false},
	{"aB", "ac", true},
	{"ab", "aC", true},
	{"aC", "ab", false},
	{"abC", "abc", true},
	{"abc", "abC", false},
	{"aBc", "abC", true},
	{"abC", "aBc", false},
	// non-ASCII letters
	{"É", "é", true},
	{"é", "É", false},
	{"é", "é", false},
	{"É", "É", false},
	{"e", "é", true},
	{"é", "e", false},
	{"E", "é", true},
	{"é", "f", false},
	{"f", "é", true},
	{"É", "f", false},
	{"ä", "é", true},
	{"é", "ä", false},
	{"Ä", "é", true},
	{"é", "Ä", false},
	{"ä", "Ä", false},
	{"Ä", "ä", true},
	{"ä", "Z", false},
	{"Z", "ä", true},
	{"aÉ", "aé", true},
	{"aé", "aÉ", false},
	{"Éa", "éa", true},
	{"éa", "Éa", false},
}

func TestLexicographicLess(t *testing.T) {
	for _, test := range lexicographicLessTests {
		actual := lexicographicLess(test.i, test.j)
		assert.Equal(t, test.expected, actual, "lexicographicLess(%q, %q)", test.i, test.j)
	}
}
