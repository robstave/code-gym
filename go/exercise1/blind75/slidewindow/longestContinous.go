package utils

func lengthOfLongestSubstring(s string) int {

	n := len(s)

	if n == 0 {
		return 0
	}
	myMap := make(map[byte]bool)

	maxLen := 1

	i, j := 0, 0

	for i < n && j < n {

		val, _ := myMap[s[j]]

		if !val {
			// not there...add it
			myMap[s[j]] = true
			j++
			maxLen = max(j-i, maxLen)
		} else {
			// pull the rear window up and remove
			myMap[s[i]] = false
			i++

		}

	}

	return maxLen
}
