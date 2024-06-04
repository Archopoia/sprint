package sprint

func BalanceOut(arr []bool) []bool {
    var result []bool
    Ts := 0
    Fs := 0
    // Append the existing elements to the result - That's what I missed
    result = append(result, arr...)

    // Count the number of true and false values in the array
    for _, value := range arr {
        if value { // This is equivalent to if value == true
            Ts++
        } else {
            Fs++
        }
    }


    // Calculate the difference and append the appropriate number of true or false values
    if Ts > Fs {
        toAdd := Ts - Fs
        for i := 0; i < toAdd; i++ {
            result = append(result, false)
        }
    } else {
        toAdd := Fs - Ts
        for i := 0; i < toAdd; i++ {
            result = append(result, true)
        }
    }

    return result
}