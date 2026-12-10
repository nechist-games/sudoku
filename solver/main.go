package solver

import (
	"fmt"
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

func SolveSudoku(array *types.Field) {
	for {
		isDeleted := utils.CheckField(array)
		fmt.Println(isDeleted)
		if !isDeleted && !applyHiddenSingle(array) {
			break
		}
	}

	utils.PrintField(array)
}

var field = types.Field{
	{{5}, {3, 8}, {1, 3, 8}, {6}, {2}, {7}, {3, 8, 9}, {3, 4, 8, 9}, {3, 4, 8}},
	{{6, 8}, {4}, {9}, {8}, {1}, {3}, {2}, {5, 7}, {7}},
	{{6, 8}, {2}, {7}, {5}, {9}, {4}, {3, 6, 8}, {1}, {3, 8}},
	{{4}, {3, 8, 9}, {3, 6, 8}, {1, 9}, {7}, {5}, {1, 3, 8, 9}, {3, 8, 9}, {2}},
	{{2, 6, 7, 8, 9}, {1}, {2, 6, 8}, {3}, {6, 8}, {8, 9}, {7, 8, 9}, {4, 7, 8, 9}, {5}},
	{{7, 8, 9}, {3, 5, 8, 9}, {3, 5, 8}, {2}, {4}, {1, 8, 9}, {1, 3, 7, 8, 9}, {3, 7, 8, 9}, {6}},
	{{3}, {7}, {1, 4, 5, 8}, {1, 4, 9}, {5, 8}, {2}, {1, 5, 8}, {6}, {1, 8}},
	{{1, 2, 8, 9}, {6}, {1, 2, 4, 5, 8}, {1, 4, 7, 9}, {3, 5, 8}, {1, 8, 9}, {1, 3, 5, 7, 8}, {2, 3, 5, 7, 8}, {1, 3, 8}},
	{{1, 2, 8}, {5, 8}, {1, 2, 5, 8}, {1, 7}, {3, 5, 8}, {6}, {4}, {2, 3, 5, 7, 8}, {9}},
}

func main() {
	SolveSudoku(&field)
}
