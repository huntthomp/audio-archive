package handlers

import (
	"fmt"
	"net/http"

	"hlthompson.dev/audio-archive-auth/internal/auth"
	reqeusterrors "hlthompson.dev/audio-archive-auth/internal/errors"
)

// HandleRefresh refreshes jwt tokens
//
// HandleRefresh generates both a new access token and refresh token
func (h *Handler) HandleRefresh() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		refreshToken, err := h.cookieService.GetCookie(r, "refresh_token")
		refreshTokenHash := auth.HashToken(refreshToken)
		if err != nil {
			reqeusterrors.WriteError(w, reqeusterrors.
				ErrNoToken.
				WithErr(err, "No token provided"))
			return
		}

		// Stateless validation
		refreshTokenClaims, err := h.jwtService.ValidateRefreshToken(refreshToken)
		if err != nil {
			reqeusterrors.WriteError(w, reqeusterrors.
				ErrBadToken.
				WithErr(err, "Invalid token provided"))
			return
		}

		// Stateful validation
		activeUserSession, err := h.db.GetValidSession(ctx, refreshTokenHash)
		if err != nil {
			reqeusterrors.WriteError(w, reqeusterrors.
				ErrNoActiveSession.
				WithErr(err, "No active session found for user"))
			return
		}

		// Updates user session in database and generates new tokens
		accessToken, refreshToken, err := h.updateUserSession(ctx, r, activeUserSession)
		if err != nil {
			reqeusterrors.WriteError(w, reqeusterrors.
				ErrInternal.
				WithErr(err, "Error handling user session (/refresh)"))
			return
		}

		// Set client tokens cookies
		h.cookieService.SetCookie(w, "access_token", h.config.AccessTokenLifetime, accessToken)
		h.cookieService.SetCookie(w, "refresh_token", h.config.RefreshTokenLifetime, refreshToken)

		fmt.Println("Active user session: " + activeUserSession.SessionStatus)
		fmt.Println(activeUserSession.UserID)

		w.Header().Set("X-User", refreshTokenClaims.Subject)
	})
}
