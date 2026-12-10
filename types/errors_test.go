package types

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestErrorCode(t *testing.T) {
	for _, tt := range []struct {
		code    ErrorCode
		value   string
		message string
		status  int
	}{
		{ErrorInvalidField, "INVALID_FIELD", "invalid sudoku field", http.StatusBadRequest},
		{ErrorNoSolutions, "NO_SOLUTIONS", "sudoku has no solutions", http.StatusBadRequest},
		{ErrorRequestTooLarge, "REQUEST_TOO_LARGE", "request body is too large", http.StatusRequestEntityTooLarge},
		{ErrorInvalidJSON, "INVALID_JSON", "expected a JSON object with a field array of 81 integers", http.StatusBadRequest},
		{ErrorInvalidCell, "INVALID_CELL", "each cell must be an integer from 0 to 9", http.StatusBadRequest},
		{ErrorReadBody, "READ_BODY_ERROR", "could not read request body", http.StatusBadRequest},
		{ErrorInternal, "INTERNAL_ERROR", "internal server error", http.StatusInternalServerError},
	} {
		t.Run(tt.value, func(t *testing.T) {
			if string(tt.code) != tt.value {
				t.Errorf("code = %q, want %q", tt.code, tt.value)
			}
			if got := tt.code.Normalize(); got != tt.code {
				t.Errorf("Normalize() = %q, want %q", got, tt.code)
			}
			if got := tt.code.Message(); got != tt.message {
				t.Errorf("Message() = %q, want %q", got, tt.message)
			}
			if got := tt.code.HTTPStatus(); got != tt.status {
				t.Errorf("HTTPStatus() = %d, want %d", got, tt.status)
			}
		})
	}
}

func TestUnknownErrorCode(t *testing.T) {
	code := ErrorCode("UNKNOWN")
	if got := code.Normalize(); got != "INTERNAL_ERROR" {
		t.Errorf("Normalize() = %q, want INTERNAL_ERROR", got)
	}
	if got := code.Message(); got != "internal server error" {
		t.Errorf("Message() = %q, want internal server error", got)
	}
	if got := code.HTTPStatus(); got != http.StatusInternalServerError {
		t.Errorf("HTTPStatus() = %d, want 500", got)
	}
}

func TestErrorResponseJSON(t *testing.T) {
	data, err := json.Marshal(ErrorResponse{Error: ErrorInvalidField})
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != `{"error":"INVALID_FIELD"}` {
		t.Errorf("unexpected JSON: %s", data)
	}
}
