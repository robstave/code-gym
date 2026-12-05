package utils

import (
	"fmt"
	"slices"
	"testing"
)

func TestAsteroidCollision(t *testing.T) {
	tests := []struct {
		name      string
		asteroids []int
		want      []int
	}{
		{name: "chain after equal collision", asteroids: []int{2, 4, -4, -1}, want: []int{2}},
		{name: "same direction", asteroids: []int{5, 5}, want: []int{5, 5}},
		{name: "larger right-moving survives", asteroids: []int{7, -3, 9}, want: []int{7, 9}},
		{name: "equal sizes destroy both", asteroids: []int{8, -8}, want: []int{}},
		{name: "larger left-moving survives", asteroids: []int{3, -7}, want: []int{-7}},
		{name: "moving apart", asteroids: []int{-2, 3}, want: []int{-2, 3}},
		{name: "left-moving destroys multiple", asteroids: []int{1, 2, 3, -4}, want: []int{-4}},
		{name: "chain ends in equal collision", asteroids: []int{4, 2, -4}, want: []int{}},
		{name: "survivors retain order", asteroids: []int{-3, 5, 2, -4, 6}, want: []int{-3, 5, 6}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := asteroidCollision(tt.asteroids); !slices.Equal(got, tt.want) {
				t.Errorf("asteroidCollision(%v) = %v, want %v", tt.asteroids, got, tt.want)
			}
		})
	}
}

func Example_asteroidCollision() {
	fmt.Println(asteroidCollision([]int{2, 4, -4, -1}))

	// Output: [2]
}

func TestAsteroidCollisionReal(t *testing.T) {
	tests := []struct {
		name      string
		asteroids []int
		want      []int
	}{
		{name: "chain after equal collision", asteroids: []int{2, 4, -4, -1}, want: []int{2}},
		{name: "same direction", asteroids: []int{5, 5}, want: []int{5, 5}},
		{name: "larger right-moving survives", asteroids: []int{7, -3, 9}, want: []int{7, 9}},
		{name: "equal sizes destroy both", asteroids: []int{8, -8}, want: []int{}},
		{name: "larger left-moving survives", asteroids: []int{3, -7}, want: []int{-7}},
		{name: "moving apart", asteroids: []int{-2, 3}, want: []int{-2, 3}},
		{name: "left-moving destroys multiple", asteroids: []int{1, 2, 3, -4}, want: []int{-4}},
		{name: "chain ends in equal collision", asteroids: []int{4, 2, -4}, want: []int{}},
		{name: "survivors retain order", asteroids: []int{-3, 5, 2, -4, 6}, want: []int{-3, 5, 6}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := asteroidCollisionReal(tt.asteroids); !slices.Equal(got, tt.want) {
				t.Errorf("asteroidCollision(%v) = %v, want %v", tt.asteroids, got, tt.want)
			}
		})
	}
}

func Example_asteroidCollisionReal() {
	fmt.Println(asteroidCollisionReal([]int{2, 4, -4, -1}))

	// Output: [2]
}
