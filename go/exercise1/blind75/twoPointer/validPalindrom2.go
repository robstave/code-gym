package utils

import (
	"regexp"
	"strings"
	"unicode"
)

func cleanString(s string) string {
	s = strings.ToLower(s)
	//builder := strings.Builder{}

	result := ""

	for _, char := range s {

		if unicode.IsLetter(char) || unicode.IsNumber(char) {
			result += string(char)
		}
	}

	return result

}

func isPalindrome2(s string) bool {

	s = cleanString(s)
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
