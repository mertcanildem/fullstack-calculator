package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func send(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func TestCalculateReturnsResult(t *testing.T) {
	tests := []struct {
		name, body, want string
	}{
		{"two operands", `{"operation":"add","operands":[2,3]}`, `{"result":5}`},
		{"one operand", `{"operation":"sqrt","operands":[2.25]}`, `{"result":1.5}`},
		{"no binary noise", `{"operation":"add","operands":[0.1,0.2]}`, `{"result":0.3}`},
		{"zero is a valid operand", `{"operation":"multiply","operands":[0,7]}`, `{"result":0}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := send(t, NewHandler(""), http.MethodPost, "/api/v1/calculate", tt.body)
			if rec.Code != http.StatusOK {
				t.Fatalf("got status %d: %s", rec.Code, rec.Body)
			}
			if got := strings.TrimSpace(rec.Body.String()); got != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
			if got := rec.Header().Get("Content-Type"); got != "application/json" {
				t.Errorf("got content type %q", got)
			}
		})
	}
}

func TestCalculateRejectsBadRequests(t *testing.T) {
	tests := []struct {
		name, method, body string
		wantStatus         int
		wantCode           string
	}{
		{"wrong method", "GET", ``, 405, "method_not_allowed"},
		{"empty body", "POST", ``, 400, "invalid_json"},
		{"malformed JSON", "POST", `{"operation":`, 400, "invalid_json"},
		{"operand is text", "POST", `{"operation":"add","operands":["2",3]}`, 400, "invalid_json"},
		{"operand out of range", "POST", `{"operation":"add","operands":[1e999,3]}`, 400, "invalid_json"},
		{"unknown field", "POST", `{"operation":"add","operands":[1,2],"x":1}`, 400, "invalid_json"},
		{"trailing data", "POST", `{"operation":"add","operands":[1,2]} {}`, 400, "invalid_json"},
		{"body too large", "POST", `{"operation":"` + strings.Repeat("a", maxBodyBytes) + `"}`, 413, "body_too_large"},
		{"null operand", "POST", `{"operation":"add","operands":[null,3]}`, 400, "invalid_operands"},
		{"missing operands", "POST", `{"operation":"add"}`, 400, "invalid_operands"},
		{"unknown operation", "POST", `{"operation":"modulo","operands":[1,2]}`, 400, "unknown_operation"},
		{"division by zero", "POST", `{"operation":"divide","operands":[1,0]}`, 422, "division_by_zero"},
		{"negative root", "POST", `{"operation":"sqrt","operands":[-1]}`, 422, "negative_root"},
		{"undefined result", "POST", `{"operation":"power","operands":[-8,0.5]}`, 422, "undefined_result"},
		{"overflow", "POST", `{"operation":"power","operands":[10,999]}`, 422, "overflow"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := send(t, NewHandler(""), tt.method, "/api/v1/calculate", tt.body)
			var got errorResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("body is not JSON: %s", rec.Body)
			}
			if rec.Code != tt.wantStatus || got.Error.Code != tt.wantCode {
				t.Errorf("got %d %q, want %d %q", rec.Code, got.Error.Code, tt.wantStatus, tt.wantCode)
			}
			if got.Error.Message == "" {
				t.Error("error message is empty")
			}
		})
	}
}

func TestEvaluate(t *testing.T) {
	tests := []struct {
		name, method, body string
		wantStatus         int
		want               string
	}{
		{"follows precedence", "POST", `{"operands":[2,3,4],"operators":["add","multiply"]}`, 200, `{"result":14}`},
		{"single operand", "POST", `{"operands":[2]}`, 200, `{"result":2}`},
		{"wrong method", "GET", ``, 405, "method_not_allowed"},
		{"malformed JSON", "POST", `[]`, 400, "invalid_json"},
		{"null operand", "POST", `{"operands":[2,null],"operators":["add"]}`, 400, "invalid_operands"},
		{"operand missing", "POST", `{"operands":[2],"operators":["add"]}`, 400, "invalid_operands"},
		{"unknown operator", "POST", `{"operands":[2,3],"operators":["sqrt"]}`, 400, "unknown_operation"},
		{"division by zero in the middle", "POST", `{"operands":[1,8,0,2],"operators":["add","divide","add"]}`, 422, "division_by_zero"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := send(t, NewHandler(""), tt.method, "/api/v1/evaluate", tt.body)
			if rec.Code != tt.wantStatus || !strings.Contains(rec.Body.String(), tt.want) {
				t.Errorf("got %d %s, want %d %s", rec.Code, rec.Body, tt.wantStatus, tt.want)
			}
		})
	}
}

func TestClassifyUnexpectedError(t *testing.T) {
	if status, code := classify(errors.New("boom")); status != 500 || code != "internal_error" {
		t.Errorf("got %d %q", status, code)
	}
}

func TestHealth(t *testing.T) {
	if rec := send(t, NewHandler(""), http.MethodGet, "/api/v1/health", ""); rec.Code != http.StatusOK {
		t.Errorf("got status %d", rec.Code)
	}
}

func TestStaticFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("the app"), 0o600); err != nil {
		t.Fatal(err)
	}
	h := NewHandler(dir)

	if rec := send(t, h, http.MethodGet, "/", ""); rec.Code != 200 || rec.Body.String() != "the app" {
		t.Errorf("got %d %q", rec.Code, rec.Body)
	}
	// Unknown API paths must stay JSON and never fall through to the frontend.
	rec := send(t, h, http.MethodGet, "/api/nope", "")
	if rec.Code != 404 || !strings.Contains(rec.Body.String(), "not_found") {
		t.Errorf("got %d %q", rec.Code, rec.Body)
	}
}
