package utils

func asteroidCollisionReal(asteroids []int) []int {
	stack := make([]int, 0, len(asteroids))

	for _, ast := range asteroids {
		alive := true

		for alive && ast < 0 && len(stack) > 0 && stack[len(stack)-1] > 0 {
			top := stack[len(stack)-1]

			switch {
			case top < -ast:
				// The incoming asteroid wins and may hit another.
				stack = stack[:len(stack)-1]
			case top == -ast:
				// Both are destroyed.
				stack = stack[:len(stack)-1]
				alive = false
			default:
				// The stack's asteroid wins.
				alive = false
			}
		}

		if alive {
			stack = append(stack, ast)
		}
	}

	return stack
}
