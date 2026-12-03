package utils

func twoSum(numbers []int, target int) []int {
	l := len(numbers)
	left := 0
	right := l - 1

	//[1,2,3,4]
	for {

		sum := numbers[left] + numbers[right]

		println(left, " ", right, ":", sum)
		if sum == target {

			return []int{left + 1, right + 1}
		}

		if sum > target {
			right--
		} else {
			left++
		}

		if right == left {
			return []int{}
		}

	}

}
