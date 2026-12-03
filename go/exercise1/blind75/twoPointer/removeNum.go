package utils

func removeElement(nums []int, val int) int {

	l := len(nums)
	k := l

	left := 0
	right := l - 1

	for {

		if nums[left] == val {
			nums[left], nums[right] = nums[right], nums[left]
			right--
			k--

		} else {
			left++
		}

		if left == right {
			return k
		}
	}
}
