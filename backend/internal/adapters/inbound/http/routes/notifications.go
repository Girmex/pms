package routes

import (
	"pms-backend/internal/adapters/inbound/http/handlers"

	"github.com/go-chi/chi/v5"
)

func RegisterNotificationRoutes(
	r chi.Router,
	h *handlers.Handlers,
) {
	r.Get("/notifications", h.GetNotifications)
	r.Get("/notifications/live", h.GetLiveNotifications)
	r.Post("/notifications/read-all", h.MarkAllNotificationsRead)
	r.Delete("/notifications/{id}", h.DeleteNotification)
}