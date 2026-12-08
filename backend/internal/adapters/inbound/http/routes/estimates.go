package routes

import (
	"pms-backend/internal/adapters/inbound/http/handlers"
	appmw "pms-backend/internal/adapters/inbound/http/middleware"
	"pms-backend/internal/ports"

	"github.com/go-chi/chi/v5"
)

func RegisterEstimateRoutes(
	r chi.Router,
	h *handlers.Handlers,
	settings ports.SettingsRepository,
) {
	r.With(appmw.RequirePermission(settings, "estimate_view")).Get("/estimates", h.GetEstimates)
	r.With(appmw.RequirePermission(settings, "estimate_view")).Get("/estimates/export", h.ExportEstimates)
	r.With(appmw.RequirePermission(settings, "estimate_view")).Get("/estimates/{id}", h.GetEstimateByID)
	r.With(appmw.RequirePermission(settings, "estimate_view")).Get("/estimates/{id}/pdf", h.GenerateEstimatePDF)
	r.With(appmw.RequirePermission(settings, "estimate_view")).Post("/estimates/{id}/share", h.ShareEstimateLink)
	r.With(appmw.RequirePermission(settings, "estimate_create")).Post("/estimates", h.CreateEstimate)
	r.With(appmw.RequirePermission(settings, "estimate_edit")).Put("/estimates", h.EditEstimate)
	r.With(appmw.RequirePermission(settings, "estimate_delete")).Delete("/estimates/{id}", h.DeleteEstimate)
	r.With(appmw.RequireAdmin).Post("/estimates/{id}/accept", h.AcceptEstimate)
	r.With(appmw.RequireAdmin).Post("/estimates/{id}/reject", h.RejectEstimate)
	r.With(appmw.RequireAdmin).Post("/estimates/{id}/convert", h.ConvertEstimateToInvoice)
	r.With(appmw.RequireAdmin).Post("/estimates/{id}/milestone-invoice", h.CreateMilestoneInvoice)
}