package utils

import (
	"strings"
	"testing"
)

func TestIsPalindrome(t *testing.T) {
	testPalindrome(t, isPalindrome)
}

func TestIsPalindrome2(t *testing.T) {
	testPalindrome(t, isPalindrome2)
}

func testPalindrome(t *testing.T, palindrome func(string) bool) {
	t.Helper()

	tests := []struct {
		name string
		s    string
		want bool
	}{
		{name: "example palindrome", s: "Was it a car or a cat I saw?", want: true},
		{name: "example not palindrome", s: "tab a cat", want: false},
		{name: "only alphanumeric characters", s: "A man, a plan, a canal: Panama", want: true},
		{name: "empty string", s: "", want: true},
		{name: "only punctuation", s: ".,!", want: true},
		{name: "single character", s: "a", want: true},
		{name: "mismatched letters", s: "ab", want: false},
		{name: "case insensitive", s: "Race a car", want: false},
		{name: "numbers", s: "No lemon, no melon 12321", want: false},
		{name: "numeric palindrome", s: "1a2:2a1", want: true},
		{name: "maximum length palindrome", s: "a" + strings.Repeat("b", 998) + "a", want: true},
		{name: "maximum length non-palindrome", s: "a" + strings.Repeat("b", 998) + "c", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := palindrome(tt.s); got != tt.want {
				t.Errorf("palindrome(%q) = %t, want %t", tt.s, got, tt.want)
			}
		})
	}
}