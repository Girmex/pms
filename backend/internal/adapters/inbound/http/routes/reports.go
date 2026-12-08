package routes

import (
	"pms-backend/internal/adapters/inbound/http/handlers"
	appmw "pms-backend/internal/adapters/inbound/http/middleware"
	"pms-backend/internal/ports"

	"github.com/go-chi/chi/v5"
)

func RegisterReportRoutes(
	r chi.Router,
	h *handlers.Handlers,
	settings ports.SettingsRepository,
) {
	r.With(appmw.RequireAdmin).Get("/reports/income", h.GetReportIncome)
	r.With(appmw.RequireAdmin).Get("/reports/income-vs-expenses", h.GetReportIncomeVsExpenses)
	r.With(appmw.RequireAdmin).Get("/reports/income-vs-expenses/export", h.ExportIncomeVsExpenses)
}