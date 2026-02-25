package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/sessions"
	"golang.org/x/oauth2"
	"hlthompson.dev/audio-archive-auth/internal/auth"
	"hlthompson.dev/audio-archive-auth/internal/config"
	"hlthompson.dev/audio-archive-auth/internal/db"
	"hlthompson.dev/audio-archive-auth/internal/db/generated"
	"hlthompson.dev/audio-archive-auth/internal/messaging"
	"hlthompson.dev/audio-archive-auth/internal/spotify"
	"hlthompson.dev/audio-archive-auth/internal/workers"
)

// Handler unifies configuration and services for all routes
type Handler struct {
	store                 *sessions.CookieStore
	db                    db.Store
	config                config.Config
	jwtService            *auth.JWTService
	cookieService         *auth.CookieService
	outboxService         *messaging.OutboxService
	spotifyRefreshService *workers.SpotifyTokenRefreshWorker
}

func NewHandler(
	store *sessions.CookieStore,
	db db.Store,
	config config.Config,
	jwtService *auth.JWTService,
	cookieService *auth.CookieService,
	outboxService *messaging.OutboxService,
	spotifyRefreshService *workers.SpotifyTokenRefreshWorker,
) *Handler {
	return &Handler{
		store:                 store,
		db:                    db,
		config:                config,
		jwtService:            jwtService,
		cookieService:         cookieService,
		outboxService:         outboxService,
		spotifyRefreshService: spotifyRefreshService,
	}
}

// fetchSpotifyUser gets a user's accuont information from Spotify
func (h *Handler) fetchSpotifyUser(ctx context.Context, token *oauth2.Token) (spotify.SpotifyUser, error) {
	client := h.config.SpotifyOAuthConfig.Client(ctx, token)
	response, err := client.Get("https://api.spotify.com/v1/me")
	if err != nil {
		return spotify.SpotifyUser{}, err
	}
	defer response.Body.Close()

	var user spotify.SpotifyUser
	if err := json.NewDecoder(response.Body).Decode(&user); err != nil {
		return spotify.SpotifyUser{}, err
	}

	return user, nil
}

// saveUserData persists user data
//
// Users are upserted into a postgres database
// This method also adds an event to the outbox to be broadcasted to RabbitMQ
func (h *Handler) saveUserData(ctx context.Context, spotifyUser spotify.SpotifyUser, token *oauth2.Token) (generated.UsersUser, error) {
	user, _, _, err := h.db.IngestUser(ctx, spotifyUser, token, h.outboxService)

	if err != nil {
		return generated.UsersUser{}, err
	}

	return user, nil
}

// clearSession clears the http session handling state token validation in the OAuth Process
func (h *Handler) clearAuthStateSession(session *sessions.Session, r *http.Request, w http.ResponseWriter) {
	delete(session.Values, "state")
	session.Options.MaxAge = -1
	session.Save(r, w)
}

// handleUserSession handles the session management when a user logs in
//
// This method is used to determine if a new session should be created or a previous session should be updated
// Routes such as /refresh do not utilize this method because the session is always updated, there is no possible ambiguity

// Returns the new access and refresh tokens
func (h *Handler) handleUserSession(ctx context.Context, r *http.Request, user generated.UsersUser) (string, string, error) {
	// Returns an empty string if not present
	refreshToken, _ := h.cookieService.GetCookie(r, "refresh_token")

	// Stateless validation
	_, err := h.jwtService.ValidateRefreshToken(refreshToken)
	if err != nil {
		return h.createNewUserSession(ctx, r, user)
	}

	// Stateful validation
	refreshTokenHash := auth.HashToken(refreshToken)
	activeUserSession, err := h.db.GetValidSession(ctx, refreshTokenHash)
	if err != nil {
		return h.createNewUserSession(ctx, r, user)
	}

	return h.updateUserSession(ctx, r, activeUserSession)
}

// updateUserSession updates a user's past session in the database
//
// Returns the new access and refresh tokens
func (h *Handler) updateUserSession(ctx context.Context, r *http.Request, activeSession generated.UsersSession) (string, string, error) {
	accessToken, refreshToken, err := h.jwtService.RefreshTokens(activeSession.UserID.String(), activeSession.ID.String())
	if err != nil {
		return "", "", err
	}

	updatedUserSession := generated.UpdateUserSessionParams{
		RefreshTokenHash: auth.HashToken(refreshToken),
		IpAddress:        "",
		UserAgent:        r.UserAgent(),
		Expiration:       time.Now().Add(time.Duration(h.config.RefreshTokenLifetime) * time.Second),
		ID:               activeSession.ID,
	}

	_, err = h.db.UpdateUserSession(ctx, updatedUserSession)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

// createNewUserSession creates a new user session in the database
//
// Returns the new access and refresh tokens
func (h *Handler) createNewUserSession(ctx context.Context, r *http.Request, user generated.UsersUser) (string, string, error) {
	sessionID := uuid.New()
	accessToken, refreshToken, err := h.jwtService.RefreshTokens(user.ID.String(), sessionID.String())
	if err != nil {
		return "", "", err
	}

	userSession := generated.CreateUserSessionParams{
		ID:               sessionID,
		UserID:           user.ID,
		RefreshTokenHash: auth.HashToken(refreshToken),
		IpAddress:        "", // Unused currently
		UserAgent:        r.UserAgent(),
		Expiration:       time.Now().Add(time.Duration(h.config.RefreshTokenLifetime) * time.Second),
	}

	_, err = h.db.CreateUserSession(ctx, userSession)
	if err != nil {
		return "", "", err
	}
	return accessToken, refreshToken, nil
}
