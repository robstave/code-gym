package utils

import (
	"regexp"
	"strings"
)

func isPalindrome(s string) bool {

	s = strings.ToLower(s)

	// Compile regex to match any character that is NOT a letter or digit
	re := regexp.MustCompile(`[^a-zA-Z0-9]+`)
	// Replace all matches with an empty string
	s = re.ReplaceAllString(s, "")

	for i := 0; i <= len(s)/2-1; i++ {
		if s[i] != s[len(s)-i-1] {
			return false
		}
	}

	return true
}

// unicode.IsLetter(char) too
