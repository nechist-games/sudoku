package solver

import (
	"reflect"
	"testing"

	"sudoku/draft"
	"sudoku/types"
	"sudoku/utils"
)

func existingPuzzle() types.Field {
	return types.Field{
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
}

func gridInput(grid string) (input [81]int) {
	for index, digit := range grid {
		input[index] = int(digit - '0')
	}
	return input
}

const (
	easyGrid   = "530070000600195000098000060800060003400803001700020006060000280000419005000080079"
	hardGrid   = "100007090030020008009600500005300900010080002600004000300000010040000007007000300"
	solvedGrid = "534678912672195348198342567859761423426853791713924856961537284287419635345286179"
)

func requireSolution(t *testing.T, field *types.Field, givens [81]int) {
	t.Helper()
	if !utils.IsSolved(field) {
		t.Fatal("returned field is not a valid solution")
	}
	for i, digit := range givens {
		if digit != 0 && field[i/9][i%9][0] != digit {
			t.Errorf("given at row %d, column %d changed", i/9+1, i%9+1)
		}
	}
}

func TestApplyLogic(t *testing.T) {
	t.Run("Naked Single", func(t *testing.T) {
		input := gridInput(easyGrid)
		field := draft.InsertData(input)
		draft.InitDraft(&field)
		nakedOnly := utils.CloneBoard(&field)
		for utils.CheckField(&nakedOnly) {
		}
		requireSolution(t, &nakedOnly, input)
		if !applyLogic(&field) {
			t.Fatal("logic reported a contradiction")
		}
		requireSolution(t, &field, input)
	})

	t.Run("Hidden Single", func(t *testing.T) {
		field := existingPuzzle()
		for utils.CheckField(&field) {
		}
		if utils.IsSolved(&field) {
			t.Fatal("fixture is solvable by Naked Single alone")
		}
		if !applyLogic(&field) || !utils.IsSolved(&field) {
			t.Fatal("logic did not solve the fixture")
		}
	})

	t.Run("fixed point", func(t *testing.T) {
		field := draft.GetDraft(gridInput(hardGrid))
		if !applyLogic(&field) || utils.IsSolved(&field) {
			t.Fatal("expected a valid field still requiring a guess")
		}
		before := utils.CloneBoard(&field)
		if !applyLogic(&field) || !reflect.DeepEqual(field, before) {
			t.Fatal("reapplying logic changed the stable field")
		}
	})

	t.Run("contradiction after elimination", func(t *testing.T) {
		field := existingPuzzle()
		field[0][1] = []int{2, 5}
		if !utils.IsFieldValid(&field) {
			t.Fatal("expected a valid initial candidate field")
		}
		if applyLogic(&field) || !utils.HasEmptyCells(&field) {
			t.Fatal("expected elimination to expose a cell with no candidates")
		}
	})

	t.Run("already solved", func(t *testing.T) {
		input := gridInput(solvedGrid)
		field := draft.GetDraft(input)
		if !applyLogic(&field) {
			t.Fatal("logic rejected a solved field")
		}
		requireSolution(t, &field, input)
	})
}

func TestFindBestCell(t *testing.T) {
	for _, tt := range []struct {
		name      string
		changes   map[[2]int][]int
		row       int
		column    int
		wantFound bool
	}{
		{
			name: "two candidates",
			changes: map[[2]int][]int{
				{0, 0}: {1, 2, 5},
				{2, 5}: {2, 8},
				{2, 6}: {3, 5},
			},
			row: 2, column: 5, wantFound: true,
		},
		{
			name: "minimum above two",
			changes: map[[2]int][]int{
				{0, 1}: {1, 2, 3, 4},
				{4, 6}: {3, 4, 7},
			},
			row: 4, column: 6, wantFound: true,
		},
		{
			name: "first in row-major order",
			changes: map[[2]int][]int{
				{2, 2}: {1, 2, 8},
				{2, 4}: {2, 3, 4},
				{3, 0}: {3, 4, 8},
			},
			row: 2, column: 2, wantFound: true,
		},
		{name: "all cells fixed"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			field := draft.GetDraft(gridInput(solvedGrid))
			for position, candidates := range tt.changes {
				field[position[0]][position[1]] = candidates
			}
			before := utils.CloneBoard(&field)
			row, column, found := findBestCell(&field)
			if found != tt.wantFound || found && (row != tt.row || column != tt.column) {
				t.Errorf("findBestCell = (%d, %d, %t), want (%d, %d, %t)",
					row, column, found, tt.row, tt.column, tt.wantFound)
			}
			if !reflect.DeepEqual(field, before) {
				t.Error("findBestCell changed the field")
			}
		})
	}
}

