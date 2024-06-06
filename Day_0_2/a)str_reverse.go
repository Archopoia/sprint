package sprint

func StrReverse(s string) string {
    var newS string                      // Step 1: Initialize an empty string 'newS'
    for i := len(s) - 1; i >= 0; i-- {  // Step 2: Loop from the end of the string down to the beginning
        newS += string(s[i])             // Step 3: Append each character to 'newS'
    }
    return newS                          // Step 4: Return the reversed string
}


