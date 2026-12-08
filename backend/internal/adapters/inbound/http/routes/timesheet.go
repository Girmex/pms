package routes

import (
	"pms-backend/internal/adapters/inbound/http/handlers"
	appmw "pms-backend/internal/adapters/inbound/http/middleware"

	"github.com/go-chi/chi/v5"
)

func RegisterTimesheetRoutes(
	r chi.Router,
	h *handlers.Handlers,
) {
	r.With(appmw.RequireNonClient).Get("/timesheet", h.GetTimesheet)
	r.With(appmw.RequireNonClient).Get("/timesheet/export", h.ExportTimesheet)
	r.With(appmw.RequireNonClient).Post("/timesheet", h.CreateTimesheet)
	r.With(appmw.RequireNonClient).Put("/timesheet", h.EditTimesheet)
	r.With(appmw.RequireNonClient).Post("/timesheet/stop", h.StopTimesheetTimer)
	r.With(appmw.RequireNonClient).Delete("/timesheet/{id}", h.DeleteTimesheet)
}