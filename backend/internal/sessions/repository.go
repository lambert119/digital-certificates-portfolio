package sessions

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Repository struct {
	collection *mongo.Collection
}

func NewRepository(db *mongo.Database) *Repository {
	return &Repository{
		collection: db.Collection("sessions"),
	}
}

func (r *Repository) Create(
	ctx context.Context,
	session Session,
) error {
	_, err := r.collection.InsertOne(ctx, session)

	return err
}

func (r *Repository) FindActiveByTokenHash(
	ctx context.Context,
	tokenHash string,
) (Session, error) {
	var session Session

	filter := bson.M{
		"tokenHash": tokenHash,
		"expiresAt": bson.M{
			"$gt": time.Now().UTC(),
		},
	}

	err := r.collection.FindOne(ctx, filter).Decode(&session)

	return session, err
}

func (r *Repository) DeleteByTokenHash(
	ctx context.Context,
	tokenHash string,
) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{
		"tokenHash": tokenHash,
	})

	return err
}
