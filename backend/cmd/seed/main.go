package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"time"

	"coursework/internal/config"
	"coursework/internal/database"
	"coursework/internal/organizations"
	"coursework/internal/security"
	"coursework/internal/users"

	"flag"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	resetPasswords := flag.Bool("reset-passwords", false, "Reset demo passwords")
	flag.Parse()

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	password := os.Getenv("DEMO_PASSWORD")

	if password == "" {
		return errors.New("DEMO_PASSWORD is required")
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
	defer cancel()

	if err := database.CreateIndexes(ctx, db); err != nil {
		return err
	}

	organizationRepo := organizations.NewRepository(db)
	userRepo := users.NewRepository(db)

	profile, err := organizationRepo.Ensure(ctx, organizations.Organization{
		Name: "Учебный центр «Профиль»",
		Code: "profile",
	})
	if err != nil {
		return err
	}

	academy, err := organizationRepo.Ensure(ctx, organizations.Organization{
		Name: "Академия цифровых технологий",
		Code: "digital-academy",
	})
	if err != nil {
		return err
	}

	now := time.Now().UTC()

	demoUsers := []users.User{
		{
			Email:          "issuer1@example.test",
			FullName:       "Александр Иванов",
			Role:           users.RoleIssuer,
			OrganizationID: profile.ID,
			CreatedAt:      now,
		},
		{
			Email:          "issuer2@example.test",
			FullName:       "Дмитрий Соколов",
			Role:           users.RoleIssuer,
			OrganizationID: academy.ID,
			CreatedAt:      now,
		},
		{
			Email:         "anna@example.test",
			FullName:      "Анна Смирнова",
			Role:          users.RoleGraduate,
			PortfolioSlug: "anna-smirnova",
			CreatedAt:     now,
		},
		{
			Email:         "maxim@example.test",
			FullName:      "Максим Волков",
			Role:          users.RoleGraduate,
			PortfolioSlug: "maxim-volkov",
			CreatedAt:     now,
		},
	}

	for _, user := range demoUsers {
		hash, err := security.HashPassword(password)
		if err != nil {
			return err
		}

		user.PasswordHash = hash

		result, err := userRepo.Ensure(ctx, user)
		if err != nil {
			return fmt.Errorf("failed to seed user %s: %w", user.Email, err)
		}

		if result.Role != user.Role ||
			result.OrganizationID != user.OrganizationID ||
			result.PortfolioSlug != user.PortfolioSlug {
			return fmt.Errorf("existing user has unexpected data: %s", user.Email)
		}

		if *resetPasswords {
			_, err := db.Collection("users").UpdateOne(
				ctx,
				bson.M{"_id": result.ID},
				bson.M{
					"$set": bson.M{
						"passwordHash": hash,
					},
				},
			)
			if err != nil {
				return err
			}

			_, err = db.Collection("sessions").DeleteMany(
				ctx,
				bson.M{"userId": result.ID},
			)
			if err != nil {
				return err
			}

			log.Println("Password updated:", result.Email)
		}

		log.Println("User ready:", result.Email)
	}

	log.Println("Demo data initialized")

	return nil
}
