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
)

func main() {
	log.Fatal(http.ListenAndServe("127.0.0.1:8081", newMux()))
}

func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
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
			http.Error(w, "request body is too large", http.StatusRequestEntityTooLarge)
			return
		}
		http.Error(w, "could not read request body", http.StatusBadRequest)
		return
	}

	var input [81]int
	var request struct {
		Field []*int `json:"field"`
	}
	if err := json.Unmarshal(body, &request); err != nil || len(request.Field) != len(input) {
		http.Error(w, "expected a JSON object with a field array of 81 integers", http.StatusBadRequest)
		return
	}

	for i, value := range request.Field {
		if value == nil || *value < 0 || *value > 9 {
			http.Error(w, "each cell must be an integer from 0 to 9", http.StatusBadRequest)
			return
		}
		input[i] = *value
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
			writeSolveError(w, http.StatusRequestEntityTooLarge, "REQUEST_TOO_LARGE")
			return
		}
		writeSolveError(w, http.StatusBadRequest, "INVALID_FIELD")
		return
	}

	var request struct {
		Field [][][]int `json:"field"`
	}
	var response struct {
		Field types.Field `json:"field"`
	}
	if err := json.Unmarshal(body, &request); err != nil || len(request.Field) != len(response.Field) {
		writeSolveError(w, http.StatusBadRequest, "INVALID_FIELD")
		return
	}
	for i, row := range request.Field {
		if len(row) != len(response.Field[i]) {
			writeSolveError(w, http.StatusBadRequest, "INVALID_FIELD")
			return
		}
		for j, cell := range row {
			if cell == nil {
				writeSolveError(w, http.StatusBadRequest, "INVALID_FIELD")
				return
			}
			response.Field[i][j] = cell
		}
	}

	if !solver.SolveSudoku(&response.Field) {
		writeSolveError(w, http.StatusBadRequest, "NO_SOLUTIONS")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("write Sudoku solve response: %v", err)
	}
}

func writeSolveError(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(map[string]string{"error": code}); err != nil {
		log.Printf("write Sudoku solve error: %v", err)
	}
}
