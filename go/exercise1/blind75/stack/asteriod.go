package utils

func isCollision(a, b int) bool {
	if a > 0 && b < 0 {
		return true
	}
	return false
}

func getAbs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}
func calcCollision(a, b int) int {

	if getAbs(a) > getAbs(b) {
		return a
	} else if getAbs(a) < getAbs(b) {
		return b
	}
	return 0

}

func asteroidCollision(asteroids []int) []int {

	stack := make([]int, 0)

	for _, ast := range asteroids {

		result := ast
		//	println("ast:", result, ", len", len(stack))
		if len(stack) > 0 {
			//
			for len(stack) > 0 && isCollision(stack[len(stack)-1], result) && result != 0 {
				top := stack[len(stack)-1]
				result = calcCollision(top, ast)
				//		println("colliston:", top, ":", ast, "=", result)
				stack = stack[:len(stack)-1] //pop
			}

		}
		if result != 0 {
			//println("push:", result)

			stack = append(stack, result)
		}
		//fmt.Println("stack:", stack)

	}
	return stack
}

//: asteroids = [2,4,-4,-1]

//Output: [2]
