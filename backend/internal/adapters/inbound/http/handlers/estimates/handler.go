package estimates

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

type EstimateHandler struct {
	svc ports.EstimateService
}

func NewEstimateHandler(svc ports.EstimateService) *EstimateHandler {
	return &EstimateHandler{svc: svc}
}

// GetEstimates godoc
// @Summary      List BOQ estimates (paginated)
// @Tags         Estimates
// @Security     BearerAuth
// @Produce      json
// @Param        to_id       query     int     false  "Client user ID"
// @Param        project_id  query     int     false  "Project ID"
// @Param        status      query     string  false  "Status"
// @Param        search      query     string  false  "Search"
// @Param        from        query     string  false  "From date"
// @Param        to          query     string  false  "To date"
// @Param        page        query     int     false  "Page"
// @Param        per_page    query     int     false  "Per page"
// @Success      200         {object}  respond.APIResponse
// @Router       /estimates [get]
func (h *EstimateHandler) GetEstimates(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	q := r.URL.Query()
	toID, _ := strconv.Atoi(q.Get("to_id"))
	if toID == 0 {
		toID, _ = strconv.Atoi(q.Get("client_id"))
	}
	projectID, _ := strconv.Atoi(q.Get("project_id"))
	leadID, _ := strconv.Atoi(q.Get("lead_id"))
	pq := respond.ParsePageQuery(r)
	list, total, err := h.svc.GetEstimatesPaged(r.Context(), u, toID, leadID, projectID, q.Get("status"), q.Get("search"), q.Get("from"), q.Get("to"), pq)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WritePaginated(w, dto.FromEstimates(list), pq, total)
}

// ExportEstimates godoc
// @Summary      Export estimates to Excel (.xlsx)
// @Tags         Estimates
// @Security     BearerAuth
// @Produce      application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param        status  query     string  false  "Status"
// @Param        search  query     string  false  "Search"
// @Param        lang    query     string  false  "Language"
// @Success      200     {file}    binary
// @Router       /estimates/export [get]
func (h *EstimateHandler) ExportEstimates(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	q := r.URL.Query()
	toID, _ := strconv.Atoi(q.Get("to_id"))
	if toID == 0 {
		toID, _ = strconv.Atoi(q.Get("client_id"))
	}
	projectID, _ := strconv.Atoi(q.Get("project_id"))
	leadID, _ := strconv.Atoi(q.Get("lead_id"))
	list, _, err := h.svc.GetEstimatesPaged(r.Context(), u, toID, leadID, projectID, q.Get("status"), q.Get("search"), q.Get("from"), q.Get("to"), domain.PageQuery{All: true})
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	headers := []string{"Estimate ID", "Title", "Project", "Lead / Client", "Due Date", "Total", "Status"}
	if !u.IsClient() {
		headers = []string{"Estimate ID", "Title", "Project", "Lead / Client", "Due Date", "Internal Cost", "Estimated Profit", "Margin (%)", "Total", "Status"}
	}
	rows := make([][]interface{}, 0, len(list))
	for _, est := range list {
		if u.IsClient() {
			rows = append(rows, []interface{}{
				est.EstimateID, est.Title, est.ProjectTitle, est.ToUser, est.DueDate, est.FinalTotal, est.StatusLabel,
			})
		} else {
			rows = append(rows, []interface{}{
				est.EstimateID, est.Title, est.ProjectTitle, est.ToUser, est.DueDate,
				est.InternalCost, est.EstimatedProfit, est.MarginPct, est.FinalTotal, est.StatusLabel,
			})
		}
	}
	respond.WriteExcel(w, r, fmt.Sprintf("Estimates_%s.xlsx", time.Now().Format("2006-01-02")), respond.ExcelSheet{
		Name:    "Estimates",
		Headers: headers,
		Rows:    rows,
	})
}

// GetEstimateByID godoc
// @Summary      Get BOQ estimate detail
// @Tags         Estimates
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Estimate ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /estimates/{id} [get]
func (h *EstimateHandler) GetEstimateByID(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	det, err := h.svc.GetEstimateByID(r.Context(), u, id)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "OK", dto.FromEstimateDetail(det))
}

// GenerateEstimatePDF godoc
// @Summary      Download estimate BOQ PDF
// @Tags         Estimates
// @Security     BearerAuth
// @Produce      application/pdf
// @Param        id   path      int  true  "Estimate ID"
// @Success      200  {file}    binary
// @Router       /estimates/{id}/pdf [get]
func (h *EstimateHandler) GenerateEstimatePDF(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	pdfBytes, docName, err := h.svc.GeneratePDF(r.Context(), u, id)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf("inline; filename=%q", docName+".pdf"))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(pdfBytes)
}

