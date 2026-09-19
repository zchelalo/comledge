package middleware

import "net/http"

func (m *Middleware) AccessControl(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" {
			w.Header().Add("Vary", "Origin")
			if _, allowed := m.allowedOrigins[origin]; allowed {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Credentials", "true")
			}
		}

		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS, HEAD")
		w.Header().
			Set(
				"Access-Control-Allow-Headers",
				"Accept, Authorization, Cache-Control, Content-Type, DNT, If-Modified-Since, Keep-Alive, "+
					"Origin, User-Agent, X-Requested-With, X-Request-Id, X-Auth-Mode, X-Access-Token, "+
					"Accept-Language, X-Timezone",
			)

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
