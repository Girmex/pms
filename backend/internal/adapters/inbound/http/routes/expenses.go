package routes

import (
	"pms-backend/internal/adapters/inbound/http/handlers"
	appmw "pms-backend/internal/adapters/inbound/http/middleware"
	"pms-backend/internal/ports"

	"github.com/go-chi/chi/v5"
)

func RegisterExpenseRoutes(
	r chi.Router,
	h *handlers.Handlers,
	settings ports.SettingsRepository,
) {
	r.With(appmw.RequirePermission(settings, "expense_view")).Get("/expenses", h.GetExpenses)
	r.With(appmw.RequirePermission(settings, "expense_view")).Get("/expenses/export", h.ExportExpenses)
	r.With(appmw.RequirePermission(settings, "expense_create")).Post("/expenses", h.CreateExpense)
	r.With(appmw.RequirePermission(settings, "expense_edit")).Put("/expenses", h.EditExpense)
	r.With(appmw.RequireAdmin).Post("/expenses/{id}/approve", h.ApproveExpense)
	r.With(appmw.RequireAdmin).Post("/expenses/{id}/reject", h.RejectExpense)
	r.With(appmw.RequirePermission(settings, "expense_delete")).Delete("/expenses/{id}", h.DeleteExpense)
}