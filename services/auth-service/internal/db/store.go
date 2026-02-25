package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"golang.org/x/oauth2"
	"hlthompson.dev/audio-archive-auth/internal/db/generated"
	"hlthompson.dev/audio-archive-auth/internal/messaging"
	"hlthompson.dev/audio-archive-auth/internal/spotify"
)

// Store acts an an abstraction layer for any database related operations
//
// Some functions are largely redundant, however Store unifies transactional logic
// for some operations such as user updating/creation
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

// Ingest user handles upserting the user and user's spotify credentials,
// as well as publishing events to the outbox table to be broadcasted to RabbitMQ
func (s *Store) IngestUser(
	ctx context.Context,
	spotifyUser spotify.SpotifyUser,
	token *oauth2.Token,
	outboxService *messaging.OutboxService,
) (
	generated.UsersUser,
	generated.UsersSpotifyCredential,
	generated.InfraOutboxEvent,
	error) {

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return generated.UsersUser{},
			generated.UsersSpotifyCredential{},
			generated.InfraOutboxEvent{},
			err
	}

	qtx := s.q.WithTx(tx)

	// Ensure rollback
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	// NOTE: if the user already exists then this uuid is not used
	// The returned id MUST be used when updating credentials for example
	userID := uuid.New()

	// Upsert user
	upsertUserParams := generated.UpsertUserParams{
		ID:              userID,
		SpotifyUserID:   spotifyUser.ID,
		DisplayName:     sql.NullString{String: spotifyUser.DisplayName, Valid: spotifyUser.DisplayName != ""},
		ProfileImageUrl: sql.NullString{String: spotifyUser.Images[0].URL, Valid: spotifyUser.Images[0].URL != ""},
		Email:           sql.NullString{String: spotifyUser.Email, Valid: spotifyUser.Email != ""},
		Country:         sql.NullString{String: spotifyUser.Country, Valid: spotifyUser.Country != ""},
		Product:         sql.NullString{String: spotifyUser.Product, Valid: spotifyUser.Product != ""},
		LastLogin:       time.Now(),
	}

	user, err := qtx.UpsertUser(ctx, upsertUserParams)
	if err != nil {
		return generated.UsersUser{},
			generated.UsersSpotifyCredential{},
			generated.InfraOutboxEvent{},
			err
	}
	userID = user.ID

	// Upsert credentials
	upsertUserCredentialsParams := generated.UpsertSpotifyCredentialsParams{
		UserID:       userID,
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		ExpiresIn:    int32(token.ExpiresIn),
		ExpiresAt:    token.Expiry,
	}

	spotifyCredentials, err := qtx.UpsertSpotifyCredentials(ctx, upsertUserCredentialsParams)
	if err != nil {
		return generated.UsersUser{},
			generated.UsersSpotifyCredential{},
			generated.InfraOutboxEvent{},
			err
	}

	// Create outbox event
	eventData := messaging.UserUpdated{
		UserID:    userID,
		SpotifyID: spotifyUser.ID,
		Status:    user.AccountStatus,
	}
	event := outboxService.GenerateEvent("user.updated", eventData)

	eventBytes, err := json.Marshal(event)
	if err != nil {
		return generated.UsersUser{},
			generated.UsersSpotifyCredential{},
			generated.InfraOutboxEvent{},
			err
	}

	createOutboxEventParams := generated.CreateOutboxEventParams{
		ID:        event.EventID,
		EventType: event.EventType,
		Payload:   json.RawMessage(eventBytes),
	}

	outboxEvent, err := qtx.CreateOutboxEvent(ctx, createOutboxEventParams)
	if err != nil {
		return generated.UsersUser{},
			generated.UsersSpotifyCredential{},
			generated.InfraOutboxEvent{},
			err
	}

	// Commit trasaction
	if err = tx.Commit(); err != nil {
		return generated.UsersUser{},
			generated.UsersSpotifyCredential{},
			generated.InfraOutboxEvent{},
			err
	}

	return user, spotifyCredentials, outboxEvent, nil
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

func (s *Store) GetUnpublishedOutboxEvents(
	ctx context.Context,
) ([]generated.InfraOutboxEvent, error) {
	return s.q.GetUnpublishedOutboxEvents(ctx)
}

func (s *Store) UpdateOutboxEvent(
	ctx context.Context,
	updateOutboxEventParams generated.UpdateOutboxEventParams,
) (generated.InfraOutboxEvent, error) {
	return s.q.UpdateOutboxEvent(ctx, updateOutboxEventParams)
}

func (s *Store) GetUserCredentials(
	ctx context.Context,
	uuids []uuid.UUID,
) ([]generated.UsersSpotifyCredential, error) {
	return s.q.GetUsersByIds(ctx, uuids)
}

func (s *Store) BatchUpdateSpotifyCredentials(
	ctx context.Context,
	userIDs []uuid.UUID,
	accessTokens []string,
	expiresIn []int32,
) error {
	params := generated.BatchUpdateSpotifyCredentialsParams{
		UserIds:      userIDs,
		AccessTokens: accessTokens,
		ExpiresIn:    expiresIn,
	}

	return s.q.BatchUpdateSpotifyCredentials(ctx, params)
}
