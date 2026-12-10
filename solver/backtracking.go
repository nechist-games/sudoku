package solver

import (
	"sudoku/types"
	"sudoku/utils"
)

func solveRecursive(field *types.Field) bool {
	if !applyLogic(field) {
		return false
	}
	if utils.IsSolved(field) {
		return true
	}

	row, column, found := findBestCell(field)
	if !found {
		return false
	}

	for _, digit := range field[row][column] {
		branch := utils.CloneBoard(field)
		branch[row][column] = []int{digit}
		if solveRecursive(&branch) {
			*field = branch
			return true
		}
	}
	return false
}
