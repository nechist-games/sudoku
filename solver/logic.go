package solver

import (
	"sudoku/types"
	"sudoku/utils"
)

func applyLogic(field *types.Field) bool {
	for {
		if !utils.IsFieldValid(field) {
			return false
		}
		if utils.CheckField(field) {
			continue
		}
		if applyHiddenSingle(field) {
			continue
		}
		return true
	}
}
