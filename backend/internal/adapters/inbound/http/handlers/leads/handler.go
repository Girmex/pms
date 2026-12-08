package leads

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"pms-backend/internal/adapters/inbound/http/dto"
	appmw "pms-backend/internal/adapters/inbound/http/middleware"
	"pms-backend/internal/adapters/inbound/http/respond"
	"pms-backend/internal/domain"
	"pms-backend/internal/ports"

	"github.com/go-chi/chi/v5"
)

type LeadHandler struct {
	svc ports.LeadService
}

func NewLeadHandler(svc ports.LeadService) *LeadHandler {
	return &LeadHandler{svc: svc}
}

// GetLeads godoc
// @Summary      List CRM leads (paginated)
// @Tags         Leads
// @Security     BearerAuth
// @Produce      json
// @Param        assigned  query     int     false  "Assigned user ID"
// @Param        status    query     string  false  "Status"
// @Param        from      query     string  false  "From date"
// @Param        to        query     string  false  "To date"
// @Param        search    query     string  false  "Search"
// @Param        page      query     int     false  "Page"
// @Param        per_page  query     int     false  "Per page"
// @Success      200       {object}  respond.APIResponse
// @Router       /leads [get]
func (h *LeadHandler) GetLeads(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	q := r.URL.Query()
	assigned, _ := strconv.Atoi(q.Get("assigned"))
	pq := respond.ParsePageQuery(r)
	list, total, err := h.svc.GetLeadsPaged(r.Context(), u, assigned, q.Get("status"), q.Get("from"), q.Get("to"), q.Get("search"), pq)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WritePaginated(w, dto.FromLeads(list), pq, total)
}

// ExportLeads godoc
// @Summary      Export CRM leads to Excel (.xlsx)
// @Tags         Leads
// @Security     BearerAuth
// @Produce      application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param        status  query     string  false  "Status"
// @Param        search  query     string  false  "Search"
// @Param        lang    query     string  false  "Language"
// @Success      200     {file}    binary
// @Router       /leads/export [get]
func (h *LeadHandler) ExportLeads(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	q := r.URL.Query()
	assigned, _ := strconv.Atoi(q.Get("assigned"))
	list, _, err := h.svc.GetLeadsPaged(r.Context(), u, assigned, q.Get("status"), q.Get("from"), q.Get("to"), q.Get("search"), domain.PageQuery{All: true})
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	rows := make([][]interface{}, 0, len(list))
	for _, l := range list {
		rows = append(rows, []interface{}{
			l.ID, l.Company, l.Email, l.Mobile, l.Value, l.Source, l.AssignedName, l.Status,
		})
	}
	respond.WriteExcel(w, r, fmt.Sprintf("Leads_%s.xlsx", time.Now().Format("2006-01-02")), respond.ExcelSheet{
		Name:    "Leads",
		Headers: []string{"ID", "Company", "Email", "Mobile", "Value", "Source", "Assigned To", "Status"},
		Rows:    rows,
	})
}

// CreateLead godoc
// @Summary      Create CRM lead
// @Tags         Leads
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.SaveLeadRequest  true  "Lead payload"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /leads [post]
func (h *LeadHandler) CreateLead(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	var req dto.SaveLeadRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	id, err := h.svc.CreateLead(r.Context(), u, req.ToDomainInput())
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Lead created successfully", dto.IDResponse{ID: id})
}

// CreatePublicQuote godoc
// @Summary      Submit public quote request (Public)
// @Tags         Public
// @Accept       json
// @Produce      json
// @Param        body  body      dto.SaveLeadRequest  true  "Quote payload"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /public/quote [post]
func (h *LeadHandler) CreatePublicQuote(w http.ResponseWriter, r *http.Request) {
	var req dto.SaveLeadRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	id, err := h.svc.CreatePublicQuote(r.Context(), req.ToDomainInput())
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Quote request received successfully", dto.IDResponse{ID: id})
}

// EditLead godoc
// @Summary      Update CRM lead
// @Tags         Leads
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.SaveLeadRequest  true  "Lead payload"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /leads [put]
func (h *LeadHandler) EditLead(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	var req dto.SaveLeadRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	if err := h.svc.EditLead(r.Context(), u, req.ToDomainInput()); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Lead updated successfully", nil)
}

// DeleteLead godoc
// @Summary      Delete CRM lead
// @Tags         Leads
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Lead ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /leads/{id} [delete]
func (h *LeadHandler) DeleteLead(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.DeleteLead(r.Context(), u, id); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Lead deleted successfully", nil)
}
