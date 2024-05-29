package sprint

func IsLeapYear(year int) bool {
	if year % 4 == 0 {
		if year % 100 == 0 && year % 400 == 1{
			return false
		}
		return true
	} else {
	return false
}
}
