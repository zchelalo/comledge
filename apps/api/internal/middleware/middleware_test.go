package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go.uber.org/zap"
)

func TestRequestIDGeneratesUUIDv7(t *testing.T) {
	middleware := New(zap.NewNop(), "")
	handler := middleware.RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if RequestIDFrom(r.Context()) == "" {
			t.Fatal("expected request ID in context")
		}
		w.WriteHeader(http.StatusNoContent)
	}))

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))

	requestID := recorder.Header().Get(RequestIDHeader)
	if requestID == "" || len(requestID) != 36 || !strings.Contains(requestID, "-") {
		t.Fatalf("expected UUID request ID, got %q", requestID)
	}
}

func TestAccessControlHandlesPreflight(t *testing.T) {
	middleware := New(zap.NewNop(), "http://localhost:5173")
	handler := middleware.AccessControl(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Fatal("preflight must not call the next handler")
	}))

	request := httptest.NewRequest(http.MethodOptions, "/api/v1/articles", nil)
	request.Header.Set("Origin", "http://localhost:5173")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", recorder.Code)
	}
	if got := recorder.Header().Get("Access-Control-Allow-Origin"); got != "http://localhost:5173" {
		t.Fatalf("expected allowed origin, got %q", got)
	}
}

func TestRecoverReturnsInternalError(t *testing.T) {
	middleware := New(zap.NewNop(), "")
	handler := middleware.Recover(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("unexpected failure")
	}))

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", recorder.Code)
	}
	if strings.Contains(recorder.Body.String(), "unexpected failure") {
		t.Fatal("panic details must not be exposed")
	}
}