func TestSolveInput(t *testing.T) {
	unsatisfiable := gridInput(hardGrid)
	unsatisfiable[1] = 2
	if !utils.IsInputValid(unsatisfiable) {
		t.Fatal("unsatisfiable fixture has invalid givens")
	}
	invalid := gridInput(solvedGrid)
	invalid[0] = invalid[1]

	for _, tt := range []struct {
		name  string
		input [81]int
		want  bool
	}{
		{"easy", gridInput(easyGrid), true},
		{"requires backtracking", gridInput(hardGrid), true},
		{"already solved", gridInput(solvedGrid), true},
		{"multiple solutions", [81]int{}, true},
		{"unsatisfiable", unsatisfiable, false},
		{"invalid givens", invalid, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			field, ok := SolveInput(tt.input)
			if ok != tt.want {
				t.Fatalf("SolveInput returned %t, want %t", ok, tt.want)
			}
			if ok {
				requireSolution(t, &field, tt.input)
			} else if !reflect.DeepEqual(field, types.Field{}) {
				t.Error("SolveInput must return an empty field on failure")
			}
		})
	}
}

func TestSolveSudoku(t *testing.T) {
	t.Run("original candidate field", func(t *testing.T) {
		field := existingPuzzle()
		var givens [81]int
		for i, row := range field {
			for j, cell := range row {
				if len(cell) == 1 {
					givens[i*9+j] = cell[0]
				}
			}
		}
		if !SolveSudoku(&field) {
			t.Fatal("failed to solve the original field")
		}
		requireSolution(t, &field, givens)
	})

	t.Run("failed first guess then success", func(t *testing.T) {
		input := gridInput(hardGrid)
		field := draft.GetDraft(input)
		if !applyLogic(&field) || utils.IsSolved(&field) {
			t.Fatal("expected a valid field requiring backtracking")
		}
		row, column, found := findBestCell(&field)
		if !found || !reflect.DeepEqual(field[row][column], []int{4, 6}) {
			t.Fatal("expected MRV candidates [4 6]")
		}
		field[row][column] = []int{6, 4}
		firstBranch := utils.CloneBoard(&field)
		firstBranch[row][column] = []int{6}
		if solveRecursive(&firstBranch) {
			t.Fatal("first candidate unexpectedly yielded a solution")
		}
		if !SolveSudoku(&field) {
			t.Fatal("solver did not recover from the failed first guess")
		}
		requireSolution(t, &field, input)
		if field[row][column][0] != 4 {
			t.Error("second candidate was not selected")
		}
	})

	t.Run("failure preserves candidate field", func(t *testing.T) {
		input := gridInput(hardGrid)
		input[1] = 2
		field := draft.GetDraft(input)
		logicOnly := utils.CloneBoard(&field)
		if !applyLogic(&logicOnly) || utils.IsSolved(&logicOnly) {
			t.Fatal("expected the contradiction to require search")
		}
		before := utils.CloneBoard(&field)
		if SolveSudoku(&field) {
			t.Fatal("unsatisfiable field was accepted")
		}
		if !reflect.DeepEqual(field, before) {
			t.Error("failed solve changed the input field")
		}
	})

	t.Run("nil", func(t *testing.T) {
		if SolveSudoku(nil) {
			t.Error("nil field was accepted")
		}
	})
}
