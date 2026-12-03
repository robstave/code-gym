package utils

import (
	"fmt"
	"testing"
)

func TestMaxArea(t *testing.T) {
	tests := []struct {
		name    string
		heights []int
		want    int
	}{
		{name: "exercise example", heights: []int{1, 7, 2, 5, 4, 7, 3, 6}, want: 36},
		{name: "equal heights", heights: []int{2, 2, 2}, want: 4},
		{name: "two bars", heights: []int{1, 3}, want: 1},
		{name: "zero heights", heights: []int{0, 0, 0}, want: 0},
		{name: "zero at edges", heights: []int{0, 4, 0, 4, 0}, want: 8},
		{name: "increasing heights", heights: []int{1, 2, 3, 4, 5}, want: 6},
		{name: "decreasing heights", heights: []int{5, 4, 3, 2, 1}, want: 6},
		{name: "tall inner bars", heights: []int{1, 8, 8, 1}, want: 8},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maxArea(tt.heights); got != tt.want {
				t.Errorf("maxArea(%v) = %d, want %d", tt.heights, got, tt.want)
			}
		})
	}
}

func Example_maxArea() {
	fmt.Println(maxArea([]int{1, 7, 2, 5, 4, 7, 3, 6}))

	// Output: 36
}