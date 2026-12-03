package utils

import (
	"fmt"
	"slices"
	"testing"
)

func TestDailyTemperatures(t *testing.T) {
	temperatures := []int{30, 38, 30, 36, 35, 40, 28}
	want := []int{1, 4, 1, 2, 1, 0, 0}

	if got := dailyTemperatures(temperatures); !slices.Equal(got, want) {
		t.Errorf("dailyTemperatures(%v) = %v, want %v", temperatures, got, want)
	}
}

func Example_dailyTemperatures() {
	temperatures := []int{30, 38, 30, 36, 35, 40, 28}
	fmt.Println(dailyTemperatures(temperatures))

	// Output: [1 4 1 2 1 0 0]
}
