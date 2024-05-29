package sprint

// import "fmt"

func IntVsFloat(i int, f float32) string {
	iflo := float32(i)
	fint := int(f)

	if i > fint {
		return "Integer"
	}
	if i < fint {
		return "Float"
	}
	if iflo < f {
		return "Float"
	}
	if iflo > f {
		return "Integer"
	}
	return "same"
}

// func sprint() {
// 	fmt.Println(IntVsFloat(1, 3))
// 	fmt.Println(IntVsFloat(3, 1))
// 	fmt.Println(IntVsFloat(3, 3))
// }
