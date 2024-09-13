package sprint

// import "fmt"

func IntVsFloat(i int, f float32) string {
	if float32(i) > f {
		return "Integer"
	} else if float32(i) < f {
		return "Float"
	} else {
		return "Same"
	}
}


// 	iflo := float32(i)
// 	fint := int(f)

// 	if i > fint {
// 		return "Integer"
// 	}
// 	if i < fint {
// 		return "Float"
// 	}
// 	if iflo < f {
// 		return "Float"
// 	}
// 	if iflo > f {
// 		return "Integer"
// 	}
// 	return "Same"
// }

// func main() {
// 	fmt.Println(IntVsFloat(5, 5.0))
// 	fmt.Println(IntVsFloat(-2, -2.0))
// 	fmt.Println(IntVsFloat(-3, -3.5))
// 	fmt.Println(IntVsFloat(-3, -2.5))
// 	fmt.Println(IntVsFloat(3, 3.5))
// 	fmt.Println(IntVsFloat(3, 2.5))
// }
