package utils

import "testing"

func TestLengthOfLongestSubstring(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want int
	}{
		{name: "exercise example", s: "zxyzxyz", want: 3},
		{name: "all characters repeat", s: "xxxx", want: 1},
		{name: "empty string", s: "", want: 0},
		{name: "single character", s: "a", want: 1},
		{name: "all unique characters", s: "abcdef", want: 6},
		{name: "repeated character at end", s: "abcdeaf", want: 6},
		{name: "overlapping repeats", s: "abba", want: 2},
		{name: "repeat after a unique prefix", s: "pwwkew", want: 3},
		{name: "spaces are characters", s: "a b a", want: 3},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := lengthOfLongestSubstring(tt.s); got != tt.want {
				t.Errorf("lengthOfLongestSubstring(%q) = %d, want %d", tt.s, got, tt.want)
			}
		})
	}
}
