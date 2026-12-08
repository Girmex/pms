package routes

import (
	"pms-backend/internal/adapters/inbound/http/handlers"
	appmw "pms-backend/internal/adapters/inbound/http/middleware"
	"pms-backend/internal/ports"

	"github.com/go-chi/chi/v5"
)

func RegisterInvoiceRoutes(
	r chi.Router,
	h *handlers.Handlers,
	settings ports.SettingsRepository,
) {
	r.With(appmw.RequireAdminOrClient).Get("/invoices", h.GetInvoices)
	r.With(appmw.RequireAdminOrClient).Get("/invoices/export", h.ExportInvoices)
	r.With(appmw.RequireAdminOrClient).Get("/invoices/payments", h.GetPayments)
	r.With(appmw.RequireAdminOrClient).Get("/invoices/payments/export", h.ExportPayments)
	r.With(appmw.RequireAdminOrClient).Get("/invoices/{id}", h.GetInvoiceByID)
	r.With(appmw.RequireAdminOrClient).Get("/invoices/{id}/pdf", h.GenerateInvoicePDF)
	r.With(appmw.RequireAdmin).Post("/invoices", h.CreateInvoice)
	r.With(appmw.RequireAdmin).Put("/invoices", h.EditInvoice)
	r.With(appmw.RequireAdmin).Delete("/invoices/{id}", h.DeleteInvoice)
	r.With(appmw.RequireAdmin).Post("/invoices/{id}/convert", h.ConvertInvoiceToEstimate)
	r.With(appmw.RequireAdminOrClient).Post("/invoices/order-completed", h.OrderCompleted)
	r.With(appmw.RequireAdmin).Post("/invoices/accept-bank", h.AcceptBankTransfer)
	r.With(appmw.RequireAdmin).Post("/invoices/reject-bank", h.RejectBankTransfer)
	r.With(appmw.RequireAdminOrClient).Post("/invoices/{id}/chapa-checkout", h.CreateChapaSession)
	r.With(appmw.RequireAdminOrClient).Get("/invoices/chapa-verify", h.VerifyChapaTransaction)
}