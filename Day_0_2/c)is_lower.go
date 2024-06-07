package sprint

func IsLower(s string) bool {

    result := true

    for _, v := range s {
        if v >= 'a' && v <= 'z' {
        } else {
            result = false
        }
    }
    return result
}