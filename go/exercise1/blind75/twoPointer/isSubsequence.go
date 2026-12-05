package utils

func isSubsequence(s string, t string) bool {

	pointer1 := 0
	l := len(s)
	if l == 0 {
		return true
	}

	for pointer2 := range t {

		v := t[pointer2]
		if v == s[pointer1] {
			pointer1++
			if pointer1 == l {
				return true
			}
		}

	}
	return pointer1 == l

}
