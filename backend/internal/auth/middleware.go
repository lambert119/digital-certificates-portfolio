package auth

import (
	"context"
	"crypto/subtle"
	"errors"
	"net/http"
	"time"

	"coursework/internal/response"
	"coursework/internal/security"
	"coursework/internal/sessions"
	"coursework/internal/users"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

type contextKey int

const authContextKey contextKey = iota

type AuthData struct {
	User    users.User
	Session sessions.Session
}

func Current(r *http.Request) (AuthData, bool) {
	data, ok := r.Context().Value(authContextKey).(AuthData)

	return data, ok
}

func (h *Handler) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")

		cookie, err := r.Cookie(cookieName)

		if err != nil || len(cookie.Value) != 64 {
			response.Error(
				w,
				http.StatusUnauthorized,
				"Необходима авторизация",
			)
			return
		}

		tokenHash := security.HashToken(cookie.Value)

		ctx, cancel := context.WithTimeout(
			r.Context(),
			5*time.Second,
		)
		defer cancel()

		session, err := h.sessionRepo.FindActiveByTokenHash(
			ctx,
			tokenHash,
		)

		if errors.Is(err, mongo.ErrNoDocuments) {
			response.Error(
				w,
				http.StatusUnauthorized,
				"Сессия недействительна или истекла",
			)
			return
		}

		if err != nil {
			response.Error(
				w,
				http.StatusInternalServerError,
				"Ошибка проверки сессии",
			)
			return
		}

		user, err := h.userRepo.FindByID(ctx, session.UserID)

		if errors.Is(err, mongo.ErrNoDocuments) {
			response.Error(
				w,
				http.StatusUnauthorized,
				"Пользователь не найден",
			)
			return
		}

		if err != nil {
			response.Error(
				w,
				http.StatusInternalServerError,
				"Ошибка получения пользователя",
			)
			return
		}

		data := AuthData{
			User:    user,
			Session: session,
		}

		requestContext := context.WithValue(
			r.Context(),
			authContextKey,
			data,
		)

		next.ServeHTTP(w, r.WithContext(requestContext))
	})
}

func CSRFMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		data, ok := Current(r)

		if !ok {
			response.Error(
				w,
				http.StatusUnauthorized,
				"Необходима авторизация",
			)
			return
		}

		token := r.Header.Get("X-CSRF-Token")

		if token == "" || subtle.ConstantTimeCompare(
			[]byte(token),
			[]byte(data.Session.CSRFToken),
		) != 1 {
			response.Error(
				w,
				http.StatusForbidden,
				"Недействительный CSRF-токен",
			)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func RequireRole(role string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			data, ok := Current(r)

			if !ok {
				response.Error(
					w,
					http.StatusUnauthorized,
					"Необходима авторизация",
				)
				return
			}

			if data.User.Role != role {
				response.Error(
					w,
					http.StatusForbidden,
					"Недостаточно прав",
				)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
