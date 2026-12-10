package utils

import (
	"reflect"
	"testing"

	"sudoku/types"
)

func TestIsInputValid(t *testing.T) {
	for _, tt := range []struct {
		name  string
		cells map[int]int
		want  bool
	}{
		{"valid partial field", map[int]int{0: 1, 4: 2, 30: 9}, true},
		{"negative digit", map[int]int{0: -1}, false},
		{"digit above nine", map[int]int{80: 10}, false},
		{"duplicate row", map[int]int{0: 1, 4: 1}, false},
		{"duplicate column", map[int]int{0: 2, 27: 2}, false},
		{"duplicate square", map[int]int{0: 3, 10: 3}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var input [81]int
			for i, digit := range tt.cells {
				input[i] = digit
			}
			if got := IsInputValid(input); got != tt.want {
				t.Errorf("IsInputValid = %t, want %t", got, tt.want)
			}
		})
	}
}

func TestIsGroupValid(t *testing.T) {
	for _, tt := range []struct {
		name        string
		penultimate []int
		last        []int
		want        bool
	}{
		{"candidate can include a fixed digit", []int{8}, []int{8, 9}, true},
		{"empty cell", []int{8, 9}, nil, false},
		{"duplicate candidate", []int{8}, []int{8, 9, 9}, false},
		{"candidate below range", []int{8}, []int{0, 9}, false},
		{"candidate above range", []int{8}, []int{9, 10}, false},
		{"no position for 9", []int{8}, []int{7, 8}, false},
		{"duplicate fixed digit", []int{8, 9}, []int{1}, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			group := types.Group{{1}, {2}, {3}, {4}, {5}, {6}, {7}, tt.penultimate, tt.last}
			before := group
			for i, cell := range group {
				if cell != nil {
					before[i] = append([]int{}, cell...)
				}
			}
			if got := IsGroupValid(group); got != tt.want {
				t.Errorf("IsGroupValid = %t, want %t", got, tt.want)
			}
			if !reflect.DeepEqual(group, before) {
				t.Error("validation changed the group")
			}
		})
	}
}

func validatorSolvedField() (field types.Field) {
	for i := range field {
		for j := range field[i] {
			field[i][j] = []int{(i*3+i/3+j)%9 + 1}
		}
	}
	return field
}

func TestFieldValidation(t *testing.T) {
	squareConflict := make(map[[2]int][]int)
	solved := validatorSolvedField()
	for i := range solved {
		squareConflict[[2]int{i, 0}] = solved[i][4]
		squareConflict[[2]int{i, 4}] = solved[i][0]
	}

	for _, tt := range []struct {
		name       string
		changes    map[[2]int][]int
		wantEmpty  bool
		wantValid  bool
		wantSolved bool
	}{
		{name: "correct completed field", wantValid: true, wantSolved: true},
		{
			name:    "incorrect completed field",
			changes: map[[2]int][]int{{0, 8}: {1}},
		},
		{
			name:    "out-of-range singleton",
			changes: map[[2]int][]int{{0, 8}: {0}},
		},
		{
			name:      "partially filled field",
			changes:   map[[2]int][]int{{0, 0}: {1, 2}},
			wantValid: true,
		},
		{
			name:      "empty cell",
			changes:   map[[2]int][]int{{8, 8}: {}},
			wantEmpty: true,
		},
		{
			name:    "contradiction only in columns",
			changes: map[[2]int][]int{{0, 0}: {2}, {0, 1}: {1}},
		},
		{
			name:    "contradiction only in squares",
			changes: squareConflict,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			field := validatorSolvedField()
			for position, candidates := range tt.changes {
				field[position[0]][position[1]] = candidates
			}
			if got := HasEmptyCells(&field); got != tt.wantEmpty {
				t.Errorf("HasEmptyCells = %t, want %t", got, tt.wantEmpty)
			}
			if got := IsFieldValid(&field); got != tt.wantValid {
				t.Errorf("IsFieldValid = %t, want %t", got, tt.wantValid)
			}
			if got := IsSolved(&field); got != tt.wantSolved {
				t.Errorf("IsSolved = %t, want %t", got, tt.wantSolved)
			}
		})
	}
}

