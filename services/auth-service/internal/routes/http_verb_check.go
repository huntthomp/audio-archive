package routes

import (
	"net/http"
	"strings"
)

// Methods acts to only allow the specified HTTP verbs
func Methods(allowed ...string) func(http.Handler) http.Handler {
	allowedSet := make(map[string]struct{}, len(allowed))
	for _, m := range allowed {
		allowedSet[m] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, ok := allowedSet[r.Method]; !ok {
				w.Header().Set("Allow", allowedHeader(allowed))
				w.WriteHeader(http.StatusMethodNotAllowed)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func allowedHeader(methods []string) string {
	return strings.Join(methods, ", ")
}
