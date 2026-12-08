package routes

import (
	"pms-backend/internal/adapters/inbound/http/handlers"
	appmw "pms-backend/internal/adapters/inbound/http/middleware"
	"pms-backend/internal/ports"

	"github.com/go-chi/chi/v5"
)

func RegisterMeetingRoutes(
	r chi.Router,
	h *handlers.Handlers,
	settings ports.SettingsRepository,
) {
	r.With(appmw.RequirePermission(settings, "meetings_view")).Get("/meetings", h.GetMeetings)
	r.With(appmw.RequirePermission(settings, "meetings_view")).Get("/meetings/export", h.ExportMeetings)
	r.With(appmw.RequirePermission(settings, "meetings_view")).Get("/meetings/{id}", h.GetMeetingByID)
	r.With(appmw.RequirePermission(settings, "meetings_create")).Post("/meetings", h.CreateMeeting)
	r.With(appmw.RequirePermission(settings, "meetings_edit")).Put("/meetings", h.EditMeeting)
	r.Post("/meetings/{id}/end", h.EndMeeting)
	r.With(appmw.RequirePermission(settings, "meetings_delete")).Delete("/meetings/{id}", h.DeleteMeeting)
}