package utils

import (
	"fmt"
	"sudoku/types"
)

func PrintField(array *types.Field) {
	fmt.Println("-----------------------")

	for i := range 9 {
		fmt.Println(array[i])
	}

	fmt.Println("-----------------------")
}

func DeleteItem(array []int, number int) []int {
	res := make([]int, 0, len(array))
	for _, v := range array {
		if v != number {
			res = append(res, v)
		}
	}
	return res
}

func GetColumn(array *types.Field, j int) types.Group {
	var column types.Group

	for i := range 9 {
		column[i] = array[i][j]
	}

	return column
}

func GetSquare(array *types.Field, i int, j int) types.Group {
	var square types.Group

	startRow := (i / 3) * 3
	startColumn := (j / 3) * 3

	index := 0

	for row := startRow; row < startRow+3; row++ {
		for column := startColumn; column < startColumn+3; column++ {
			square[index] = array[row][column]
			index++
		}
	}

	return square
}

func CheckLine(line types.Group, number int, ind int) bool {
	for i, cell := range line {
		if i != ind && len(cell) == 1 && cell[0] == number {
			return true
		}
	}

	return false
}

func CheckField(array *types.Field) bool {
	var flag bool = false

	for i := range 9 {
		for j := range 9 {
			if len(array[i][j]) != 1 {
				for k := 0; k < len(array[i][j]); k++ {
					row := CheckLine(array[i], array[i][j][k], j)
					column := CheckLine(GetColumn(array, j), array[i][j][k], i)
					square := CheckLine(GetSquare(array, i, j), array[i][j][k], (i%3)*3+j%3)

					if row || column || square {
						flag = true
						res := DeleteItem(array[i][j], array[i][j][k])
						array[i][j] = res
						k--
					}
				}
			}
		}
	}

	return flag
}

func CloneBoard(board *types.Field) types.Field {
	if board == nil {
		return types.Field{}
	}

	var result types.Field

	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			result[i][j] = make([]int, len(board[i][j]))

			copy(result[i][j], board[i][j])
		}
	}

	return result
}