func TestCloneBoard(t *testing.T) {
	var original types.Field
	for i := range original {
		for j := range original[i] {
			original[i][j] = []int{1, 2}
		}
	}
	first, second := CloneBoard(&original), CloneBoard(&original)
	for i := range first {
		for j := range first[i] {
			if !reflect.DeepEqual(first[i][j], original[i][j]) {
				t.Fatalf("clone differs at row %d, column %d", i+1, j+1)
			}
			first[i][j][0] = 9
			if original[i][j][0] != 1 || second[i][j][0] != 1 {
				t.Fatalf("shared candidate slice at row %d, column %d", i+1, j+1)
			}
		}
	}
}

func TestIsCandidateFieldValid(t *testing.T) {
	for _, tt := range []struct {
		name      string
		changes   map[[2]int][]int
		wantInput bool
		wantField bool
	}{
		{name: "nonconflicting givens and candidates", changes: map[[2]int][]int{{0, 0}: {1}, {1, 1}: {2}}, wantInput: true, wantField: true},
		{name: "empty cell", changes: map[[2]int][]int{{0, 0}: {}}},
		{name: "zero candidate", changes: map[[2]int][]int{{0, 0}: {0}}},
		{name: "negative candidate", changes: map[[2]int][]int{{0, 0}: {-1}}},
		{name: "out of range candidate", changes: map[[2]int][]int{{0, 0}: {10}}},
		{name: "repeated candidate", changes: map[[2]int][]int{{0, 0}: {2, 2, 3}}},
		{name: "too many candidates", changes: map[[2]int][]int{{0, 0}: {1, 2, 3, 4, 5, 6, 7, 8, 9, 1}}},
		{name: "repeated row given", changes: map[[2]int][]int{{0, 0}: {1}, {0, 4}: {1}}},
		{name: "repeated column given", changes: map[[2]int][]int{{0, 0}: {1}, {4, 0}: {1}}},
		{name: "repeated square given", changes: map[[2]int][]int{{0, 0}: {1}, {1, 1}: {1}}},
		{name: "fixed digit in neighboring candidates", changes: map[[2]int][]int{{0, 0}: {1}, {0, 1}: {1, 2}}, wantInput: true, wantField: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var field types.Field
			for i, row := range field {
				for j := range row {
					field[i][j] = []int{1, 2, 3, 4, 5, 6, 7, 8, 9}
				}
			}
			for position, cell := range tt.changes {
				field[position[0]][position[1]] = cell
			}
			before := CloneBoard(&field)
			if got := IsCandidateFieldValid(&field); got != tt.wantInput {
				t.Errorf("IsCandidateFieldValid = %t, want %t", got, tt.wantInput)
			}
			if got := IsFieldValid(&field); got != tt.wantField {
				t.Errorf("IsFieldValid = %t, want %t", got, tt.wantField)
			}
			if !reflect.DeepEqual(field, before) {
				t.Error("validation changed the field")
			}
		})
	}

	t.Run("solved field", func(t *testing.T) {
		field := validatorSolvedField()
		if !IsCandidateFieldValid(&field) {
			t.Error("rejected a valid solved field")
		}
	})

	t.Run("no position for a required digit", func(t *testing.T) {
		field := validatorSolvedField()
		field[0][0] = []int{2, 3}
		if !IsCandidateFieldValid(&field) {
			t.Error("input validation rejected valid candidate lists and givens")
		}
		if IsFieldValid(&field) {
			t.Error("logical validation accepted a row with no position for 1")
		}
	})
}

func TestNilField(t *testing.T) {
	for _, tt := range []struct {
		name  string
		check func(*types.Field) bool
	}{
		{"IsFieldValid", IsFieldValid},
		{"IsSolved", IsSolved},
		{"HasEmptyCells", HasEmptyCells},
		{"IsCandidateFieldValid", IsCandidateFieldValid},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.check(nil) {
				t.Errorf("%s(nil) returned true", tt.name)
			}
		})
	}
	t.Run("CloneBoard", func(t *testing.T) {
		if got := CloneBoard(nil); !reflect.DeepEqual(got, types.Field{}) {
			t.Errorf("CloneBoard(nil) = %v, want zero field", got)
		}
	})
}
