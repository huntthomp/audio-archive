package workers

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"hlthompson.dev/audio-archive-auth/internal/db"
	"hlthompson.dev/audio-archive-auth/internal/db/generated"
	"hlthompson.dev/audio-archive-auth/internal/messaging"
)

type OutboxWorker struct {
	store         *db.Store
	rabbitConnStr string
	publisher     *messaging.RabbitPublisher // nil until connected
}

func NewOutboxWorker(store *db.Store, rabbitConnStr string) *OutboxWorker {
	return &OutboxWorker{
		store:         store,
		rabbitConnStr: rabbitConnStr,
	}
}

func (w *OutboxWorker) Run(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("outbox worker shutting down")
			return
		case <-ticker.C:
			if err := w.ensureConnected(); err != nil {
				log.Printf("outbox worker: broker unavailable, skipping: %s", err)
				continue
			}

			if err := w.processOutbox(ctx); err != nil {
				log.Printf("outbox worker: process error: %s", err)
				// if publish failed, drop the connection so we reconnect next tick
				w.publisher.Close()
				w.publisher = nil
			}
		}
	}
}

func (w *OutboxWorker) ensureConnected() error {
	if w.publisher != nil {
		return nil
	}

	publisher, err := messaging.NewRabbitPublisher(w.rabbitConnStr, "user.events")
	if err != nil {
		return err
	}

	w.publisher = publisher
	log.Println("outbox worker: connected to broker")
	return nil
}

func (w *OutboxWorker) processOutbox(ctx context.Context) error {
	events, err := w.store.GetUnpublishedOutboxEvents(ctx)
	if err != nil {
		fmt.Println("Error getting unpublished events")
		return err
	}

	for _, event := range events {
		if err := w.publisher.Publish(ctx, event.Payload); err != nil {
			updateParamsFailed := generated.UpdateOutboxEventParams{
				ID:            event.ID,
				Status:        "failed",
				RetryCount:    event.RetryCount + 1,
				LastAttemptAt: sql.NullTime{Time: time.Now(), Valid: true},
				PublishedAt:   sql.NullTime{Valid: false},
			}

			_, err2 := w.store.UpdateOutboxEvent(ctx, updateParamsFailed) // Ignore failure
			fmt.Println("Error publishing")
			if err2 != nil {
				fmt.Println("Error updating events ")
			}
			return err
		}

		updateParamsSuccess := generated.UpdateOutboxEventParams{
			ID:            event.ID,
			Status:        "published",
			RetryCount:    event.RetryCount,
			LastAttemptAt: sql.NullTime{Time: time.Now(), Valid: true},
			PublishedAt:   sql.NullTime{Time: time.Now(), Valid: true},
		}

		if _, err := w.store.UpdateOutboxEvent(ctx, updateParamsSuccess); err != nil {
			fmt.Println("Error updating after success")
			return err
		}
	}

	return nil
}
