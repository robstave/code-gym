package utils

import "testing"

func TestIsSubsequence(t *testing.T) {
	tests := []struct {
		name string
		s    string
		text string
		want bool
	}{
		{name: "exercise example", s: "node", text: "neetcode", want: true},
		{name: "missing character", s: "axc", text: "ahbgdc", want: false},
		{name: "wrong order", s: "aec", text: "abcde", want: false},
		{name: "identical strings", s: "abc", text: "abc", want: true},
		{name: "repeated characters in text", s: "abc", text: "aabbcc", want: true},
		{name: "empty subsequence", s: "", text: "abc", want: true},
		{name: "both empty", s: "", text: "", want: true},
		{name: "empty text", s: "a", text: "", want: false},
		{name: "subsequence longer than text", s: "abcd", text: "abc", want: false},
		{name: "repeated characters present", s: "aaa", text: "abaca", want: true},
		{name: "not enough repeated characters", s: "aaa", text: "abac", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isSubsequence(tt.s, tt.text); got != tt.want {
				t.Errorf("isSubsequence(%q, %q) = %t, want %t", tt.s, tt.text, got, tt.want)
			}
		})
	}
}
