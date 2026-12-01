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
	{"Ab", "aB", true},
	{"aB", "Ab", false},
	{"abC", "abc", true},
	{"abc", "abC", false},
	{"aBc", "abd", true},
	{"abd", "aBc", false},
	{"aB", "abc", true},
	{"abc", "aB", false},
	// non-ASCII letters
	{"É", "é", true},
	{"é", "É", false},
	{"é", "é", false},
	{"ä", "é", true},
	{"é", "ä", false},
	{"Ä", "é", true},
	{"é", "Ä", false},
	{"z", "ä", true},
	{"ä", "z", false},
	{"a", "Ä", true},
	{"Ä", "a", false},
	{"É", "e", false},
	{"e", "É", true},
	{"aÉ", "aé", true},
	{"aé", "aÉ", false},
	{"Éa", "éb", true},
	{"éb", "Éa", false},
}

func TestLexicographicLess(t *testing.T) {
	for _, test := range lexicographicLessTests {
		actual := lexicographicLess(test.i, test.j)
		assert.Equal(t, test.expected, actual)
	}
}
