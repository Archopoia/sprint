package sprint

func SortIntegerTable(table []int) []int {
	n := len(table) //This is the length of the slice
	for i := 0; i < n-1; i++ { // runs until the slice's length. In effect for the 1st (i=0), then 2nd (i=1), etc. column...
		for j := 0; j < n-i-1; j++ { // it compares it with EVERY other numbers
			if table[j] > table[j+1] {//and if it is still greater than the next one...
				table[j], table[j+1] = table[j+1], table[j]//it pushes it by one step
			}
		}
	}
	return table
}



// Step-by-Step Bubble Sort Process
// First Pass (i = 0)
// Compare table[0] (5) and table[1] (4), swap them because 5 > 4.
// table = [4, 5, 3, 2, 1, 0]
// Compare table[1] (5) and table[2] (3), swap them because 5 > 3.
// table = [4, 3, 5, 2, 1, 0]
// Compare table[2] (5) and table[3] (2), swap them because 5 > 2.
// table = [4, 3, 2, 5, 1, 0]
// Compare table[3] (5) and table[4] (1), swap them because 5 > 1.
// table = [4, 3, 2, 1, 5, 0]
// Compare table[4] (5) and table[5] (0), swap them because 5 > 0.
// table = [4, 3, 2, 1, 0, 5]
// Second Pass (i = 1)
// Compare table[0] (4) and table[1] (3), swap them because 4 > 3.
// table = [3, 4, 2, 1, 0, 5]
// Compare table[1] (4) and table[2] (2), swap them because 4 > 2.
// table = [3, 2, 4, 1, 0, 5]
// Compare table[2] (4) and table[3] (1), swap them because 4 > 1.
// table = [3, 2, 1, 4, 0, 5]
// Compare table[3] (4) and table[4] (0), swap them because 4 > 0.
// table = [3, 2, 1, 0, 4, 5]
// Third Pass (i = 2)
// Compare table[0] (3) and table[1] (2), swap them because 3 > 2.
// table = [2, 3, 1, 0, 4, 5]
// Compare table[1] (3) and table[2] (1), swap them because 3 > 1.
// table = [2, 1, 3, 0, 4, 5]
// Compare table[2] (3) and table[3] (0), swap them because 3 > 0.
// table = [2, 1, 0, 3, 4, 5]
// Fourth Pass (i = 3)
// Compare table[0] (2) and table[1] (1), swap them because 2 > 1.
// table = [1, 2, 0, 3, 4, 5]
// Compare table[1] (2) and table[2] (0), swap them because 2 > 0.
// table = [1, 0, 2, 3, 4, 5]
// Fifth Pass (i = 4)
// Compare table[0] (1) and table[1] (0), swap them because 1 > 0.
// table = [0, 1, 2, 3, 4, 5]