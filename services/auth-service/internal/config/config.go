package config

import (
	"os"
	"strconv"
	"strings"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/spotify"
)

type Config struct {
	Host                            string
	PublicHost                      string
	Port                            string
	DBConnectionString              string
	RabbitMQConnectionString        string
	JWTSecret                       string
	SessionSecret                   string
	AccessTokenLifetime             int
	RefreshTokenLifetime            int
	SpotifyOAuthConfig              oauth2.Config
	SpotifyTokenRefreshExpiryBuffer int
}

func LoadConfig() Config {
	accessTokenTimeout, err := strconv.Atoi(getEnv("ACCESS_TOKEN_LIFETIME", "0"))
	if err != nil || accessTokenTimeout == 0 {
		accessTokenTimeout = 60 * 15
	}

	refreshTokenTimeout, err := strconv.Atoi(getEnv("REFRESH_TOKEN_LIFETIME", "0"))
	if err != nil || refreshTokenTimeout == 0 {
		refreshTokenTimeout = 86400 * 7
	}

	config := Config{
		Host:                            getEnv("HOST", "0.0.0.0"),
		PublicHost:                      getEnv("PUBLIC_HOST", ""),
		Port:                            getEnv("PORT", "8080"),
		DBConnectionString:              getEnv("DB_CONNECTION_STRING", ""),
		RabbitMQConnectionString:        getEnv("RABBIT_MQ_CONNECTION_STRING", ""),
		JWTSecret:                       getEnv("JWT_SECRET", ""),
		SessionSecret:                   getEnv("SESSION_SECRET", ""),
		AccessTokenLifetime:             accessTokenTimeout,
		RefreshTokenLifetime:            refreshTokenTimeout,
		SpotifyOAuthConfig:              loadSpotifyOAuthConfig(),
		SpotifyTokenRefreshExpiryBuffer: 5 * 60,
	}
	return config
}

func loadSpotifyOAuthConfig() oauth2.Config {
	config := oauth2.Config{
		ClientID:     getEnv("SPOTIFY_CLIENT_ID", ""),
		ClientSecret: getEnv("SPOTIFY_SECRET", ""),
		RedirectURL:  "https://" + getEnv("SPOTIFY_REDIRECT_HOST", "") + "/auth/spotify/callback",
		Scopes:       strings.Split(getEnv("SPOTIFY_SCOPES", ""), ","),
		Endpoint:     spotify.Endpoint,
	}

	return config
}

// getEnv gets an environment variable
//
// A helper method to easily allow setting default values
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
