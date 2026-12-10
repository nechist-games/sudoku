package types

import "net/http"

type ErrorCode string

const (
	ErrorInvalidField    ErrorCode = "INVALID_FIELD"
	ErrorNoSolutions     ErrorCode = "NO_SOLUTIONS"
	ErrorRequestTooLarge ErrorCode = "REQUEST_TOO_LARGE"
	ErrorInvalidJSON     ErrorCode = "INVALID_JSON"
	ErrorInvalidCell     ErrorCode = "INVALID_CELL"
	ErrorReadBody        ErrorCode = "READ_BODY_ERROR"
	ErrorInternal        ErrorCode = "INTERNAL_ERROR"
)

type errorDefinition struct {
	Message    string
	HTTPStatus int
}

var errorDefinitions = map[ErrorCode]errorDefinition{
	ErrorInvalidField:    {"invalid sudoku field", http.StatusBadRequest},
	ErrorNoSolutions:     {"sudoku has no solutions", http.StatusBadRequest},
	ErrorRequestTooLarge: {"request body is too large", http.StatusRequestEntityTooLarge},
	ErrorInvalidJSON:     {"expected a JSON object with a field array of 81 integers", http.StatusBadRequest},
	ErrorInvalidCell:     {"each cell must be an integer from 0 to 9", http.StatusBadRequest},
	ErrorReadBody:        {"could not read request body", http.StatusBadRequest},
	ErrorInternal:        {"internal server error", http.StatusInternalServerError},
}

func (code ErrorCode) Normalize() ErrorCode {
	if _, exists := errorDefinitions[code]; exists {
		return code
	}
	return ErrorInternal
}

func (code ErrorCode) Message() string {
	return errorDefinitions[code.Normalize()].Message
}

func (code ErrorCode) HTTPStatus() int {
	return errorDefinitions[code.Normalize()].HTTPStatus
}

type ErrorResponse struct {
	Error ErrorCode `json:"error"`
}
