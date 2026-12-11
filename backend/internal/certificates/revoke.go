package certificates

import (
	"context"
	"errors"
	"net/http"
	"time"

	"coursework/internal/auth"
	"coursework/internal/response"

	"github.com/go-chi/chi/v5"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type RevokeResponse struct {
	ID        string    `json:"id"`
	Status    string    `json:"status"`
	RevokedAt time.Time `json:"revokedAt"`
}

func (h *Handler) Revoke(w http.ResponseWriter, r *http.Request) {
	data, ok := auth.Current(r)

	if !ok {
		response.Error(w, http.StatusUnauthorized, "Необходима авторизация")
		return
	}

	if data.User.OrganizationID.IsZero() {
		response.Error(w, http.StatusForbidden, "Организация не назначена")
		return
	}

	id, err := bson.ObjectIDFromHex(chi.URLParam(r, "id"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, "Некорректный ID сертификата")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	certificate, err := h.certificateRepo.FindByID(ctx, id)

	if errors.Is(err, mongo.ErrNoDocuments) {
		response.Error(w, http.StatusNotFound, "Сертификат не найден")
		return
	}

	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Ошибка получения сертификата")
		return
	}

	if certificate.OrganizationID != data.User.OrganizationID {
		response.Error(w, http.StatusForbidden, "Недостаточно прав")
		return
	}

	if certificate.Status != StatusActive {
		response.Error(w, http.StatusConflict, "Сертификат уже отозван")
		return
	}

	now := time.Now().UTC().Truncate(time.Millisecond)

	updated, err := h.certificateRepo.Revoke(
		ctx,
		id,
		data.User.OrganizationID,
		now,
	)

	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Ошибка отзыва сертификата")
		return
	}

	if !updated {
		response.Error(w, http.StatusConflict, "Не удалось изменить статус сертификата")
		return
	}

	response.JSON(w, http.StatusOK, RevokeResponse{
		ID:        id.Hex(),
		Status:    StatusRevoked,
		RevokedAt: now,
	})
}
