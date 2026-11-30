package utils

// ([{}])
import "strings"

func isValid(s string) bool {
	items := strings.Split(s, "")

	stack := []string{}

	for _, r := range items {

		switch r {
		case "[", "(", "{":

			stack = append(stack, r)

		case "]", "}", ")":
			l := len(stack)
			if l == 0 {
				return false
			}

			// check last
			last := stack[l-1]

			if last == "[" && r == "]" ||
				last == "(" && r == ")" ||
				last == "{" && r == "}" {

				// pop

				stack = stack[:l-1]

			} else {
				return false
			}

		}

	}

	return len(stack) == 0

}
