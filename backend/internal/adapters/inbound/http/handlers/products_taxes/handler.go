package products_taxes

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"pms-backend/internal/adapters/inbound/http/dto"
	"pms-backend/internal/adapters/inbound/http/respond"
	"pms-backend/internal/domain"
	"pms-backend/internal/ports"

	"github.com/go-chi/chi/v5"
)

type ProductTaxHandler struct {
	svc ports.ProductTaxService
}

func NewProductTaxHandler(svc ports.ProductTaxService) *ProductTaxHandler {
	return &ProductTaxHandler{svc: svc}
}

// GetProducts godoc
// @Summary      List catalog products / rates (paginated)
// @Tags         Products & Taxes
// @Security     BearerAuth
// @Produce      json
// @Param        search    query     string  false  "Search"
// @Param        category  query     string  false  "Category"
// @Param        page      query     int     false  "Page"
// @Param        per_page  query     int     false  "Per page"
// @Success      200       {object}  respond.APIResponse
// @Router       /products [get]
func (h *ProductTaxHandler) GetProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	pq := respond.ParsePageQuery(r)
	list, total, err := h.svc.GetProductsPaged(r.Context(), q.Get("search"), q.Get("category"), pq)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WritePaginated(w, dto.FromProducts(list), pq, total)
}

// ExportProducts godoc
// @Summary      Export catalog products to Excel (.xlsx)
// @Tags         Products & Taxes
// @Security     BearerAuth
// @Produce      application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param        search    query     string  false  "Search"
// @Param        category  query     string  false  "Category"
// @Param        lang      query     string  false  "Language"
// @Success      200       {file}    binary
// @Router       /products/export [get]
func (h *ProductTaxHandler) ExportProducts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	list, _, err := h.svc.GetProductsPaged(r.Context(), q.Get("search"), q.Get("category"), domain.PageQuery{All: true})
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	rows := make([][]interface{}, 0, len(list))
	for _, p := range list {
		rows = append(rows, []interface{}{p.ID, p.Name, p.Category, p.Unit, p.UnitCost, p.Price})
	}
	respond.WriteExcel(w, r, fmt.Sprintf("Products_%s.xlsx", time.Now().Format("2006-01-02")), respond.ExcelSheet{
		Name:    "Products",
		Headers: []string{"ID", "Name", "Category", "Unit", "Internal Cost", "Client Rate"},
		Rows:    rows,
	})
}

// CreateProduct godoc
// @Summary      Create catalog rate item
// @Tags         Products & Taxes
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.CreateProductRequest  true  "Product payload"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /products [post]
func (h *ProductTaxHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateProductRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	id, err := h.svc.CreateProduct(r.Context(), req.Name, req.Unit, req.Category, req.UnitCost, req.Price)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Product created", dto.IDResponse{ID: id})
}

// EditProduct godoc
// @Summary      Update catalog rate item
// @Tags         Products & Taxes
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.EditProductRequest  true  "Product payload"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /products [put]
func (h *ProductTaxHandler) EditProduct(w http.ResponseWriter, r *http.Request) {
	var req dto.EditProductRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	if err := h.svc.EditProduct(r.Context(), req.ResolveID(), req.Name, req.Unit, req.Category, req.UnitCost, req.Price); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Product updated", nil)
}

// DeleteProduct godoc
// @Summary      Delete catalog rate item
// @Tags         Products & Taxes
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Product ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /products/{id} [delete]
func (h *ProductTaxHandler) DeleteProduct(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.DeleteProduct(r.Context(), id); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Product deleted", nil)
}

// GetTaxes godoc
// @Summary      List taxes (paginated)
// @Tags         Products & Taxes
// @Security     BearerAuth
// @Produce      json
// @Param        search    query     string  false  "Search"
// @Param        page      query     int     false  "Page"
// @Param        per_page  query     int     false  "Per page"
// @Success      200       {object}  respond.APIResponse
// @Router       /taxes [get]
func (h *ProductTaxHandler) GetTaxes(w http.ResponseWriter, r *http.Request) {
	pq := respond.ParsePageQuery(r)
	list, total, err := h.svc.GetTaxesPaged(r.Context(), r.URL.Query().Get("search"), pq)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WritePaginated(w, dto.FromTaxes(list), pq, total)
}

// SaveTax godoc
// @Summary      Create or update tax rule
// @Tags         Products & Taxes
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.SaveTaxRequest  true  "Tax payload"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /taxes [post]
func (h *ProductTaxHandler) SaveTax(w http.ResponseWriter, r *http.Request) {
	var req dto.SaveTaxRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	id, err := h.svc.SaveTax(r.Context(), req.ResolveID(), req.Title, req.ResolveRate())
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Tax saved", dto.IDResponse{ID: id})
}

// DeleteTax godoc
// @Summary      Delete tax rule
// @Tags         Products & Taxes
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Tax ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /taxes/{id} [delete]
func (h *ProductTaxHandler) DeleteTax(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.DeleteTax(r.Context(), id); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Tax deleted", nil)
}
