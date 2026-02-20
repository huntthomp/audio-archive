package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"hlthompson.dev/audio-archive-auth/internal/config"
	"hlthompson.dev/audio-archive-auth/internal/db"
	"hlthompson.dev/audio-archive-auth/internal/workers"

	"hlthompson.dev/audio-archive-auth/internal/server"
)

func main() {
	ctx := context.Background()
	if err := run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	ctx, cancel := signal.NotifyContext(ctx, os.Interrupt)
	defer cancel()

	mainconfig := config.LoadConfig()

	// Database initialization
	databaseConnection, dbStore, err := db.InitDB(mainconfig.DBConnectionString)
	if err != nil {
		return err
	}
	defer databaseConnection.Close()

	// Http server initialization
	srv := server.NewServer(
		&mainconfig,
		dbStore,
	)
	httpServer := &http.Server{
		Addr:    net.JoinHostPort(mainconfig.Host, mainconfig.Port),
		Handler: srv,
	}

	// Run http server
	go func() {
		log.Printf("listening on %s\n", httpServer.Addr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Fprintf(os.Stderr, "error listening and serving: %s\n", err)
		}
	}()

	var wg sync.WaitGroup
	wg.Add(1)

	go func() {
		defer wg.Done()
		<-ctx.Done()
		shutdownCtx := context.Background()
		shutdownCtx, cancel := context.WithTimeout(shutdownCtx, 10*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			fmt.Fprintf(os.Stderr, "error shutting down http server: %s\n", err)
		}
	}()

	workers := workers.NewOutboxWorker(dbStore, mainconfig.RabbitMQConnectionString)

	wg.Add(1)
	go func() {
		defer wg.Done()
		workers.Run(ctx)
	}()

	wg.Wait()
	return nil
}
