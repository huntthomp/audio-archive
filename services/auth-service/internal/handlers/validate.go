package handlers

import (
	"net/http"

	requesterrors "hlthompson.dev/audio-archive-auth/internal/errors"
)

// HandleValidate is used to verify users
//
// Performs a stateless validation.
// User's sessions are revoked by invalidating the user's refresh token
func (h *Handler) HandleValidate() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		accessTokenString, err := h.cookieService.GetCookie(r, "access_token")
		if err != nil {
			requesterrors.WriteError(w, requesterrors.
				ErrNoToken.
				WithErr(err, "No token provided"))
			return
		}

		accessTokenClaims, err := h.jwtService.ValidateAccessToken(accessTokenString)
		if err != nil {
			requesterrors.WriteError(w, requesterrors.
				ErrBadToken.
				WithErr(err, "Invalid token provided"))
			return
		}

		w.Header().Set("X-User", accessTokenClaims.Subject)
	})
}
