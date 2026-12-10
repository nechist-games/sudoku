package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"testing/iotest"

	"sudoku/draft"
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
		Field [][][]int `json:"field"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if len(response.Field) != 9 {
		t.Fatalf("got %d rows, want 9", len(response.Field))
	}
	for i, row := range response.Field {
		if len(row) != 9 {
			t.Fatalf("row %d has %d cells, want 9", i+1, len(row))
		}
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
	unsatisfiable := draft.GetDraft(inputGrid(unsatisfiableGrid))
	unsatisfiableBody, err := json.Marshal(struct {
		Field types.Field `json:"field"`
	}{Field: unsatisfiable})
	if err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct {
		name   string
		body   string
		status int
		code   string
	}{
		{"no solutions", strings.Replace(solveRequest, "[3,8]", "[2,5]", 1), http.StatusBadRequest, "NO_SOLUTIONS"},
		{"invalid JSON", `{"field":`, http.StatusBadRequest, "INVALID_FIELD"},
		{"missing field", `{}`, http.StatusBadRequest, "INVALID_FIELD"},
		{"wrong field type", `{"field":"grid"}`, http.StatusBadRequest, "INVALID_FIELD"},
		{"wrong row count", `{"field":[]}`, http.StatusBadRequest, "INVALID_FIELD"},
		{"extra cell", strings.Replace(solveRequest, "[[5],", "[[5],[2],", 1), http.StatusBadRequest, "INVALID_FIELD"},
		{"null cell", replaceFirstCell("null"), http.StatusBadRequest, "INVALID_FIELD"},
		{"null candidate", replaceFirstCell("[null,5]"), http.StatusBadRequest, "INVALID_FIELD"},
		{"empty candidates", replaceFirstCell("[]"), http.StatusBadRequest, "INVALID_FIELD"},
		{"zero candidate", replaceFirstCell("[0]"), http.StatusBadRequest, "INVALID_FIELD"},
		{"negative candidate", replaceFirstCell("[-1]"), http.StatusBadRequest, "INVALID_FIELD"},
		{"out of range candidate", replaceFirstCell("[10]"), http.StatusBadRequest, "INVALID_FIELD"},
		{"repeated candidate", replaceFirstCell("[2,2,3]"), http.StatusBadRequest, "INVALID_FIELD"},
		{"too many candidates", replaceFirstCell("[1,2,3,4,5,6,7,8,9,1]"), http.StatusBadRequest, "INVALID_FIELD"},
		{"repeated row given", replaceFirstCell("[6]"), http.StatusBadRequest, "INVALID_FIELD"},
		{"repeated column given", replaceFirstCell("[3]"), http.StatusBadRequest, "INVALID_FIELD"},
		{"repeated square given", replaceFirstCell("[9]"), http.StatusBadRequest, "INVALID_FIELD"},
		{"no position for a required digit", replaceFirstCell("[6,7]"), http.StatusBadRequest, "NO_SOLUTIONS"},
		{"no solutions after backtracking", string(unsatisfiableBody), http.StatusBadRequest, "NO_SOLUTIONS"},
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

			requireJSONError(t, recorder, tt.code)
		})
	}
}

func replaceFirstCell(cell string) string {
	return strings.Replace(solveRequest, "[[5],", "["+cell+",", 1)
}

func requireJSONError(t *testing.T, recorder *httptest.ResponseRecorder, code string) {
	t.Helper()
	var response map[string]string
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	if len(response) != 1 || response["error"] != code {
		t.Errorf("got %s, want a JSON object with only error %q", recorder.Body, code)
	}
}

const unsatisfiableGrid = "120007090030020008009600500005300900010080002600004000300000010040000007007000300"

func inputGrid(digits string) (input [81]int) {
	for i, digit := range digits {
		input[i] = int(digit - '0')
	}
	return input
}

func draftRequest(input [81]int) string {
	body, _ := json.Marshal(struct {
		Field [81]int `json:"field"`
	}{Field: input})
	return string(body)
}

func TestDraftEndpoint(t *testing.T) {
	mux := newMux()
	for _, tt := range []struct {
		name  string
		input [81]int
	}{
		{"partial grid", inputGrid("530070000600195000098000060800060003400803001700020006060000280000419005000080079")},
		{"empty grid", [81]int{}},
		{"solved grid", inputGrid("534678912672195348198342567859761423426853791713924856961537284287419635345286179")},
		{"valid givens without a solution", inputGrid(unsatisfiableGrid)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/sudoku/draft", strings.NewReader(draftRequest(tt.input)))
			recorder := httptest.NewRecorder()
			mux.ServeHTTP(recorder, request)
			if recorder.Code != http.StatusOK || recorder.Header().Get("Content-Type") != "application/json" {
				t.Fatalf("unexpected draft response: HTTP %d, headers %v, body %s", recorder.Code, recorder.Header(), recorder.Body)
			}
			var field [][][]int
			if err := json.Unmarshal(recorder.Body.Bytes(), &field); err != nil {
				t.Fatal(err)
			}
			want := draft.GetDraft(tt.input)
			if len(field) != len(want) {
				t.Fatalf("got %d rows, want %d", len(field), len(want))
			}
			for i, row := range field {
				if len(row) != len(want[i]) || !reflect.DeepEqual(row, want[i][:]) {
					t.Errorf("row %d: got %v, want %v", i+1, row, want[i])
				}
			}
		})
	}
}

func TestDraftEndpointErrors(t *testing.T) {
	mux := newMux()
	empty := draftRequest([81]int{})
	const invalidJSON = "expected a JSON object with a field array of 81 integers"
	const invalidCell = "each cell must be an integer from 0 to 9"
	for _, tt := range []struct {
		name    string
		body    string
		status  int
		message string
	}{
		{"repeated row given", draftRequest([81]int{0: 1, 4: 1}), http.StatusBadRequest, "invalid sudoku field"},
		{"repeated column given", draftRequest([81]int{0: 1, 27: 1}), http.StatusBadRequest, "invalid sudoku field"},
		{"repeated square given", draftRequest([81]int{0: 1, 10: 1}), http.StatusBadRequest, "invalid sudoku field"},
		{"negative value", draftRequest([81]int{-1}), http.StatusBadRequest, invalidCell},
		{"out of range value", draftRequest([81]int{10}), http.StatusBadRequest, invalidCell},
		{"null value", strings.Replace(empty, "[0,", "[null,", 1), http.StatusBadRequest, invalidCell},
		{"wrong field size", `{"field":[0]}`, http.StatusBadRequest, invalidJSON},
		{"missing field", `{}`, http.StatusBadRequest, invalidJSON},
		{"invalid JSON", `{"field":`, http.StatusBadRequest, invalidJSON},
		{"oversized body", strings.Repeat(" ", (4<<10)+1), http.StatusRequestEntityTooLarge, "request body is too large"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/sudoku/draft", strings.NewReader(tt.body))
			recorder := httptest.NewRecorder()
			mux.ServeHTTP(recorder, request)
			requireTextError(t, recorder, tt.status, tt.message)
		})
	}
	t.Run("body read failure", func(t *testing.T) {
		request := httptest.NewRequest(http.MethodPost, "/sudoku/draft", iotest.ErrReader(errors.New("read failed")))
		recorder := httptest.NewRecorder()
		mux.ServeHTTP(recorder, request)
		requireTextError(t, recorder, http.StatusBadRequest, "could not read request body")
	})
}

func requireTextError(t *testing.T, recorder *httptest.ResponseRecorder, status int, message string) {
	t.Helper()
	if recorder.Code != status || recorder.Header().Get("Content-Type") != "text/plain; charset=utf-8" ||
		recorder.Body.String() != message+"\n" {
		t.Errorf("unexpected text error: HTTP %d, headers %v, body %q", recorder.Code, recorder.Header(), recorder.Body)
	}
}

func TestWriteHTTPErrors(t *testing.T) {
	for _, tt := range []struct {
		name     string
		code     types.ErrorCode
		status   int
		jsonCode string
		text     string
	}{
		{"known code", types.ErrorRequestTooLarge, http.StatusRequestEntityTooLarge, "REQUEST_TOO_LARGE", "request body is too large"},
		{"unknown code", types.ErrorCode("UNKNOWN"), http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			jsonRecorder := httptest.NewRecorder()
			writeSolveError(jsonRecorder, tt.code)
			if jsonRecorder.Code != tt.status || jsonRecorder.Header().Get("Content-Type") != "application/json" {
				t.Errorf("unexpected JSON error: HTTP %d, headers %v", jsonRecorder.Code, jsonRecorder.Header())
			}
			requireJSONError(t, jsonRecorder, tt.jsonCode)

			textRecorder := httptest.NewRecorder()
			writeTextError(textRecorder, tt.code)
			requireTextError(t, textRecorder, tt.status, tt.text)
		})
	}
}
