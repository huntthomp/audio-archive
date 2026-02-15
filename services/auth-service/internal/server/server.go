package server

import (
	"net/http"

	"hlthompson.dev/audio-archive-auth/internal/config"
	"hlthompson.dev/audio-archive-auth/internal/db"
	"hlthompson.dev/audio-archive-auth/internal/routes"
)

// NewServer creates an http Handler to handle all routes.
//
// All routes are specified in routes.go
func NewServer(
	config *config.Config,
	dbStore *db.Store,
) http.Handler {
	mux := http.NewServeMux()
	routes.AddRoutes(
		mux,
		*config,
		*dbStore,
	)
	var handler http.Handler = mux
	// Middleware
	return handler
}
