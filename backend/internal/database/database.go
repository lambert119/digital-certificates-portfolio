package database

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo/readpref"
)

func Connect(uri string, username string, password string) (*mongo.Client, error) {
	opts := options.Client().ApplyURI(uri).SetAuth(options.Credential{
		Username:   username,
		Password:   password,
		AuthSource: "admin",
	}).SetServerSelectionTimeout(5 * time.Second)

	client, err := mongo.Connect(opts)

	if err != nil {
		return nil, err
	}

	return client, nil
}

func Ping(ctx context.Context, db *mongo.Database) error {
	return db.Client().Ping(ctx, readpref.Primary())
}
