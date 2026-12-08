package routes

import (
	"pms-backend/internal/adapters/inbound/http/handlers"
	appmw "pms-backend/internal/adapters/inbound/http/middleware"
	"pms-backend/internal/ports"

	"github.com/go-chi/chi/v5"
)

func RegisterGanttCalendarRoutes(
	r chi.Router,
	h *handlers.Handlers,
	settings ports.SettingsRepository,
) {
	r.With(appmw.RequirePermission(settings, "gantt_view")).Get("/gantt", h.GetGanttData)
	r.With(appmw.RequirePermission(settings, "gantt_edit")).Put("/gantt", h.EditGantt)
	r.With(appmw.RequirePermission(settings, "calendar_view")).Get("/calendar", h.GetCalendarEvents)
}