package main

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"

	"sudoku/draft"
)

func main() {
	http.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok\n"))
	})
	http.HandleFunc("POST /sudoku/draft", handleDraft)

	log.Fatal(http.ListenAndServe("127.0.0.1:8081", nil))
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
