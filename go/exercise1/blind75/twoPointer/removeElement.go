package utils

func removeElement2(nums []int, val int) int {

	last := 0

	// 3 4 3 2

	for i := range nums {

		if nums[i] != val {
			nums[i], nums[last] = nums[last], nums[i]
			last++
		}
	}
	return last

}
