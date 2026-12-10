package draft

import (
	"sudoku/types"
	"sudoku/utils"
)

func InsertData(input [81] int)(types.Field) {
	var result [9][9][] int

	for num := range 81 {
		if input[num] != 0 {
			i := num / 9
			j := num % 9
			result[i][j] = append(result[i][j], input[num])
		}
	}

	return result
}

func InitDraft(array *types.Field) {

	for i := range 9 {
		for j := range 9 {
			if len(array[i][j]) == 0 {
				array[i][j] = []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
			}
		}
	}

}

func GetDraft(input [81] int) types.Field {
	var field types.Field

	field = InsertData(input)

	InitDraft(&field)

	utils.CheckField(&field)

	return field
}