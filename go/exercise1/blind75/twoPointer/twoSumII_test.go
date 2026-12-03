package utils

import (
	"reflect"
	"testing"
)

func TestTwoSum(t *testing.T) {
	longNumbers := make([]int, 30000)
	for i := 0; i < len(longNumbers)-2; i++ {
		longNumbers[i] = -1000
	}
	longNumbers[len(longNumbers)-1] = 1000

	tests := []struct {
		name    string
		numbers []int
		target  int
		want    []int
	}{
		{name: "example", numbers: []int{1, 2, 3, 4}, target: 3, want: []int{1, 2}},
		{name: "minimum length", numbers: []int{2, 7}, target: 9, want: []int{1, 2}},
		{name: "first and last", numbers: []int{1, 3, 4, 8}, target: 9, want: []int{1, 4}},
		{name: "middle pair", numbers: []int{1, 2, 5, 9}, target: 7, want: []int{2, 3}},
		{name: "last pair", numbers: []int{1, 2, 4, 8}, target: 12, want: []int{3, 4}},
		{name: "negative numbers", numbers: []int{-8, -3, 1, 6}, target: -11, want: []int{1, 2}},
		{name: "mixed signs and zero", numbers: []int{-7, -2, 0, 3, 8}, target: 1, want: []int{1, 5}},
		//{name: "maximum length", numbers: longNumbers, target: 1000, want: []int{29999, 30000}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := twoSum(tt.numbers, tt.target); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("twoSum(..., %d) = %v, want %v", tt.target, got, tt.want)
			}
		})
	}
}
