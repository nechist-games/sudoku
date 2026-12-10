package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"sudoku/types"
)

const solveRequest = `{"field":[
	[[5],[3,8],[1,3,8],[6],[2],[7],[3,8,9],[3,4,8,9],[3,4,8]],
	[[6,8],[4],[9],[8],[1],[3],[2],[5,7],[7]],
	[[6,8],[2],[7],[5],[9],[4],[3,6,8],[1],[3,8]],
	[[4],[3,8,9],[3,6,8],[1,9],[7],[5],[1,3,8,9],[3,8,9],[2]],
	[[2,6,7,8,9],[1],[2,6,8],[3],[6,8],[8,9],[7,8,9],[4,7,8,9],[5]],
	[[7,8,9],[3,5,8,9],[3,5,8],[2],[4],[1,8,9],[1,3,7,8,9],[3,7,8,9],[6]],
	[[3],[7],[1,4,5,8],[1,4,9],[5,8],[2],[1,5,8],[6],[1,8]],
	[[1,2,8,9],[6],[1,2,4,5,8],[1,4,7,9],[3,5,8],[1,8,9],[1,3,5,7,8],[2,3,5,7,8],[1,3,8]],
	[[1,2,8],[5,8],[1,2,5,8],[1,7],[3,5,8],[6],[4],[2,3,5,7,8],[9]]
]}`

func TestSolveEndpoint(t *testing.T) {
	const expected = "531627984649813257827594613496175832218369745753248196374982561962451378185736429"
	request := httptest.NewRequest(http.MethodPost, "/sudoku/solve", strings.NewReader(solveRequest))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	newMux().ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK || recorder.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("unexpected response: HTTP %d, headers %v, body %s", recorder.Code, recorder.Header(), recorder.Body)
	}

	var response struct {
		Field types.Field `json:"field"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	for i, row := range response.Field {
		for j, cell := range row {
			digit := int(expected[i*9+j] - '0')
			if len(cell) != 1 || cell[0] != digit {
				t.Errorf("row %d, column %d: got %v, want [%d]", i+1, j+1, cell, digit)
			}
		}
	}
}

func TestSolveEndpointErrors(t *testing.T) {
	mux := newMux()
	for _, tt := range []struct {
		name   string
		body   string
		status int
		code   string
	}{
		{"no solutions", strings.Replace(solveRequest, "[3,8]", "[2,5]", 1), http.StatusBadRequest, "NO_SOLUTIONS"},
		{"invalid JSON", `{"field":`, http.StatusBadRequest, "INVALID_FIELD"},
		{"wrong row count", `{"field":[]}`, http.StatusBadRequest, "INVALID_FIELD"},
		{"extra cell", strings.Replace(solveRequest, "[[5],", "[[5],[2],", 1), http.StatusBadRequest, "INVALID_FIELD"},
		{"oversized body", strings.Repeat(" ", (16<<10)+1), http.StatusRequestEntityTooLarge, "REQUEST_TOO_LARGE"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/sudoku/solve", strings.NewReader(tt.body))
			request.Header.Set("Content-Type", "application/json")
			recorder := httptest.NewRecorder()
			mux.ServeHTTP(recorder, request)

			if recorder.Code != tt.status || recorder.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("unexpected response: HTTP %d, headers %v, body %s", recorder.Code, recorder.Header(), recorder.Body)
			}

			var response struct {
				Error string `json:"error"`
			}
			if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
				t.Fatal(err)
			}
			if response.Error != tt.code {
				t.Errorf("error code = %q, want %q", response.Error, tt.code)
			}
		})
	}
}