// CreateEstimate godoc
// @Summary      Create BOQ estimate
// @Tags         Estimates
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.SaveEstimateRequest  true  "Estimate payload"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /estimates [post]
func (h *EstimateHandler) CreateEstimate(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	var req dto.SaveEstimateRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	id, err := h.svc.CreateEstimate(r.Context(), u, req.ToDomainInput())
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Estimate created", dto.IDResponse{ID: id})
}

// EditEstimate godoc
// @Summary      Update BOQ estimate
// @Tags         Estimates
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.SaveEstimateRequest  true  "Estimate payload"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /estimates [put]
func (h *EstimateHandler) EditEstimate(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	var req dto.SaveEstimateRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	if err := h.svc.EditEstimate(r.Context(), u, req.ToDomainInput()); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Estimate updated", nil)
}

// DeleteEstimate godoc
// @Summary      Delete estimate
// @Tags         Estimates
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Estimate ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /estimates/{id} [delete]
func (h *EstimateHandler) DeleteEstimate(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.DeleteEstimate(r.Context(), u, id); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Estimate deleted", nil)
}

// AcceptEstimate godoc
// @Summary      Accept estimate
// @Tags         Estimates
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Estimate ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /estimates/{id}/accept [post]
func (h *EstimateHandler) AcceptEstimate(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.AcceptEstimate(r.Context(), u, id); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Estimate accepted", nil)
}

// RejectEstimate godoc
// @Summary      Reject estimate
// @Tags         Estimates
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Estimate ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /estimates/{id}/reject [post]
func (h *EstimateHandler) RejectEstimate(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.RejectEstimate(r.Context(), u, id); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Estimate rejected", nil)
}

// ConvertEstimateToInvoice godoc
// @Summary      Convert estimate into full invoice
// @Tags         Estimates
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Estimate ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /estimates/{id}/convert-to-invoice [post]
func (h *EstimateHandler) ConvertEstimateToInvoice(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.ConvertToInvoice(r.Context(), id); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Converted to invoice", nil)
}

// CreateMilestoneInvoice godoc
// @Summary      Generate milestone IPC invoice from estimate
// @Tags         Estimates
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id    path      int                          true  "Estimate ID"
// @Param        body  body      dto.MilestoneInvoiceRequest  true  "Milestone details"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /estimates/{id}/milestone-invoice [post]
func (h *EstimateHandler) CreateMilestoneInvoice(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	var req dto.MilestoneInvoiceRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	invID, err := h.svc.CreateMilestoneInvoice(r.Context(), u, id, req.ToDomainInput())
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Milestone invoice created", dto.IDResponse{ID: invID})
}

// ShareEstimateLink godoc
// @Summary      Generate or retrieve a public BOQ link for a lead
// @Tags         Estimates
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Estimate ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /estimates/{id}/share [post]
func (h *EstimateHandler) ShareEstimateLink(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	shareURL, token, err := h.svc.ShareEstimateLink(r.Context(), u, id)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Shareable BOQ link ready", map[string]string{
		"share_url":   shareURL,
		"share_token": token,
	})
}

// GetPublicBOQ godoc
// @Summary      Public Lead BOQ proposal view
// @Tags         Public
// @Produce      json
// @Param        token  path      string  true  "BOQ share token"
// @Success      200    {object}  respond.APIResponse
// @Router       /public/boq/{token} [get]
func (h *EstimateHandler) GetPublicBOQ(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "token")
	det, sym, err := h.svc.GetPublicBOQ(r.Context(), token)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "OK", map[string]interface{}{
		"estimate":        dto.FromEstimateDetail(det),
		"currency_symbol": sym,
	})
}

// RespondPublicBOQ godoc
// @Summary      Lead response to shared BOQ (accept deal or request revision)
// @Tags         Public
// @Accept       json
// @Produce      json
// @Param        token  path      string                       true  "BOQ share token"
// @Param        body   body      dto.PublicBOQRespondRequest  true  "Decision payload"
// @Success      200    {object}  respond.APIResponse
// @Router       /public/boq/{token}/respond [post]
func (h *EstimateHandler) RespondPublicBOQ(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "token")
	var req dto.PublicBOQRespondRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	if err := h.svc.RespondPublicBOQ(r.Context(), token, req.Action, req.Note); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Response recorded", nil)
}

// DownloadPublicBOQPDF godoc
// @Summary      Download client-facing BOQ PDF via share token
// @Tags         Public
// @Produce      application/pdf
// @Param        token  path  string  true  "BOQ share token"
// @Success      200    {file}  binary
// @Router       /public/boq/{token}/pdf [get]
func (h *EstimateHandler) DownloadPublicBOQPDF(w http.ResponseWriter, r *http.Request) {
	token := chi.URLParam(r, "token")
	pdfBytes, fileName, err := h.svc.GeneratePublicBOQPDF(r.Context(), token)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf("inline; filename=%q", fileName))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(pdfBytes)
}
