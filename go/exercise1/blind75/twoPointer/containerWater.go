package utils

func maxArea(heights []int) int {

	l := 0
	r := len(heights) - 1
	w := r
	maxArea := 0

	for l <= r {
		lh := heights[l]
		rh := heights[r]

		minHt := min(lh, rh)
		area := minHt * w
		if area > maxArea {
			maxArea = area
		}

		if lh < rh {
			l++
		} else {
			r--
		}
		w--

	}

	return maxArea
}
