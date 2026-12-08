package common

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

// TestIsJSONDecodeError locks the root-cause classification used by
// ApiErrorStatus: only encoding/json decode failures are localized, while
// business errors keep their original message.
func TestIsJSONDecodeError(t *testing.T) {
	var typeErr error
	func() {
		var dst struct {
			Interval int `json:"interval"`
		}
		typeErr = json.Unmarshal([]byte(`{"interval":1.5}`), &dst)
	}()
	var syntaxErr error
	func() {
		var dst map[string]any
		syntaxErr = json.Unmarshal([]byte(`{"interval":`), &dst)
	}()

	cases := []struct {
		name string
		err  error
		want bool
	}{
		{name: "json type mismatch", err: typeErr, want: true},
		{name: "json syntax error", err: syntaxErr, want: true},
		{name: "empty body EOF", err: io.EOF, want: true},
		{name: "truncated body", err: io.ErrUnexpectedEOF, want: true},
		{name: "wrapped json error", err: errors.New("bind: " + typeErr.Error()), want: false},
		{name: "plain business error", err: errors.New("quota not enough"), want: false},
		{name: "nil error", err: nil, want: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isJSONDecodeError(tc.err); got != tc.want {
				t.Fatalf("isJSONDecodeError(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

// TestApiErrorBindLocalizesJSONDecodeError asserts the response message is
// the translated format key, never the raw Go decoder text.
func TestApiErrorBindLocalizesJSONDecodeError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	original := TranslateMessage
	defer func() { TranslateMessage = original }()
	TranslateMessage = func(c *gin.Context, key string, args ...map[string]any) string {
		if key != "common.invalid_param_format" {
			t.Fatalf("unexpected translation key %q", key)
		}
		return "LOCALIZED-FORMAT-ERROR"
	}

	var dst struct {
		Interval int `json:"interval"`
	}
	bindErr := json.Unmarshal([]byte(`{"interval":1.5}`), &dst)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	ApiErrorBind(c, bindErr)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}
	body := w.Body.String()
	if !bytes.Contains([]byte(body), []byte("LOCALIZED-FORMAT-ERROR")) {
		t.Fatalf("response missing localized message: %s", body)
	}
	if bytes.Contains([]byte(body), []byte("cannot unmarshal")) {
		t.Fatalf("response leaked raw Go decoder text: %s", body)
	}
	var payload struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.Success {
		t.Fatal("success must be false")
	}
	if payload.Message != "LOCALIZED-FORMAT-ERROR" {
		t.Fatalf("message = %q, want LOCALIZED-FORMAT-ERROR", payload.Message)
	}
}

// TestApiErrorBindKeepsBusinessError guards against over-localization:
// business errors must not be rewritten into the format-error message.
func TestApiErrorBindKeepsBusinessError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	original := TranslateMessage
	defer func() { TranslateMessage = original }()
	TranslateMessage = func(c *gin.Context, key string, args ...map[string]any) string {
		t.Fatalf("TranslateMessage must not be called for business errors, got key %q", key)
		return ""
	}

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	ApiErrorBind(c, errors.New("quota not enough"))

	var payload struct {
		Success bool   `json:"success"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.Message != "quota not enough" {
		t.Fatalf("message = %q, want original business error text", payload.Message)
	}
}
