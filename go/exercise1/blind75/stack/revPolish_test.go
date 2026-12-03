package utils

import (
	"fmt"
	"testing"
)

func TestEvalRPN(t *testing.T) {
	tests := []struct {
		name   string
		tokens []string
		want   int
	}{
		{name: "exercise example", tokens: []string{"1", "2", "+", "3", "*", "4", "-"}, want: 5},
		{name: "single negative operand", tokens: []string{"-7"}, want: -7},
		{name: "subtraction order", tokens: []string{"3", "7", "-"}, want: -4},
		{name: "division order", tokens: []string{"12", "3", "/"}, want: 4},
		{name: "positive division truncates", tokens: []string{"7", "3", "/"}, want: 2},
		{name: "negative division truncates toward zero", tokens: []string{"-7", "3", "/"}, want: -2},
		{name: "multiple intermediate results", tokens: []string{"2", "3", "+", "4", "5", "-", "*"}, want: -5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := evalRPN(tt.tokens); got != tt.want {
				t.Errorf("evalRPN(%v) = %d, want %d", tt.tokens, got, tt.want)
			}
		})
	}
}

func Example_evalRPN() {
	tokens := []string{"1", "2", "+", "3", "*", "4", "-"}
	fmt.Println(evalRPN(tokens))

	// Output: 5
}