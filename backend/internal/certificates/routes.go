package certificates

import (
	"coursework/internal/auth"
	"coursework/internal/users"

	"github.com/go-chi/chi/v5"
)

func Routes(
	r chi.Router,
	h *Handler,
	authHandler *auth.Handler,
) {
	r.Get("/verify/{code}", h.Verify)

	r.Route("/issuer", func(r chi.Router) {
		r.Use(authHandler.AuthMiddleware)
		r.Use(auth.RequireRole(users.RoleIssuer))

		r.Get("/certificates", h.ListByOrganization)

		r.With(auth.CSRFMiddleware).
			Post("/certificates", h.Create)

		r.With(auth.CSRFMiddleware).
			Post("/certificates/{id}/revoke", h.Revoke)
	})

	r.Group(func(r chi.Router) {
		r.Use(authHandler.AuthMiddleware)
		r.Use(auth.RequireRole(users.RoleGraduate))

		r.Get("/me/certificates", h.ListByGraduate)

		r.With(auth.CSRFMiddleware).
			Patch("/me/certificates/{id}/visibility", h.UpdateVisibility)
	})
}
