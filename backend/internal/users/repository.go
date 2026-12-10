package users

import (
	"context"
	"strings"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Repository struct {
	collection *mongo.Collection
}

func NewRepository(db *mongo.Database) *Repository {
	return &Repository{
		collection: db.Collection("users"),
	}
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func (r *Repository) FindByID(
	ctx context.Context,
	id bson.ObjectID,
) (User, error) {
	var user User

	err := r.collection.FindOne(ctx, bson.M{
		"_id": id,
	}).Decode(&user)

	return user, err
}

func (r *Repository) FindByEmail(
	ctx context.Context,
	email string,
) (User, error) {
	var user User

	err := r.collection.FindOne(ctx, bson.M{
		"email": NormalizeEmail(email),
	}).Decode(&user)

	return user, err
}

func (r *Repository) FindByPortfolioSlug(
	ctx context.Context,
	slug string,
) (User, error) {
	var user User

	err := r.collection.FindOne(ctx, bson.M{
		"portfolioSlug": slug,
		"role":          RoleGraduate,
	}).Decode(&user)

	return user, err
}

func (r *Repository) Ensure(
	ctx context.Context,
	user User,
) (User, error) {
	user.Email = NormalizeEmail(user.Email)

	filter := bson.M{
		"email": user.Email,
	}

	update := bson.M{
		"$setOnInsert": user,
	}

	opts := options.FindOneAndUpdate().
		SetUpsert(true).
		SetReturnDocument(options.After)

	var result User

	err := r.collection.FindOneAndUpdate(
		ctx,
		filter,
		update,
		opts,
	).Decode(&result)

	return result, err
}
