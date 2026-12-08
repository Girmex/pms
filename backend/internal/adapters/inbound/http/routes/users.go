package routes

import (
	"pms-backend/internal/adapters/inbound/http/handlers"
	"pms-backend/internal/ports"

	"github.com/go-chi/chi/v5"
)

func RegisterUserRoutes(
	r chi.Router,
	h *handlers.Handlers,
	settings ports.SettingsRepository,
) {
	r.Get("/users/profile", h.GetProfile)
	r.Get("/users/company", h.GetCompanyDetails)
	r.Get("/users/team", h.GetTeamList)
	r.Get("/users/team/export", h.ExportTeam)
	r.Get("/users/clients", h.GetClientList)
	r.Get("/users/clients/export", h.ExportClients)
	r.Get("/users/all", h.GetAllSystemUsers)
	r.Get("/users/{id}", h.GetUserByID)
}