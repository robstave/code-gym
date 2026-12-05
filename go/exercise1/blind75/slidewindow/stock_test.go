package utils

import "testing"

func TestMaxProfit(t *testing.T) {
	tests := []struct {
		name   string
		prices []int
		want   int
	}{
		{name: "exercise example", prices: []int{7, 1, 5, 3, 6, 4}, want: 5},
		{name: "best sale on final day", prices: []int{7, 2, 5, 1, 8}, want: 7},
		{name: "best single transaction", prices: []int{3, 2, 6, 5, 0, 3}, want: 4},
		{name: "decreasing prices", prices: []int{7, 6, 4, 3, 1}, want: 0},
		{name: "constant prices", prices: []int{4, 4, 4, 4}, want: 0},
		{name: "single price", prices: []int{5}, want: 0},
		{name: "empty prices", prices: []int{}, want: 0},
		{name: "nil prices", prices: nil, want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := maxProfit(tt.prices); got != tt.want {
				t.Errorf("maxProfit(%v) = %d, want %d", tt.prices, got, tt.want)
			}
		})
	}
}
