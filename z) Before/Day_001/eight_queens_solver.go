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

	for col := 0; col < 8; col++ {
		if isSafe(row, col, board) {
			board[row] = col
			solve(row+1, board, results)
		}
	}
}

func isSafe(row, col int, board *[8]int) bool {
	for r := 0; r < row; r++ {
		c := board[r]
		if c == col || c-r == col-row || c+r == col+row {
			return false
		}
	}
	return true
}
