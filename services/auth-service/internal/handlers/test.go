package handlers

import "net/http"

// HandleTest is a debug route
//
// This route displays text based on the query string "text" parameter
func (h *Handler) HandleTest() http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			text := r.URL.Query().Get("text")
			if text == "" {
				text = "Hello World!"
			}

			w.Header().Set("Content-Type", "text/plain")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(text))
		},
	)
}
