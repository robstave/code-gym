package utils

import (
	"slices"
	"sort"
	"testing"
)

func TestRemoveElementCases(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		val  int
		want []int
	}{
		{name: "first example", nums: []int{3, 2, 2, 3}, val: 3, want: []int{2, 2}},
		{name: "second example", nums: []int{0, 1, 2, 2, 3, 0, 4, 2}, val: 2, want: []int{0, 0, 1, 3, 4}},
		{name: "empty input", nums: []int{}, val: 1, want: []int{}},
		{name: "value absent", nums: []int{1, 2, 3}, val: 4, want: []int{1, 2, 3}},
		{name: "all elements removed", nums: []int{2, 2, 2}, val: 2, want: []int{}},
		{name: "single element removed", nums: []int{5}, val: 5, want: []int{}},
		{name: "single element retained", nums: []int{5}, val: 4, want: []int{5}},
		{name: "remove zero", nums: []int{0, 1, 0, 2}, val: 0, want: []int{1, 2}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			k := removeElement2(tt.nums, tt.val)
			if k != len(tt.want) {
				t.Fatalf("removeElement returned %d, want %d", k, len(tt.want))
			}
			got := tt.nums[:k]
			sort.Ints(got)
			if !slices.Equal(got, tt.want) {
				t.Errorf("remaining elements = %v, want %v", got, tt.want)
			}
		})
	}
}
