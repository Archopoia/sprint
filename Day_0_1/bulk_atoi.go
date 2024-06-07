package sprint

//inputs a slice of string "arr" to get a slice of int after applying StrtoInt to each string from the input slice
func BulkAtoi(arr []string) []int {
	var result []int //used to store the converted int
	for _, str := range arr { //iterates over each string in "arr"
		result = append(result, StrToInt(str)) //applies StI to each strings and appends the product to the "result" slice
	}
	return result
}

func StrToInt(s string) int {
	result := 0
	sign := 1
	started := false

	for i := 0; i < len(s); i++ {

		if !started && s[i] == ' ' {
			continue
		}

		if s[i] == '-' || s[i] == '+' {
			if started {
				return 0
			}
			started = true
			if s[i] == '-' {
				sign = -1
			}
			continue
		}

		if s[i] < '0' || s[i] > '9' {
			if !started {
				return 0
			}
			break
		}

		started = true
		result = result*10 + int(s[i]-'0')
	}

	return sign * result
}



// Processing each element in the input array:

// First Element: "8"

// StrToInt("8") is called.
// Initial state: result = 0, sign = 1, started = false.
// Loop iteration:
// i = 0, ch = '8'
// '8' is a digit. result = result*10 + int('8' - '0') = 0*10 + 8 = 8.
// started = true.
// End of loop. sign * result = 1 * 8 = 8.
// StrToInt("8") returns 8.
// 8 is appended to result in BulkAtoi.

// Second Element: "kood"

// StrToInt("kood") is called.
// Initial state: result = 0, sign = 1, started = false.
// Loop iteration:
// i = 0, ch = 'k'
// 'k' is not a digit. started is false, so return 0.
// StrToInt("kood") returns 0.
// 0 is appended to result in BulkAtoi.

// Third Element: "-13"

// StrToInt("-13") is called.
// Initial state: result = 0, sign = 1, started = false.
// Loop iteration:
// i = 0, ch = '-'
// '-' is a sign. sign = -1, started = true.
// i = 1, ch = '1'
// '1' is a digit. result = result*10 + int('1' - '0') = 0*10 + 1 = 1.
// i = 2, ch = '3'
// '3' is a digit. result = result*10 + int('3' - '0') = 1*10 + 3 = 13.
// End of loop. sign * result = -1 * 13 = -13.
// StrToInt("-13") returns -13.
// -13 is appended to result in BulkAtoi.
