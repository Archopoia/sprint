package sprint

func ToRoman(num int) string {
    if num < 1 || num > 3999 {
        return "Invalid input"
    }

    result := ""
    numerals := map[int]string{
        1: "I", 4: "IV", 5: "V", 9: "IX", 10: "X",
        40: "XL", 50: "L", 90: "XC", 100: "C",
        400: "CD", 500: "D", 900: "CM", 1000: "M",
    }

    for value, numeral := range numerals {
        for num >= value {
            result += numeral
            num -= value
        }
    }

    return result
}