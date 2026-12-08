package routes

import (
	"pms-backend/internal/adapters/inbound/http/handlers"
	appmw "pms-backend/internal/adapters/inbound/http/middleware"
	"pms-backend/internal/ports"

	"github.com/go-chi/chi/v5"
)

func RegisterChatRoutes(
	r chi.Router,
	h *handlers.Handlers,
	settings ports.SettingsRepository,
) {
	r.With(appmw.RequirePermission(settings, "chat_view")).Get("/chat/users", h.GetChatUsers)
	r.With(appmw.RequirePermission(settings, "chat_view")).Get("/chat/messages", h.GetChatMessages)
	r.With(appmw.RequirePermission(settings, "chat_view")).Post("/chat/messages", h.SendChatMessage)
	r.With(appmw.RequirePermission(settings, "chat_view")).Post("/chat/mark-read", h.MarkChatRead)
	r.With(appmw.RequirePermission(settings, "chat_view")).Post("/chat/delete", h.DeleteChat)
}