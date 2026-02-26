package workers

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"golang.org/x/oauth2"
	"hlthompson.dev/audio-archive-auth/internal/db"
	"hlthompson.dev/audio-archive-auth/internal/db/generated"
)

// SpotifyTokenRefreshWorker handles refreshing spotify tokens
type SpotifyTokenRefreshWorker struct {
	store        *db.Store
	clientID     string
	clientSecret string
	expiryBuffer int
}

func NewSpotifyTokenRefreshWorker(store *db.Store, clientID string, clientSecret string) *SpotifyTokenRefreshWorker {
	return &SpotifyTokenRefreshWorker{
		store:        store,
		clientID:     clientID,
		clientSecret: clientSecret,
	}
}

// RefreshTokens takes in a list of possibly stale credentials
// fetched from the database and refreshes the old ones
//
// This method also handles updating the database credentials
func (w *SpotifyTokenRefreshWorker) RefreshTokens(ctx context.Context, credentials []generated.UsersSpotifyCredential) ([]string, error) {
	userIds := make([]uuid.UUID, len(credentials))
	tokens := make([]string, len(credentials))
	expiry := make([]int32, len(credentials)) // Largely redundant given that expiry intervals are not dynamic
	for i, credential := range credentials {
		userIds[i] = credential.UserID
		tokens[i] = credential.AccessToken
		expiry[i] = credential.ExpiresIn
	}

	var wg sync.WaitGroup

	for i, id := range credentials {
		if credentials[i].ExpiresAt.After(time.Now().Add(time.Duration(w.expiryBuffer) * time.Second)) {
			continue
		}
		wg.Add(1)
		go func(index int, credential generated.UsersSpotifyCredential) {
			defer wg.Done()
			token, err := w.refreshToken(credential)
			if err != nil {
				return
			}
			tokens[index] = token.AccessToken
			expiry[index] = int32(token.ExpiresIn)
		}(i, id)
	}

	wg.Wait()

	// Store new tokens in database
	// Even unchanged tokens are "updated" for simplicity
	w.store.BatchUpdateSpotifyCredentials(ctx, userIds, tokens, expiry)

	return tokens, nil
}

// refreshToken refreshes a single stale token
func (w *SpotifyTokenRefreshWorker) refreshToken(credential generated.UsersSpotifyCredential) (oauth2.Token, error) {
	// Request new tokens
	data := url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {credential.RefreshToken},
		"client_id":     {w.clientID},
	}

	req, err := http.NewRequest("POST", "https://accounts.spotify.com/api/token", strings.NewReader(data.Encode()))
	if err != nil {
		return oauth2.Token{}, err
	}

	credentialToken := base64.StdEncoding.EncodeToString([]byte(w.clientID + ":" + w.clientSecret))
	req.Header.Set("Authorization", "Basic "+credentialToken)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return oauth2.Token{}, err
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return oauth2.Token{}, err
	}
	resp.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
	fmt.Println(string(bodyBytes))

	// Parse response
	var token oauth2.Token
	if err := json.NewDecoder(resp.Body).Decode(&token); err != nil {
		fmt.Println("Could not decode")
		return oauth2.Token{}, err
	}

	defer resp.Body.Close()
	return token, nil
}
