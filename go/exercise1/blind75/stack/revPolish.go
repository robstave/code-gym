package utils

import (
	"fmt"
	"strconv"
)

//Input: tokens = ["1","2","+","3","*","4","-"]

//Output: 5

func popAsInt(s []int) ([]int, int) {
	val := s[len(s)-1]
	return s[:len(s)-1], val
}

func evalRPN(tokens []string) int {

	stack := []int{}

	for _, token := range tokens {
		//fmt.Println("stack", stack, ":", token)
		switch token {

		case "+", "-", "*", "/":
			var result int
			var a int
			var b int
			stack, b = popAsInt(stack)
			stack, a = popAsInt(stack)

			//fmt.Println("stack preop", stack, ":", token)

			switch token {
			case "+":
				result = a + b
			case "-":
				result = a - b
			case "*":
				result = a * b
			default:
				result = a / b
			}

			stack = append(stack, result)
			//fmt.Println("stack post", stack, ":", token)

		default:
			integer, err := strconv.Atoi(token)
			if err == nil {
				stack = append(stack, integer)

			} else {
				fmt.Println("invalid")
			}
		}

	}

	return stack[0]

}
