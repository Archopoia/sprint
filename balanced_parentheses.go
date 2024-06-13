package sprint

func BalancedParentheses(input string) bool {
	stack := []rune{}
	for _, char := range input {
		if char == '(' || char == '[' || char == '{' {
			stack = append(stack, char)
		} else if (char == ')' || char == ']' || char == '}') && len(stack) > 0 {
			top := stack[len(stack)-1]
			if (char == ')' && top == '(') || (char == ']' && top == '[') || (char == '}' && top == '{') {
				stack = stack[:len(stack)-1]
			} else {
				return false
			}
		} else if char == ')' || char == ']' || char == '}' {
			return false
		}
	}
	return len(stack) == 0
}