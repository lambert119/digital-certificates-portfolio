package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"time"

	"coursework/internal/config"
	"coursework/internal/database"
	"coursework/internal/server"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	client, err := database.Connect(
		cfg.MongoURI,
		cfg.MongoUser,
		cfg.MongoPassword,
	)
	if err != nil {
		return err
	}

	defer client.Disconnect(context.Background())

	db := client.Database(cfg.DatabaseName)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)

	err = database.CreateIndexes(ctx, db)
	cancel()

	if err != nil {
		return err
	}

	log.Println("MongoDB indexes initialized")

	router := server.NewRouter(db, cfg.CookieSecure)

	srv := &http.Server{
		Addr:              net.JoinHostPort(cfg.Host, cfg.Port),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Println("Server started on port", cfg.Port)

	return srv.ListenAndServe()
}
