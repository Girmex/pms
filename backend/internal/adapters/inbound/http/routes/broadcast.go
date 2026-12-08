package routes

import (
	"pms-backend/internal/adapters/inbound/http/handlers"
	appmw "pms-backend/internal/adapters/inbound/http/middleware"

	"github.com/go-chi/chi/v5"
)

func RegisterBroadcastRoutes(
	r chi.Router,
	h *handlers.Handlers,
) {
	r.With(appmw.RequireAdmin).Get("/broadcast", h.GetBroadcasts)
	r.With(appmw.RequireAdmin).Get("/broadcast/export", h.ExportBroadcasts)
	r.With(appmw.RequireAdmin).Post("/broadcast", h.CreateBroadcast)
	r.With(appmw.RequireAdmin).Delete("/broadcast/{id}", h.DeleteBroadcast)
}