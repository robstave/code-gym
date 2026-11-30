package utils

import (
	"strings"
	"testing"
)

func TestIsValid(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want bool
	}{
		{name: "single pair", s: "[]", want: true},
		{name: "nested pairs", s: "([{}])", want: true},
		{name: "incorrect closing order", s: "[(])", want: false},
		{name: "adjacent pairs", s: "()[]{}", want: true},
		{name: "mixed nesting and adjacency", s: "{[()()]}", want: true},
		{name: "mismatched type", s: "(]", want: false},
		{name: "missing closing bracket", s: "(()", want: false},
		{name: "missing opening bracket", s: "())", want: false},
		{name: "closing bracket first", s: ")(", want: false},
		{name: "single opening bracket", s: "(", want: false},
		{name: "single closing bracket", s: "]", want: false},
		{name: "maximum length nested", s: strings.Repeat("(", 500) + strings.Repeat(")", 500), want: true},
		{name: "maximum length unmatched", s: strings.Repeat("(", 1000), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isValid(tt.s); got != tt.want {
				t.Errorf("isValid(%q) = %t, want %t", tt.s, got, tt.want)
			}
		})
	}
}
