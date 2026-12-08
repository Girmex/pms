package routes

import (
	"pms-backend/internal/adapters/inbound/http/handlers"
	appmw "pms-backend/internal/adapters/inbound/http/middleware"
	"pms-backend/internal/ports"

	"github.com/go-chi/chi/v5"
)

func RegisterLanguageRoutes(
	r chi.Router,
	h *handlers.Handlers,
	settings ports.SettingsRepository,
) {
	r.Get("/languages", h.GetLanguages)
	r.With(appmw.RequirePermission(settings, "setting_update")).Post("/languages", h.CreateLanguage)
	r.With(appmw.RequirePermission(settings, "setting_update")).Put("/languages", h.EditLanguage)
	r.With(appmw.RequirePermission(settings, "setting_update")).Delete("/languages/{id}", h.DeleteLanguage)
}