package routes

import (
	"pms-backend/internal/adapters/inbound/http/handlers"
	appmw "pms-backend/internal/adapters/inbound/http/middleware"
	"pms-backend/internal/ports"

	"github.com/go-chi/chi/v5"
)

func RegisterAuthRoutes(
	r chi.Router,
	h *handlers.Handlers,
	tokens ports.TokenService,
	users ports.UserRepository,
	settings ports.SettingsRepository,
) {
	r.Group(func(r chi.Router) {
		r.Use(appmw.Authenticate(tokens, users, settings))

		r.Get("/auth/me", h.Me)
		r.Post("/auth/refresh-permissions", h.RefreshPermissions)
		r.Post("/auth/change-password", h.ChangePassword)
		r.Post("/auth/edit-user", h.EditUser)
		r.With(appmw.RequireAdmin).Post("/auth/login-as-admin", h.LoginAsAdmin)
		r.With(appmw.RequireAdmin).Post("/auth/create-user", h.CreateUser)
		r.With(appmw.RequireAdmin).Post("/auth/activate/{id}", h.ActivateUser)
		r.With(appmw.RequireAdmin).Post("/auth/deactivate/{id}", h.DeactivateUser)
		r.With(appmw.RequireAdmin).Delete("/auth/users/{id}", h.DeleteUser)

		r.Get("/dashboard", h.GetDashboard)
	})
}