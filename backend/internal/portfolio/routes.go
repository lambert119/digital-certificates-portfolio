package portfolio

import "github.com/go-chi/chi/v5"

func Routes(r chi.Router, h *Handler) {
	r.Get("/portfolios/{slug}", h.Get)
}
