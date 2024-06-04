
package sprint

func StrLength(s string) []int {
runes := len([]rune(s)) //counting runes
bytes := len(s) //counting bytes
//runesInt:= int(runes) //turning runes to int
var result []int
result = append(result, runesInt, bytes)
return result
}