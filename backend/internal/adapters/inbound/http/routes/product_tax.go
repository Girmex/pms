package routes

import (
	"pms-backend/internal/adapters/inbound/http/handlers"
	appmw "pms-backend/internal/adapters/inbound/http/middleware"

	"github.com/go-chi/chi/v5"
)

func RegisterProductTaxRoutes(
	r chi.Router,
	h *handlers.Handlers,
) {
	r.Get("/products", h.GetProducts)
	r.With(appmw.RequireAdmin).Get("/products/export", h.ExportProducts)
	r.With(appmw.RequireAdmin).Post("/products", h.CreateProduct)
	r.With(appmw.RequireAdmin).Put("/products", h.EditProduct)
	r.With(appmw.RequireAdmin).Delete("/products/{id}", h.DeleteProduct)

	r.Get("/taxes", h.GetTaxes)
	r.With(appmw.RequireAdmin).Post("/taxes", h.SaveTax)
	r.With(appmw.RequireAdmin).Delete("/taxes/{id}", h.DeleteTax)
}