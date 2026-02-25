package handlers

import (
	"encoding/json"
	"net/http"

	"hlthompson.dev/audio-archive-auth/internal/utils"
)

// HandleSpotifyLogin redirects users to Spotify's page to start the OAuth process
func (h *Handler) HandleSpotifyTokenRefresh() http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()

			var userIDsRaw []string
			if err := json.NewDecoder(r.Body).Decode(&userIDsRaw); err != nil {
				http.Error(w, "invalid request body", http.StatusBadRequest)
				return
			}

			userIDs, err := utils.StringsToUUIDs(userIDsRaw)
			if err != nil {
				http.Error(w, "invalid request body", http.StatusBadRequest)
				return
			}

			credentials, err := h.db.GetUserCredentials(ctx, userIDs)
			if err != nil {
				http.Error(w, "Something went wrong", http.StatusInternalServerError)
				return
			}
			if len(credentials) != len(userIDsRaw) {
				http.Error(w, "invalid request body", http.StatusBadRequest)
				return
			}

			tokens, err := h.spotifyRefreshService.RefreshTokens(ctx, credentials)
			if err != nil {
				http.Error(w, "Something went wrong", http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(tokens)
		},
	)
}
