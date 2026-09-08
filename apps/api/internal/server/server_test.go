package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"go.uber.org/zap"
)

func TestHealthEndpoint(t *testing.T) {
	instance, err := New(":8000", middleware.New(zap.NewNop(), ""))
	if err != nil {
		t.Fatalf("New returned error: %v", err)
	}

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	instance.httpServer.Handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}
}
