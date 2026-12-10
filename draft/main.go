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

func CompleteDraft(array *types.Field) {
	for i := range 9 {
		for j := range 9 {
			if len(array[i][j]) != 1 {
				for k := 0; k < len(array[i][j]); k++ {
					row := utils.CheckLine(array[i], array[i][j][k], j)
					column := utils.CheckLine(utils.GetColumn(array, j), array[i][j][k], i)
					square := utils.CheckLine(utils.GetSquare(array, i, j), array[i][j][k], (i%3)*3+j%3)

					if row || column || square {
						res := utils.DeleteItem(array[i][j], array[i][j][k])
						array[i][j] = res
						k--
					}
				}
			}
		}
	}
}

func GetDraft(input [81] int) types.Field {
	var field types.Field

	field = InsertData(input)

	InitDraft(&field)

	CompleteDraft(&field)

	return field
}