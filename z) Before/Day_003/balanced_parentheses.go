package sprint

func BalancedParentheses(input string) bool {
	// Initialize a stack to keep track of opening parentheses
	stack := []rune{}

	// Loop through each character in the input string
	for _, char := range input {
		// If the character is an opening parenthesis, push it onto the stack
		if char == '(' || char == '[' || char == '{' {
			stack = append(stack, char)
		} else if char == ')' || char == ']' || char == '}' {
			// If the character is a closing parenthesis, check if the stack is empty
			if len(stack) == 0 {
				return false
			}
			// Pop the top element from the stack
			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			// Check if the popped element matches the current closing parenthesis
			if (char == ')' && top != '(') || (char == ']' && top != '[') || (char == '}' && top != '{') {
				return false
			}
		}
	}
	// If the stack is empty, all parentheses are balanced
	return len(stack) == 0
}