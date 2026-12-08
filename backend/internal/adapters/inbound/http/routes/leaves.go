package routes

import (
	"pms-backend/internal/adapters/inbound/http/handlers"
	appmw "pms-backend/internal/adapters/inbound/http/middleware"

	"github.com/go-chi/chi/v5"
)

func RegisterLeaveRoutes(
	r chi.Router,
	h *handlers.Handlers,
) {
	r.With(appmw.RequireNonClient).Get("/leaves", h.GetLeaves)
	r.With(appmw.RequireNonClient).Get("/leaves/export", h.ExportLeaves)
	r.With(appmw.RequireNonClient).Post("/leaves", h.CreateLeave)
	r.With(appmw.RequireNonClient).Put("/leaves", h.EditLeave)
	r.With(appmw.RequireNonClient).Delete("/leaves/{id}", h.DeleteLeave)
}