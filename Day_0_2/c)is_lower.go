package sprint

func IsLower(s string) bool {

    result := true

    for _, r := range s {
        if r >= 'a' && r <= 'z' {
        } else {
            result = false
        }
    }
    return result
}