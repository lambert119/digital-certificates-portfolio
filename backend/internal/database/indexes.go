package database

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func CreateIndexes(ctx context.Context, db *mongo.Database) error {
	indexes := map[string][]mongo.IndexModel{
		"organizations": {
			{
				Keys: bson.D{
					{Key: "code", Value: 1},
				},
				Options: options.Index().SetUnique(true),
			},
		},
		"users": {
			{
				Keys: bson.D{
					{Key: "email", Value: 1},
				},
				Options: options.Index().SetUnique(true),
			},
			{
				Keys: bson.D{
					{Key: "portfolioSlug", Value: 1},
				},
				Options: options.Index().
					SetUnique(true).
					SetPartialFilterExpression(bson.M{
						"portfolioSlug": bson.M{
							"$type": "string",
						},
					}),
			},
		},
		"sessions": {
			{
				Keys: bson.D{
					{Key: "tokenHash", Value: 1},
				},
				Options: options.Index().SetUnique(true),
			},
			{
				Keys: bson.D{
					{Key: "expiresAt", Value: 1},
				},
				Options: options.Index().SetExpireAfterSeconds(0),
			},
		},
		"certificates": {
			{
				Keys: bson.D{
					{Key: "publicId", Value: 1},
				},
				Options: options.Index().SetUnique(true),
			},
			{
				Keys: bson.D{
					{Key: "organizationId", Value: 1},
					{Key: "issuedAt", Value: -1},
				},
			},
			{
				Keys: bson.D{
					{Key: "graduateId", Value: 1},
					{Key: "issuedAt", Value: -1},
				},
			},
			{
				Keys: bson.D{
					{Key: "graduateId", Value: 1},
					{Key: "status", Value: 1},
					{Key: "visibleInPortfolio", Value: 1},
					{Key: "issuedAt", Value: -1},
				},
			},
		},
	}

	for collection, models := range indexes {
		_, err := db.Collection(collection).
			Indexes().
			CreateMany(ctx, models)

		if err != nil {
			return fmt.Errorf(
				"failed to create indexes for %s: %w",
				collection,
				err,
			)
		}
	}

	return nil
}
