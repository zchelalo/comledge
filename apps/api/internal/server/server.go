package server

import (
	"context"
	"net/http"
	"time"

	"github.com/zchelalo/comledge/apps/api/internal/middleware"
	"go.uber.org/zap"
)

type Server struct {
	httpServer *http.Server
}

func New(address string, mdw *middleware.Middleware, routerRegistrations ...func(*http.ServeMux)) (*Server, error) {
	if mdw == nil {
		mdw = middleware.New(zap.NewNop(), "")
	}

	mux := http.NewServeMux()
	v1 := http.NewServeMux()

	mux.Handle("GET /api/health", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	for _, register := range routerRegistrations {
		register(v1)
	}

	mux.Handle("/api/v1/", http.StripPrefix("/api/v1", v1))

	var appHandler http.Handler = mux
	handler := middleware.ApplyMiddlewares(appHandler,
		mdw.RequestID,
		mdw.Recover,
		mdw.InjectLogger,
		mdw.LogRequest,
		mdw.AccessControl,
	)

	srv := &http.Server{
		Addr:              address,
		Handler:           handler,
		ErrorLog:          zap.NewStdLog(mdw.Log),
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	return &Server{httpServer: srv}, nil
}

func (s *Server) Start() error                       { return s.httpServer.ListenAndServe() }
func (s *Server) Shutdown(ctx context.Context) error { return s.httpServer.Shutdown(ctx) }
