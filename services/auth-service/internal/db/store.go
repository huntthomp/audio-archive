package db

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"hlthompson.dev/audio-archive-auth/internal/db/generated"
	"hlthompson.dev/audio-archive-auth/internal/spotify"
)

type Store struct {
	db *sql.DB
	q  *generated.Queries
}

func NewStore(db *sql.DB) *Store {
	return &Store{
		db: db,
		q:  generated.New(db),
	}
}

// InitDB creates a database connection and store object
func InitDB(connectionString string) (*sql.DB, *Store, error) {
	databaseConnection, err := sql.Open("pgx", connectionString)
	if err != nil {
		return nil, nil, err
	}

	if err := databaseConnection.Ping(); err != nil {
		return nil, nil, err
	}

	dbStore := NewStore(databaseConnection)

	return databaseConnection, dbStore, nil
}

func (s *Store) GetAllUsers(ctx context.Context, id int32) ([]generated.UsersUser, error) {
	return s.q.GetAllUsers(ctx)
}

func (s *Store) UpsertUser(
	ctx context.Context,
	spotifyUser spotify.SpotifyUser,
	lastLogin time.Time,
) (generated.UsersUser, error) {

	params := generated.UpsertUserParams{
		SpotifyUserID:   spotifyUser.ID,
		DisplayName:     sql.NullString{String: spotifyUser.DisplayName, Valid: spotifyUser.DisplayName != ""},
		ProfileImageUrl: sql.NullString{String: spotifyUser.Images[0].URL, Valid: spotifyUser.Images[0].URL != ""},
		Email:           sql.NullString{String: spotifyUser.Email, Valid: spotifyUser.Email != ""},
		Country:         sql.NullString{String: spotifyUser.Country, Valid: spotifyUser.Country != ""},
		Product:         sql.NullString{String: spotifyUser.Product, Valid: spotifyUser.Product != ""},
		LastLogin:       sql.NullTime{Time: lastLogin, Valid: !lastLogin.IsZero()},
	}

	return s.q.UpsertUser(ctx, params)
}

func (s *Store) UpsertSpotifyCredentials(
	ctx context.Context,
	userID uuid.UUID,
	refreshToken string,
) (generated.UsersSpotifyCredential, error) {

	params := generated.UpsertSpotifyCredentialsParams{
		UserID:       userID,
		RefreshToken: refreshToken,
	}

	return s.q.UpsertSpotifyCredentials(ctx, params)
}

func (s *Store) CreateUserSession(
	ctx context.Context,
	userSessionParams generated.CreateUserSessionParams,
) (generated.UsersSession, error) {
	return s.q.CreateUserSession(ctx, userSessionParams)
}

func (s *Store) GetValidSession(
	ctx context.Context,
	refreshTokenHash string,
) (generated.UsersSession, error) {
	return s.q.GetValidSession(ctx, refreshTokenHash)
}

func (s *Store) UpdateUserSession(
	ctx context.Context,
	updatedUserSessionParams generated.UpdateUserSessionParams,
) (generated.UsersSession, error) {
	return s.q.UpdateUserSession(ctx, updatedUserSessionParams)
}
