package auth

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"time"

	"coursework/internal/response"
	"coursework/internal/security"
	"coursework/internal/sessions"
	"coursework/internal/users"

	"go.mongodb.org/mongo-driver/v2/mongo"
)

const (
	cookieName      = "session"
	sessionLifetime = 12 * time.Hour
)

type Handler struct {
	userRepo     *users.Repository
	sessionRepo  *sessions.Repository
	cookieSecure bool
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type MeResponse struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	FullName      string `json:"fullName"`
	Role          string `json:"role"`
	PortfolioSlug string `json:"portfolioSlug,omitempty"`
	PortfolioURL  string `json:"portfolioUrl,omitempty"`
	CSRFToken     string `json:"csrfToken"`
}

func NewHandler(
	userRepo *users.Repository,
	sessionRepo *sessions.Repository,
	cookieSecure bool,
) *Handler {
	return &Handler{
		userRepo:     userRepo,
		sessionRepo:  sessionRepo,
		cookieSecure: cookieSecure,
	}
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	contentType, _, err := mime.ParseMediaType(
		r.Header.Get("Content-Type"),
	)

	if err != nil || contentType != "application/json" {
		response.Error(
			w,
			http.StatusUnsupportedMediaType,
			"Ожидается JSON",
		)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 8192)

	var req LoginRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		response.Error(
			w,
			http.StatusBadRequest,
			"Некорректные данные",
		)
		return
	}

	if err := decoder.Decode(new(any)); err != io.EOF {
		response.Error(
			w,
			http.StatusBadRequest,
			"Некорректные данные",
		)
		return
	}

	req.Email = users.NormalizeEmail(req.Email)

	if req.Email == "" ||
		len(req.Email) > 254 ||
		req.Password == "" ||
		len(req.Password) > 1024 {
		response.Error(
			w,
			http.StatusBadRequest,
			"Проверьте email и пароль",
		)
		return
	}

	ctx, cancel := context.WithTimeout(
		r.Context(),
		10*time.Second,
	)
	defer cancel()

	user, err := h.userRepo.FindByEmail(ctx, req.Email)

	if errors.Is(err, mongo.ErrNoDocuments) {
		response.Error(
			w,
			http.StatusUnauthorized,
			"Неверный email или пароль",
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

	if !security.VerifyPassword(req.Password, user.PasswordHash) {
		response.Error(
			w,
			http.StatusUnauthorized,
			"Неверный email или пароль",
		)
		return
	}

	token, err := security.GenerateToken()
	if err != nil {
		response.Error(
			w,
			http.StatusInternalServerError,
			"Ошибка создания токена",
		)
		return
	}

	csrfToken, err := security.GenerateToken()
	if err != nil {
		response.Error(
			w,
			http.StatusInternalServerError,
			"Ошибка создания CSRF-токена",
		)
		return
	}

	now := time.Now().UTC()

	session := sessions.Session{
		TokenHash: security.HashToken(token),
		UserID:    user.ID,
		CSRFToken: csrfToken,
		CreatedAt: now,
		ExpiresAt: now.Add(sessionLifetime),
	}

	if err := h.sessionRepo.Create(ctx, session); err != nil {
		response.Error(
			w,
			http.StatusInternalServerError,
			"Ошибка создания сессии",
		)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
		Expires:  session.ExpiresAt,
		MaxAge:   int(sessionLifetime.Seconds()),
	})

	response.JSON(
		w,
		http.StatusOK,
		makeMeResponse(user, session.CSRFToken),
	)
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	data, ok := Current(r)

	if !ok {
		response.Error(
			w,
			http.StatusUnauthorized,
			"Необходима авторизация",
		)
		return
	}

	response.JSON(
		w,
		http.StatusOK,
		makeMeResponse(data.User, data.Session.CSRFToken),
	)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	data, ok := Current(r)

	if !ok {
		response.Error(
			w,
			http.StatusUnauthorized,
			"Необходима авторизация",
		)
		return
	}

	ctx, cancel := context.WithTimeout(
		r.Context(),
		5*time.Second,
	)
	defer cancel()

	err := h.sessionRepo.DeleteByTokenHash(
		ctx,
		data.Session.TokenHash,
	)

	if err != nil {
		response.Error(
			w,
			http.StatusInternalServerError,
			"Ошибка удаления сессии",
		)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0).UTC(),
	})

	response.JSON(w, http.StatusOK, map[string]string{
		"message": "Вы вышли из аккаунта",
	})
}

func makeMeResponse(user users.User, csrfToken string) MeResponse {
	result := MeResponse{
		ID:            user.ID.Hex(),
		Email:         user.Email,
		FullName:      user.FullName,
		Role:          user.Role,
		PortfolioSlug: user.PortfolioSlug,
		CSRFToken:     csrfToken,
	}

	if user.PortfolioSlug != "" {
		result.PortfolioURL = "/p/" + user.PortfolioSlug
	}

	return result
}
