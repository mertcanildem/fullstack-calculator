// Package api exposes the calculator over HTTP.
package api

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"calculator/internal/calculator"
)

// maxBodyBytes leaves room for about 40 operands. It also bounds the cost of a
// request, because exact arithmetic gets slower as an expression gets longer.
const maxBodyBytes = 1 << 10

type calculateRequest struct {
	Operation string `json:"operation"`
	// Pointers let us tell null apart from 0.
	Operands []*float64 `json:"operands"`
}

type evaluateRequest struct {
	Operands  []*float64 `json:"operands"`
	Operators []string   `json:"operators"`
}

type resultResponse struct {
	Result float64 `json:"result"`
}

type errorResponse struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// NewHandler returns the API routes. If staticDir is not empty, the files in it
// (the built frontend) are served from every path outside /api/.
func NewHandler(staticDir string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/calculate", handleCalculate)
	mux.HandleFunc("/api/v1/evaluate", handleEvaluate)
	mux.HandleFunc("/api/v1/health", handleHealth)
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "not_found", "no such endpoint")
	})
	if staticDir != "" {
		mux.Handle("/", http.FileServer(http.Dir(staticDir)))
	}
	return mux
}

func handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func handleCalculate(w http.ResponseWriter, r *http.Request) {
	var req calculateRequest
	if !readRequest(w, r, &req, `{"operation":"add","operands":[1,2]}`) {
		return
	}
	respond(w, req.Operands, func(operands []float64) (float64, error) {
		return calculator.Calculate(req.Operation, operands...)
	})
}

func handleEvaluate(w http.ResponseWriter, r *http.Request) {
	var req evaluateRequest
	if !readRequest(w, r, &req, `{"operands":[2,3,4],"operators":["add","multiply"]}`) {
		return
	}
	respond(w, req.Operands, func(operands []float64) (float64, error) {
		return calculator.Evaluate(operands, req.Operators)
	})
}

// readRequest decodes a POST body into dst. If it cannot, it writes the error
// response and returns false.
func readRequest(w http.ResponseWriter, r *http.Request, dst any, example string) bool {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "use POST")
		return false
	}
	if err := decodeJSON(w, r, dst); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeError(w, http.StatusRequestEntityTooLarge, "body_too_large", "request body is too large")
			return false
		}
		writeError(w, http.StatusBadRequest, "invalid_json", "body must be a JSON object like "+example)
		return false
	}
	return true
}

// respond checks the operands, runs the calculation and writes its outcome.
func respond(w http.ResponseWriter, input []*float64, calculate func([]float64) (float64, error)) {
	operands := make([]float64, len(input))
	for i, operand := range input {
		if operand == nil {
			writeError(w, http.StatusBadRequest, "invalid_operands", "operands must be numbers, not null")
			return
		}
		operands[i] = *operand
	}

	result, err := calculate(operands)
	if err != nil {
		status, code := classify(err)
		writeError(w, status, code, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resultResponse{Result: result})
}

// decodeJSON reads exactly one JSON value and rejects unknown fields.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return err
	}
	switch err := dec.Decode(new(json.RawMessage)); {
	case err == nil:
		return errors.New("unexpected data after the JSON object")
	case !errors.Is(err, io.EOF):
		return err
	}
	return nil
}

// classify maps a calculator error to a status and a stable code. Malformed
// requests get 400. Well-formed requests with no valid answer get 422.
func classify(err error) (status int, code string) {
	switch {
	case errors.Is(err, calculator.ErrUnknownOperation):
		return http.StatusBadRequest, "unknown_operation"
	case errors.Is(err, calculator.ErrOperandCount):
		return http.StatusBadRequest, "invalid_operands"
	case errors.Is(err, calculator.ErrDivisionByZero):
		return http.StatusUnprocessableEntity, "division_by_zero"
	case errors.Is(err, calculator.ErrNegativeRoot):
		return http.StatusUnprocessableEntity, "negative_root"
	case errors.Is(err, calculator.ErrUndefined):
		return http.StatusUnprocessableEntity, "undefined_result"
	case errors.Is(err, calculator.ErrOverflow):
		return http.StatusUnprocessableEntity, "overflow"
	default:
		return http.StatusInternalServerError, "internal_error"
	}
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorResponse{Error: errorBody{Code: code, Message: message}})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("write response", "error", err)
	}
}
