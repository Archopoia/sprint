package sprint

// ToCapitalCase function capitalizes the first letter of each word while converting the rest of the word to lowercase.
func ToCapitalCase(s string) string {
    result := ""
    currentWord := false //Allows to know if we are processing a word (sequence of letters)
    for _, v := range s { //iterate through s
        if (v >= 'a' && v <= 'z') || (v >= 'A' && v <= 'Z') { // (1) IF the value is lowercase OR if the value is uppercase (i.e a letter)
            if !currentWord { // AND if currentWord is false, which means we are starting a new word.
                if v >= 'a' && v <= 'z' { // AND if v is only a lowercase
                    v -= 32 // turn it into an Uppercase
                }
                currentWord = true //after capitalized, turn it to true, when it is true, this means we are in the middle of a word, so we keep it as it is.
            }
        } else { // (2) IF it's not a letter (basically)
            currentWord = false //we do no longer process a word
        }
        result += string(v) // Regardless of whether it is a letter or not, we append the character to the result
    }
    return result
}
//By resetting currentWord to false when encountering non-letter characters, we ensure that the capitalization behavior applies only to the start of each word. This prevents unintended capitalization within words or after non-letter characters.




// func ToCapitalCase(s string) string {
//     result := ""
//     inword := false
//     for _, v := range s {

//         if !inword && v >= 'a' && v <= 'z' {
//             // check the start of the new word if its lower then change to cap
//             //change inword to true [mid of word]
//             v = v - 32
//             result += string(v)
//             inword = true

//         } else if !inword && v >= 'A' && v <= 'Z' {
//             // check the start of the new word if its cap then as cap
//             //change inword to true [mid of word]
//             result += string(v)
//             inword = true

//         } else if inword && v >= 'A' && v <= 'Z' {
//             // check the mid of the word if its cap then change to lower
//             // change inword to false [begining of new word]
//             v = v + 32
//             result += string(v)

//         } else if inword && v >= 'a' && v <= 'z' {
//             //check the mid of the word if its lower then keep as lower
//             // change inword to false [begining of new word]
//             result += string(v)

//         } else if v >= '0' && v <= '9' {
//             // check to return the number as it is
//             //make sure what comes after lower case
//             result += string(v)
//             inword = true

//         } else {
//             //default keep any secial char
//             result += string(v)
//             inword = false
//         }
//     }
//     return result
// }