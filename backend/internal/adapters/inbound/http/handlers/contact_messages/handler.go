package contact_messages

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"pms-backend/internal/adapters/inbound/http/dto"
	appmw "pms-backend/internal/adapters/inbound/http/middleware"
	"pms-backend/internal/adapters/inbound/http/respond"
	"pms-backend/internal/domain"
	"pms-backend/internal/ports"

	"github.com/go-chi/chi/v5"
)

type ContactMessageHandler struct {
	svc ports.ContactMessageService
}

func NewContactMessageHandler(svc ports.ContactMessageService) *ContactMessageHandler {
	return &ContactMessageHandler{svc: svc}
}

// SubmitPublicContact godoc
// @Summary      Submit public contact/quote inquiry (Public)
// @Tags         Public
// @Accept       json
// @Produce      json
// @Param        body  body      dto.SubmitContactRequest  true  "Contact inquiry"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /public/contact [post]
func (h *ContactMessageHandler) SubmitPublicContact(w http.ResponseWriter, r *http.Request) {
	var req dto.SubmitContactRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	id, err := h.svc.SubmitPublicContact(r.Context(), req.ToDomainInput())
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Thank you! Your inquiry has been received.", dto.IDResponse{ID: id})
}

// GetContactMessages godoc
// @Summary      List contact inquiries with summary counts (paginated)
// @Tags         Contact Messages
// @Security     BearerAuth
// @Produce      json
// @Param        status     query     string  false  "Status (unread/read/replied/archived)"
// @Param        search     query     string  false  "Search"
// @Param        from       query     string  false  "From date"
// @Param        to         query     string  false  "To date"
// @Param        converted  query     string  false  "Conversion filter"
// @Param        page       query     int     false  "Page"
// @Param        per_page   query     int     false  "Per page"
// @Success      200        {object}  respond.APIResponse
// @Router       /contact-messages [get]
func (h *ContactMessageHandler) GetContactMessages(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	q := r.URL.Query()
	pq := respond.ParsePageQuery(r)
	list, total, summary, err := h.svc.GetContactMessagesPaged(r.Context(), u, q.Get("status"), q.Get("search"), q.Get("from"), q.Get("to"), q.Get("converted"), pq)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WritePaginatedWithSummary(w, dto.FromContactMessages(list), pq, total, summary)
}

// ExportContactMessages godoc
// @Summary      Export contact messages to Excel (.xlsx)
// @Tags         Contact Messages
// @Security     BearerAuth
// @Produce      application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param        status  query     string  false  "Status"
// @Param        search  query     string  false  "Search"
// @Param        lang    query     string  false  "Language"
// @Success      200     {file}    binary
// @Router       /contact-messages/export [get]
func (h *ContactMessageHandler) ExportContactMessages(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	q := r.URL.Query()
	list, _, _, err := h.svc.GetContactMessagesPaged(r.Context(), u, q.Get("status"), q.Get("search"), q.Get("from"), q.Get("to"), q.Get("converted"), domain.PageQuery{All: true})
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	rows := make([][]interface{}, 0, len(list))
	for _, m := range list {
		leadRef := ""
		if m.LeadID != nil {
			leadRef = strconv.Itoa(*m.LeadID)
		}
		rows = append(rows, []interface{}{
			m.ID, m.Name, m.Email, m.Phone, m.Service, strings.Join(m.Scopes, ", "),
			m.Location, m.Budget, m.Status, leadRef, m.AdminNote, m.Message, m.Created.Format("2006-01-02 15:04"),
		})
	}
	respond.WriteExcel(w, r, fmt.Sprintf("Contact_Messages_%s.xlsx", time.Now().Format("2006-01-02")), respond.ExcelSheet{
		Name:    "Contact Messages",
		Headers: []string{"ID", "Name", "Email", "Phone", "Requested Service", "Note", "Location", "Budget", "Status", "Lead ID", "Admin Note", "Message", "Created"},
		Rows:    rows,
	})
}

// UpdateContactMessage godoc
// @Summary      Update contact inquiry status or admin note
// @Tags         Contact Messages
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id    path      int                              true  "Message ID"
// @Param        body  body      dto.UpdateContactMessageRequest  true  "Update payload"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /contact-messages/{id} [put]
func (h *ContactMessageHandler) UpdateContactMessage(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	var req dto.UpdateContactMessageRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	if err := h.svc.UpdateContactMessage(r.Context(), id, req.Status, req.AdminNote); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Contact message updated", nil)
}

// ConvertContactMessageToLead godoc
// @Summary      Convert contact inquiry to CRM lead
// @Tags         Contact Messages
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id    path      int                             true   "Message ID"
// @Param        body  body      dto.ConvertContactToLeadRequest false  "Assignee"
// @Success      200   {object}  respond.APIResponse
// @Router       /contact-messages/{id}/convert-lead [post]
func (h *ContactMessageHandler) ConvertContactMessageToLead(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	var req dto.ConvertContactToLeadRequest
	if r.Body != nil {
		_ = respond.DecodeJSON(r, &req)
	}
	leadID, err := h.svc.ConvertToLead(r.Context(), u, id, req.Assigned)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Converted to lead", dto.ConvertContactToLeadResponse{LeadID: leadID})
}

// DeleteContactMessage godoc
// @Summary      Delete contact inquiry
// @Tags         Contact Messages
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Message ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /contact-messages/{id} [delete]
func (h *ContactMessageHandler) DeleteContactMessage(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.DeleteContactMessage(r.Context(), id); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Contact message deleted", nil)
}
