package solver

import (
	"sudoku/draft"
	"sudoku/types"
	"sudoku/utils"
)

func SolveSudoku(field *types.Field) bool {
	if field == nil || !utils.IsFieldValid(field) {
		return false
	}

	workingField := utils.CloneBoard(field)
	if !solveRecursive(&workingField) {
		return false
	}

	*field = workingField
	return true
}

func SolveInput(input [81]int) (types.Field, bool) {
	if !utils.IsInputValid(input) {
		return types.Field{}, false
	}

	field := draft.GetDraft(input)
	if !SolveSudoku(&field) {
		return types.Field{}, false
	}
	return field, true
}
