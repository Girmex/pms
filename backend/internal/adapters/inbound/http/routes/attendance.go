package routes

import (
	"pms-backend/internal/adapters/inbound/http/handlers"
	appmw "pms-backend/internal/adapters/inbound/http/middleware"

	"github.com/go-chi/chi/v5"
)

func RegisterAttendanceRoutes(
	r chi.Router,
	h *handlers.Handlers,
) {
	r.With(appmw.RequireNonClient).Post("/attendance/in-out", h.ToggleAttendance)
	r.With(appmw.RequireNonClient).Get("/attendance", h.GetAttendance)
	r.With(appmw.RequireNonClient).Get("/attendance/export", h.ExportAttendance)
	r.With(appmw.RequireNonClient).Post("/attendance", h.CreateAttendance)
	r.With(appmw.RequireNonClient).Put("/attendance", h.EditAttendance)
	r.With(appmw.RequireNonClient).Delete("/attendance/{id}", h.DeleteAttendance)
}