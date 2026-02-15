package routes

import (
	"net/http"

	"github.com/gorilla/sessions"
	"hlthompson.dev/audio-archive-auth/internal/auth"
	"hlthompson.dev/audio-archive-auth/internal/config"
	"hlthompson.dev/audio-archive-auth/internal/db"
	"hlthompson.dev/audio-archive-auth/internal/handlers"
)

// AddRoutes centralized all application routes
func AddRoutes(
	mux *http.ServeMux,
	config config.Config,
	dbStore db.Store,
) {
	// Session store
	store := sessions.NewCookieStore([]byte(auth.GenerateToken(32)))
	store.Options = &sessions.Options{
		Domain:   "." + config.PublicHost,
		Path:     "/",
		MaxAge:   600,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
	}

	// Initialize auth services
	jwtService := auth.NewJWTService(
		config.JWTSecret,
		"auth."+config.PublicHost,
		config,
	)

	cookieService := auth.NewCookieService(
		auth.DefaultCookieConfig(config.PublicHost),
	)

	h := handlers.NewHandler(
		store,
		dbStore,
		config,
		jwtService,
		cookieService,
	)

	// Register routes
	mux.Handle("/test", Methods(http.MethodGet)(h.HandleTest()))
	mux.Handle("/auth/spotify/login", Methods(http.MethodGet)(h.HandleSpotifyLogin()))
	mux.Handle("/auth/spotify/callback", Methods(http.MethodGet)(h.HandleSpotifyCallback()))
	mux.Handle("/auth/validate", Methods(http.MethodGet)(h.HandleValidate()))
	mux.Handle("/auth/refresh", Methods(http.MethodPost)(h.HandleRefresh()))
	mux.Handle("/", http.NotFoundHandler())
}
