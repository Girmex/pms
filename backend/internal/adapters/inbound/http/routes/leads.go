package routes

import (
	"pms-backend/internal/adapters/inbound/http/handlers"
	appmw "pms-backend/internal/adapters/inbound/http/middleware"
	"pms-backend/internal/ports"

	"github.com/go-chi/chi/v5"
)

func RegisterLeadRoutes(
	r chi.Router,
	h *handlers.Handlers,
	settings ports.SettingsRepository,
) {
	r.With(appmw.RequirePermission(settings, "lead_view")).Get("/leads", h.GetLeads)
	r.With(appmw.RequirePermission(settings, "lead_view")).Get("/leads/export", h.ExportLeads)
	r.With(appmw.RequirePermission(settings, "lead_create")).Post("/leads", h.CreateLead)
	r.With(appmw.RequirePermission(settings, "lead_edit")).Put("/leads", h.EditLead)
	r.With(appmw.RequirePermission(settings, "lead_delete")).Delete("/leads/{id}", h.DeleteLead)
}