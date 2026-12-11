package portfolio

import (
	"context"
	"errors"
	"net/http"
	"time"

	"coursework/internal/certificates"
	"coursework/internal/organizations"
	"coursework/internal/response"
	"coursework/internal/users"

	"github.com/go-chi/chi/v5"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type Handler struct {
	userRepo         *users.Repository
	certificateRepo  *certificates.Repository
	organizationRepo *organizations.Repository
}

type PortfolioResponse struct {
	FullName     string                                   `json:"fullName"`
	Slug         string                                   `json:"slug"`
	Certificates []certificates.PublicCertificateResponse `json:"certificates"`
}

func NewHandler(
	userRepo *users.Repository,
	certificateRepo *certificates.Repository,
	organizationRepo *organizations.Repository,
) *Handler {
	return &Handler{
		userRepo:         userRepo,
		certificateRepo:  certificateRepo,
		organizationRepo: organizationRepo,
	}
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")

	slug := chi.URLParam(r, "slug")

	if slug == "" || len(slug) > 128 {
		response.Error(w, http.StatusNotFound, "Портфолио не найдено")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	user, err := h.userRepo.FindByPortfolioSlug(ctx, slug)

	if errors.Is(err, mongo.ErrNoDocuments) {
		response.Error(w, http.StatusNotFound, "Портфолио не найдено")
		return
	}

	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Ошибка получения пользователя")
		return
	}

	items, err := h.certificateRepo.FindPublicByGraduateID(
		ctx,
		user.ID,
	)

	if err != nil {
		response.Error(w, http.StatusInternalServerError, "Ошибка получения сертификатов")
		return
	}

	result := PortfolioResponse{
		FullName: user.FullName,
		Slug:     user.PortfolioSlug,
		Certificates: make(
			[]certificates.PublicCertificateResponse,
			0,
			len(items),
		),
	}

	for _, certificate := range items {
		organization, err := h.organizationRepo.FindByID(
			ctx,
			certificate.OrganizationID,
		)

		if err != nil {
			response.Error(w, http.StatusInternalServerError, "Ошибка получения организации")
			return
		}

		result.Certificates = append(
			result.Certificates,
			certificates.MakePublicResponse(
				certificate,
				user.FullName,
				organization.Name,
			),
		)
	}

	response.JSON(w, http.StatusOK, result)
}
