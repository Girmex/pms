package routes

import (
	"pms-backend/internal/adapters/inbound/http/handlers"
	appmw "pms-backend/internal/adapters/inbound/http/middleware"
	"pms-backend/internal/ports"

	"github.com/go-chi/chi/v5"
)

func RegisterContactMessageRoutes(
	r chi.Router,
	h *handlers.Handlers,
	settings ports.SettingsRepository,
) {
	perm := appmw.RequireAnyPermission(settings, "lead_view", "lead_view_all", "setting_view", "setting_update")
	editPerm := appmw.RequireAnyPermission(settings, "lead_edit", "lead_view_all", "setting_update")
	delPerm := appmw.RequireAnyPermission(settings, "lead_delete", "setting_update")

	r.With(perm).Get("/contact-messages", h.GetContactMessages)
	r.With(perm).Get("/contact-messages/export", h.ExportContactMessages)
	r.With(editPerm).Put("/contact-messages/{id}", h.UpdateContactMessage)
	r.With(editPerm).Post("/contact-messages/{id}/convert-lead", h.ConvertContactMessageToLead)
	r.With(delPerm).Delete("/contact-messages/{id}", h.DeleteContactMessage)
}
