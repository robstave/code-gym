package utils

import (
	"fmt"
	"slices"
	"sort"
	"testing"
)

func TestRemoveElement(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		val  int
		want []int
	}{
		{name: "multiple occurrences", nums: []int{3, 2, 2, 3}, val: 3, want: []int{2, 2}},
		{name: "value absent", nums: []int{1, 2, 3}, val: 4, want: []int{1, 2, 3}},
		{name: "all values removed", nums: []int{2, 2, 2}, val: 2, want: []int{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			k := removeElement(tt.nums, tt.val)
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

func Example_removeElement() {
	nums := []int{1, 3, 5, 6, 7, 8}
	k := removeElement(nums, 6)
	sort.Ints(nums[:k])
	fmt.Println(k, nums[:k])

	// Output: 5 [1 3 5 7 8]
}
func Example_removeElement2() {
	nums := []int{3, 2, 2, 3}
	k := removeElement(nums, 2)
	sort.Ints(nums[:k])
	fmt.Println(k, nums[:k])

	// Output: 5 [1 3 5 7 8]
}
