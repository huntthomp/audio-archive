package handlers

import (
	"net/http"

	"golang.org/x/oauth2"

	"hlthompson.dev/audio-archive-auth/internal/auth"
	reqeusterrors "hlthompson.dev/audio-archive-auth/internal/errors"
)

// HandleSpotifyLogin redirects users to Spotify's page to start the OAuth process
func (h *Handler) HandleSpotifyLogin() http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			postLoginRedirect := r.URL.Query().Get("r")

			state := auth.GenerateStateToken()
			session, _ := h.store.Get(r, "auth-session")

			session.Values["state"] = state
			session.Values["post_login_redirect"] = postLoginRedirect

			err := session.Save(r, w)
			if err != nil {
				reqeusterrors.WriteError(w, reqeusterrors.
					ErrInternal.
					WithErr(err, "Error saving user session"))
				return
			}

			url := h.config.SpotifyOAuthConfig.AuthCodeURL(
				state,
				oauth2.SetAuthURLParam("show_dialog", "true"),
			)
			http.Redirect(w, r, url, http.StatusTemporaryRedirect)
		},
	)
}
