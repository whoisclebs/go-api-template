package api_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/whoisclebs/go-api-template/internal/api"
)

func TestRoutes(t *testing.T) {
	handler := api.New(slog.New(slog.DiscardHandler))
	tests := []struct {
		path   string
		status int
		body   string
	}{
		{"/health", http.StatusOK, `{"status":"ok"}`},
		{"/greetings/Ada", http.StatusOK, `{"message":"Hello, Ada!"}`},
		{"/greetings/" + strings.Repeat("a", 101), http.StatusBadRequest, "more than 100 bytes"},
		{"/missing", http.StatusNotFound, ""},
	}
	for _, test := range tests {
		t.Run(test.path[:min(len(test.path), 20)], func(t *testing.T) {
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, test.path, nil))
			if recorder.Code != test.status {
				t.Errorf("status = %d, want %d", recorder.Code, test.status)
			}
			if !strings.Contains(recorder.Body.String(), test.body) {
				t.Errorf("body = %q, want %q", recorder.Body.String(), test.body)
			}
		})
	}
}
