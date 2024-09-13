package sprint

func FromRoman(s string) int {
    romanToInt := map[byte]int{
        'I': 1,
        'V': 5,
        'X': 10,
        'L': 50,
        'C': 100,
        'D': 500,
        'M': 1000,
    }

    total := 0
    for i := 0; i < len(s); i++ {
        current := romanToInt[s[i]]
        if i+1 < len(s) && current < romanToInt[s[i+1]] {
            total -= current
        } else {
            total += current
        }
    }
    return total
}