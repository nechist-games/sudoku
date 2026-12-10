package solver

import "sudoku/types"

func findBestCell(field *types.Field) (row, column int, found bool) {
	bestCount := 10
	for i, cells := range field {
		for j, cell := range cells {
			candidateCount := len(cell)
			if candidateCount <= 1 || candidateCount >= bestCount {
				continue
			}
			if candidateCount == 2 {
				return i, j, true
			}
			row, column, found = i, j, true
			bestCount = candidateCount
		}
	}
	return row, column, found
}
