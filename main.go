package main

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"sudoku/draft"
	"sudoku/solver"
	"sudoku/types"
	"sudoku/utils"
)

func main() {
	log.Fatal(http.ListenAndServe("127.0.0.1:8081", newMux()))
}

func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /sudoku/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok\n"))
	})
	mux.HandleFunc("POST /sudoku/draft", handleDraft)
	mux.HandleFunc("POST /sudoku/solve", handleSolve)
	return mux
}

func handleDraft(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4<<10))
	if err != nil {
		var sizeError *http.MaxBytesError
		if errors.As(err, &sizeError) {
			writeTextError(w, types.ErrorRequestTooLarge)
			return
		}
		writeTextError(w, types.ErrorReadBody)
		return
	}

	var input [81]int
	var request struct {
		Field []*int `json:"field"`
	}
	if err := json.Unmarshal(body, &request); err != nil || len(request.Field) != len(input) {
		writeTextError(w, types.ErrorInvalidJSON)
		return
	}

	for i, value := range request.Field {
		if value == nil || *value < 0 || *value > 9 {
			writeTextError(w, types.ErrorInvalidCell)
			return
		}
		input[i] = *value
	}
	if !utils.IsInputValid(input) {
		writeTextError(w, types.ErrorInvalidField)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(draft.GetDraft(input)); err != nil {
		log.Printf("write Sudoku draft response: %v", err)
	}
}

func handleSolve(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 16<<10))
	if err != nil {
		var sizeError *http.MaxBytesError
		if errors.As(err, &sizeError) {
			writeSolveError(w, types.ErrorRequestTooLarge)
			return
		}
		writeSolveError(w, types.ErrorInvalidField)
		return
	}

	var request struct {
		Field [][][]*int `json:"field"`
	}
	var response struct {
		Field types.Field `json:"field"`
	}
	if err := json.Unmarshal(body, &request); err != nil || len(request.Field) != len(response.Field) {
		writeSolveError(w, types.ErrorInvalidField)
		return
	}
	for i, row := range request.Field {
		if len(row) != len(response.Field[i]) {
			writeSolveError(w, types.ErrorInvalidField)
			return
		}
		for j, cell := range row {
			if cell == nil {
				writeSolveError(w, types.ErrorInvalidField)
				return
			}
			candidates := make([]int, len(cell))
			for k, value := range cell {
				if value == nil {
					writeSolveError(w, types.ErrorInvalidField)
					return
				}
				candidates[k] = *value
			}
			response.Field[i][j] = candidates
		}
	}

	if !utils.IsCandidateFieldValid(&response.Field) {
		writeSolveError(w, types.ErrorInvalidField)
		return
	}
	if !solver.SolveSudoku(&response.Field) {
		writeSolveError(w, types.ErrorNoSolutions)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("write Sudoku solve response: %v", err)
	}
}

func writeSolveError(w http.ResponseWriter, code types.ErrorCode) {
	code = code.Normalize()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code.HTTPStatus())
	if err := json.NewEncoder(w).Encode(types.ErrorResponse{Error: code}); err != nil {
		log.Printf("write Sudoku solve error: %v", err)
	}
}

func writeTextError(w http.ResponseWriter, code types.ErrorCode) {
	http.Error(w, code.Message(), code.HTTPStatus())
}
