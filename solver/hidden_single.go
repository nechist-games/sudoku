package solver

import (
	"slices"

	"sudoku/types"
	"sudoku/utils"
)

func findHidden(group types.Group) (index, number int, found bool) {
	for digit := 1; digit <= 9; digit++ {
		count, cellIndex := 0, 0
		for i, cell := range group {
			if slices.Contains(cell, digit) {
				count++
				cellIndex = i
			}
		}

		if count == 1 && len(group[cellIndex]) > 1 {
			return cellIndex, digit, true
		}
	}

	return 0, 0, false
}

func applyHiddenSingle(array *types.Field) bool {
	for i := range 9 {
		if column, number, found := findHidden(array[i]); found {
			array[i][column] = []int{number}
			return true
		}

		if row, number, found := findHidden(utils.GetColumn(array, i)); found {
			array[row][i] = []int{number}
			return true
		}

		row, column := (i/3)*3, (i%3)*3
		if index, number, found := findHidden(utils.GetSquare(array, row, column)); found {
			array[row+index/3][column+index%3] = []int{number}
			return true
		}
	}

	return false
}
