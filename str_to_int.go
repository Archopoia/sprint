package sprint

func StrToInt(s string) int {
	result := 0
	sign := 1
	started := false

	for i := 0; i < len(s); i++ {
		ch := s[i]

		if !started && ch == ' ' {
			continue
		}

		if ch == '-' || ch == '+' {
			if started {
				return 0
			}
			started = true
			if ch == '-' {
				sign = -1
			}
			continue
		}

		if ch < '0' || ch > '9' {
			if !started {
				return 0
			}
			break
		}

		started = true
		result = result*10 + int(ch-'0')
	}

	return sign * result
}