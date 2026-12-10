package organizations

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Repository struct {
	collection *mongo.Collection
}

func NewRepository(db *mongo.Database) *Repository {
	return &Repository{
		collection: db.Collection("organizations"),
	}
}

func (r *Repository) FindByID(
	ctx context.Context,
	id bson.ObjectID,
) (Organization, error) {
	var organization Organization

	err := r.collection.FindOne(ctx, bson.M{
		"_id": id,
	}).Decode(&organization)

	return organization, err
}

func (r *Repository) FindByCode(
	ctx context.Context,
	code string,
) (Organization, error) {
	var organization Organization

	err := r.collection.FindOne(ctx, bson.M{
		"code": code,
	}).Decode(&organization)

	return organization, err
}

func (r *Repository) Ensure(
	ctx context.Context,
	organization Organization,
) (Organization, error) {
	filter := bson.M{
		"code": organization.Code,
	}

	update := bson.M{
		"$setOnInsert": organization,
	}

	opts := options.FindOneAndUpdate().
		SetUpsert(true).
		SetReturnDocument(options.After)

	var result Organization

	err := r.collection.FindOneAndUpdate(
		ctx,
		filter,
		update,
		opts,
	).Decode(&result)

	return result, err
}
