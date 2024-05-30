package sprint


func AlphaNumber(n int) string {
	if n == 0 {
		return "0"
	}

	var str string
	isNegative := false
	if n < 0 {
		isNegative = true
		n = -n
	}

	for n > 0 {
		digit := n % 10
		str = string('0' + digit) + str
		n = n / 10
	}

	if isNegative {
		str = "-" + str
	}

	return str
}