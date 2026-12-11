package server

import (
	"context"
	"net/http"
	"time"

	"coursework/internal/auth"
	"coursework/internal/database"
	"coursework/internal/response"
	"coursework/internal/sessions"
	"coursework/internal/users"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type HealthResponse struct {
	Status   string `json:"status"`
	Database string `json:"database"`
}

func NewRouter(db *mongo.Database, cookieSecure bool) *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	userRepo := users.NewRepository(db)
	sessionRepo := sessions.NewRepository(db)

	authHandler := auth.NewHandler(
		userRepo,
		sessionRepo,
		cookieSecure,
	)

	r.Route("/api", func(r chi.Router) {
		r.Get("/health", healthHandler(db))

		auth.Routes(r, authHandler)

		r.NotFound(func(w http.ResponseWriter, r *http.Request) {
			response.Error(
				w,
				http.StatusNotFound,
				"Маршрут не найден",
			)
		})
	})

	return r
}

func healthHandler(db *mongo.Database) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(
			r.Context(),
			3*time.Second,
		)
		defer cancel()

		w.Header().Set("Cache-Control", "no-store")

		err := database.Ping(ctx, db)
		if err != nil {
			response.JSON(w, http.StatusServiceUnavailable, HealthResponse{
				Status:   "error",
				Database: "disconnected",
			})
			return
		}

		response.JSON(w, http.StatusOK, HealthResponse{
			Status:   "ok",
			Database: "connected",
		})
	}
}
