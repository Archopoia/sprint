package sprint

func ToRoman(num int) string {
    if num < 1 || num > 3999 {
        return "Invalid input"
    }

    // Variable to store the result
    result := ""

    // Array of structs for Roman numeral mapping in descending order
    numerals := []struct{
        Value int
        Symbol string
    }{
        {1000, "M"}, {900, "CM"}, {500, "D"}, {400, "CD"},
        {100, "C"}, {90, "XC"}, {50, "L"}, {40, "XL"},
        {10, "X"}, {9, "IX"}, {5, "V"}, {4, "IV"}, {1, "I"},
    }

    // Iterate over the numeral mappings
    for _, numeral := range numerals {
        // Append the Roman symbols to result while reducing the num
        for num >= numeral.Value {
            result += numeral.Symbol
            num -= numeral.Value
        }
    }

    return result
}
