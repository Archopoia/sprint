package sprint

import (
	"strconv"
	"strings"
)

func EightQueensSolver() string {
	var results []string
	var board [8]int
	solve(0, &board, &results)
	return strings.Join(results, "\n")
}

func solve(row int, board *[8]int, results *[]string) {
	if row == 8 {
		// Convert board positions to the required string format
		var solution strings.Builder
		for _, pos := range board {
			solution.WriteString(strconv.Itoa(pos + 1))
		}
		*results = append(*results, solution.String())
		return
	}


}
