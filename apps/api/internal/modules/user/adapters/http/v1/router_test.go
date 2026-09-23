package v1

import (
	"net/http"
	"testing"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"go.uber.org/zap"
)

func TestRegisterDoesNotContainConflictingRolePatterns(t *testing.T) {
	t.Parallel()

	mux := http.NewServeMux()
	router := NewRouter(nil, middleware.New(zap.NewNop(), ""))

	defer func() {
		if recovered := recover(); recovered != nil {
			t.Fatalf("Register panicked: %v", recovered)
		}
	}()
	router.Register(mux)
}
