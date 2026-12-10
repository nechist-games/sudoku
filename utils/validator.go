package utils

import "sudoku/types"

func IsInputValid(input [81]int) bool {
	var rows, columns, squares [9][10]bool
	for index, digit := range input {
		if digit < 0 || digit > 9 {
			return false
		}
		if digit == 0 {
			continue
		}

		row, column := index/9, index%9
		square := (row/3)*3 + column/3
		if rows[row][digit] || columns[column][digit] || squares[square][digit] {
			return false
		}
		rows[row][digit] = true
		columns[column][digit] = true
		squares[square][digit] = true
	}
	return true
}

func IsCandidateFieldValid(field *types.Field) bool {
	if field == nil {
		return false
	}

	var input [81]int
	for row, cells := range field {
		for column, cell := range cells {
			if len(cell) == 0 || len(cell) > 9 {
				return false
			}

			var used [10]bool
			for _, digit := range cell {
				if digit < 1 || digit > 9 || used[digit] {
					return false
				}
				used[digit] = true
			}
			if len(cell) == 1 {
				input[row*9+column] = cell[0]
			}
		}
	}
	return IsInputValid(input)
}

func HasEmptyCells(field *types.Field) bool {
	if field == nil {
		return false
	}

	for _, row := range field {
		for _, cell := range row {
			if len(cell) == 0 {
				return true
			}
		}
	}
	return false
}

func IsGroupValid(group types.Group) bool {
	var fixed, available [10]bool
	for _, cell := range group {
		if len(cell) == 0 {
			return false
		}

		var used [10]bool
		for _, digit := range cell {
			if digit < 1 || digit > 9 || used[digit] {
				return false
			}
			used[digit] = true
			available[digit] = true
		}

		if len(cell) == 1 {
			digit := cell[0]
			if fixed[digit] {
				return false
			}
			fixed[digit] = true
		}
	}

	for digit := 1; digit <= 9; digit++ {
		if !available[digit] {
			return false
		}
	}
	return true
}

func IsFieldValid(field *types.Field) bool {
	if field == nil {
		return false
	}

	for i := range 9 {
		row, column := (i/3)*3, (i%3)*3
		if !IsGroupValid(field[i]) ||
			!IsGroupValid(GetColumn(field, i)) ||
			!IsGroupValid(GetSquare(field, row, column)) {
			return false
		}
	}
	return true
}

func IsSolved(field *types.Field) bool {
	if field == nil {
		return false
	}

	for _, row := range field {
		for _, cell := range row {
			if len(cell) != 1 {
				return false
			}
		}
	}
	return IsFieldValid(field)
}
