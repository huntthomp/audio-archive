package handlers

import (
	"net/http"

	reqeusterrors "hlthompson.dev/audio-archive-auth/internal/errors"
)

// HandleSpotifyCallback handles the Spotify OAuth callback
func (h *Handler) HandleSpotifyCallback() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		// State validation
		session, err := h.store.Get(r, "auth-session")
		savedState, ok := session.Values["state"].(string)
		if err != nil || !ok {
			reqeusterrors.WriteError(w, reqeusterrors.
				ErrStateNotFound.
				WithErr(err, "User session not found or is invalid"))
			return
		}

		state := r.URL.Query().Get("state")
		if state != savedState {
			reqeusterrors.WriteError(w, reqeusterrors.
				ErrStateMismatch.
				WithErr(err, "User state mismatch"))
			return
		}

		// Code exchange
		code := r.URL.Query().Get("code")
		spotifyToken, err := h.config.SpotifyOAuthConfig.Exchange(ctx, code)
		if err != nil {
			reqeusterrors.WriteError(w, reqeusterrors.
				ErrInternal.
				WithErr(err, "Erorr during spotify code exchange"))
			return
		}

		// Get user info
		spotifyUserData, err := h.fetchSpotifyUser(ctx, spotifyToken)
		if err != nil {
			reqeusterrors.WriteError(w, reqeusterrors.
				ErrInternal.
				WithErr(err, "Error fetching user information from Spotify"))
			return
		}

		// Persist user data in database
		user, err := h.saveUserData(ctx, spotifyUserData, spotifyToken)
		if err != nil {
			reqeusterrors.WriteError(w, reqeusterrors.
				ErrInternal.
				WithErr(err, "Error saving user data to database"))
			return
		}

		// Creates/updates user session in the database and generates tokens
		accessToken, refreshToken, err := h.handleUserSession(ctx, r, user)
		if err != nil {
			reqeusterrors.WriteError(w, reqeusterrors.
				ErrInternal.
				WithErr(err, "Error handling user session (/spotify/callback)"))
			return
		}

		// Set client tokens cookies
		h.cookieService.SetCookie(w, "access_token", h.config.AccessTokenLifetime, accessToken)
		h.cookieService.SetCookie(w, "refresh_token", h.config.RefreshTokenLifetime, refreshToken)

		// Use login redirect if found
		postLoginRedirect, ok := session.Values["post_login_redirect"].(string)
		if postLoginRedirect == "" || !ok {
			postLoginRedirect = "https://" + h.config.PublicHost
		}

		// Clear auth sesssion
		h.clearAuthStateSession(session, r, w)

		http.Redirect(w, r, postLoginRedirect, http.StatusTemporaryRedirect)
	})
}
