package certificates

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
		collection: db.Collection("certificates"),
	}
}

func (r *Repository) Create(
	ctx context.Context,
	certificate Certificate,
) error {
	_, err := r.collection.InsertOne(ctx, certificate)

	return err
}

func (r *Repository) FindByID(
	ctx context.Context,
	id bson.ObjectID,
) (Certificate, error) {
	var certificate Certificate

	err := r.collection.FindOne(ctx, bson.M{
		"_id": id,
	}).Decode(&certificate)

	return certificate, err
}

func (r *Repository) FindByPublicID(
	ctx context.Context,
	publicID string,
) (Certificate, error) {
	var certificate Certificate

	err := r.collection.FindOne(ctx, bson.M{
		"publicId": publicID,
	}).Decode(&certificate)

	return certificate, err
}

func (r *Repository) FindByOrganizationID(
	ctx context.Context,
	organizationID bson.ObjectID,
) ([]Certificate, error) {
	filter := bson.M{
		"organizationId": organizationID,
	}

	opts := options.Find().SetSort(bson.D{
		{Key: "issuedAt", Value: -1},
	})

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}

	defer cursor.Close(ctx)

	result := make([]Certificate, 0)

	if err := cursor.All(ctx, &result); err != nil {
		return nil, err
	}

	return result, nil
}
