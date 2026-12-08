package invoices

import (
	"fmt"
	"io"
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

type InvoiceHandler struct {
	svc ports.InvoiceService
}

func NewInvoiceHandler(svc ports.InvoiceService) *InvoiceHandler {
	return &InvoiceHandler{svc: svc}
}

// GetInvoices godoc
// @Summary      List invoices (paginated)
// @Tags         Invoices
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
// @Router       /invoices [get]
func (h *InvoiceHandler) GetInvoices(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	q := r.URL.Query()
	toID, _ := strconv.Atoi(q.Get("to_id"))
	if toID == 0 {
		toID, _ = strconv.Atoi(q.Get("client_id"))
	}
	itemID, _ := strconv.Atoi(q.Get("item_id"))
	if itemID == 0 {
		itemID, _ = strconv.Atoi(q.Get("project_id"))
	}
	pq := respond.ParsePageQuery(r)
	list, total, err := h.svc.GetInvoicesPaged(r.Context(), u, toID, itemID, q.Get("status"), q.Get("search"), q.Get("from"), q.Get("to"), pq)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WritePaginated(w, dto.FromInvoices(list), pq, total)
}

// ExportInvoices godoc
// @Summary      Export invoices to Excel (.xlsx)
// @Tags         Invoices
// @Security     BearerAuth
// @Produce      application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param        status  query     string  false  "Status"
// @Param        search  query     string  false  "Search"
// @Param        lang    query     string  false  "Language"
// @Success      200     {file}    binary
// @Router       /invoices/export [get]
func (h *InvoiceHandler) ExportInvoices(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	q := r.URL.Query()
	toID, _ := strconv.Atoi(q.Get("to_id"))
	if toID == 0 {
		toID, _ = strconv.Atoi(q.Get("client_id"))
	}
	itemID, _ := strconv.Atoi(q.Get("item_id"))
	if itemID == 0 {
		itemID, _ = strconv.Atoi(q.Get("project_id"))
	}
	list, _, err := h.svc.GetInvoicesPaged(r.Context(), u, toID, itemID, q.Get("status"), q.Get("search"), q.Get("from"), q.Get("to"), domain.PageQuery{All: true})
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	rows := make([][]interface{}, 0, len(list))
	for _, inv := range list {
		rows = append(rows, []interface{}{
			inv.InvoiceID, inv.Title, inv.ProjectTitle, inv.ToUser,
			inv.InvoiceDate, inv.DueDate, inv.PayableTotal, inv.PaidAmount, inv.BalanceDue,
			inv.StatusLabel, inv.PaymentType, inv.PaymentDate,
		})
	}
	respond.WriteExcel(w, r, fmt.Sprintf("Invoices_%s.xlsx", time.Now().Format("2006-01-02")), respond.ExcelSheet{
		Name:    "Invoices",
		Headers: []string{"Invoice ID", "Title", "Project", "Client", "Invoice Date", "Due Date", "Total", "Paid Amount", "Balance Due", "Status", "Payment Method", "Payment Date"},
		Rows:    rows,
	})
}

// GetPayments godoc
// @Summary      List payments (paginated)
// @Tags         Payments
// @Security     BearerAuth
// @Produce      json
// @Param        status        query     string  false  "Status"
// @Param        payment_type  query     string  false  "Payment method"
// @Param        search        query     string  false  "Search"
// @Param        from          query     string  false  "From date"
// @Param        to            query     string  false  "To date"
// @Param        page          query     int     false  "Page"
// @Param        per_page      query     int     false  "Per page"
// @Success      200           {object}  respond.APIResponse
// @Router       /invoices/payments [get]
func (h *InvoiceHandler) GetPayments(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	q := r.URL.Query()
	toID, _ := strconv.Atoi(q.Get("to_id"))
	if toID == 0 {
		toID, _ = strconv.Atoi(q.Get("client_id"))
	}
	pq := respond.ParsePageQuery(r)
	list, total, err := h.svc.GetPaymentsPaged(r.Context(), u, toID, q.Get("status"), q.Get("search"), q.Get("payment_type"), q.Get("from"), q.Get("to"), pq)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WritePaginated(w, dto.FromPayments(list), pq, total)
}

// ExportPayments godoc
// @Summary      Export payments to Excel (.xlsx)
// @Tags         Payments
// @Security     BearerAuth
// @Produce      application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param        status        query     string  false  "Status"
// @Param        payment_type  query     string  false  "Payment method"
// @Param        search        query     string  false  "Search"
// @Param        lang          query     string  false  "Language"
// @Success      200           {file}    binary
// @Router       /invoices/payments/export [get]
func (h *InvoiceHandler) ExportPayments(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	q := r.URL.Query()
	toID, _ := strconv.Atoi(q.Get("to_id"))
	if toID == 0 {
		toID, _ = strconv.Atoi(q.Get("client_id"))
	}
	list, _, err := h.svc.GetPaymentsPaged(r.Context(), u, toID, q.Get("status"), q.Get("search"), q.Get("payment_type"), q.Get("from"), q.Get("to"), domain.PageQuery{All: true})
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	rows := make([][]interface{}, 0, len(list))
	for _, p := range list {
		rows = append(rows, []interface{}{
			p.InvoiceID, p.ToUser, p.Amount, p.PaymentType, p.PaymentDate, p.StatusLabel,
		})
	}
	respond.WriteExcel(w, r, fmt.Sprintf("Payments_%s.xlsx", time.Now().Format("2006-01-02")), respond.ExcelSheet{
		Name:    "Payments",
		Headers: []string{"Invoice ID", "Client", "Amount", "Method", "Date", "Status"},
		Rows:    rows,
	})
}

// GetInvoiceByID godoc
// @Summary      Get invoice detail
// @Tags         Invoices
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Invoice ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /invoices/{id} [get]
func (h *InvoiceHandler) GetInvoiceByID(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	det, err := h.svc.GetInvoiceByID(r.Context(), u, id)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "OK", dto.FromInvoiceDetail(det))
}

// GetProjectCostSummary godoc
// @Summary      Get project cost vs billed summary
// @Tags         Invoices
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Project ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /invoices/project-summary/{id} [get]
func (h *InvoiceHandler) GetProjectCostSummary(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	sum, err := h.svc.GetProjectCostSummary(r.Context(), u, id)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "OK", dto.FromProjectCostSummary(sum))
}

// GenerateInvoicePDF godoc
// @Summary      Download invoice PDF
// @Tags         Invoices
// @Security     BearerAuth
// @Produce      application/pdf
// @Param        id   path      int  true  "Invoice ID"
// @Success      200  {file}    binary
// @Router       /invoices/{id}/pdf [get]
func (h *InvoiceHandler) GenerateInvoicePDF(w http.ResponseWriter, r *http.Request) {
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

// CreateInvoice godoc
// @Summary      Create invoice (Admin)
// @Tags         Invoices
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.SaveInvoiceRequest  true  "Invoice payload"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /invoices [post]
func (h *InvoiceHandler) CreateInvoice(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	var req dto.SaveInvoiceRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	id, err := h.svc.CreateInvoice(r.Context(), u, req.ToDomainInput())
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Invoice created", dto.IDResponse{ID: id})
}

// EditInvoice godoc
// @Summary      Update invoice (Admin)
// @Tags         Invoices
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.SaveInvoiceRequest  true  "Invoice payload"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /invoices [put]
func (h *InvoiceHandler) EditInvoice(w http.ResponseWriter, r *http.Request) {
	var req dto.SaveInvoiceRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	if err := h.svc.EditInvoice(r.Context(), req.ToDomainInput()); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Invoice updated", nil)
}

// DeleteInvoice godoc
// @Summary      Delete invoice (Admin)
// @Tags         Invoices
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Invoice ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /invoices/{id} [delete]
func (h *InvoiceHandler) DeleteInvoice(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.DeleteInvoice(r.Context(), id); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Invoice deleted", nil)
}

// ConvertInvoiceToEstimate godoc
// @Summary      Convert invoice to estimate (Admin)
// @Tags         Invoices
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Invoice ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /invoices/{id}/convert-to-estimate [post]
func (h *InvoiceHandler) ConvertInvoiceToEstimate(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.ConvertToEstimate(r.Context(), id); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Converted to estimate", nil)
}

// OrderCompleted godoc
// @Summary      Record invoice payment or bank receipt upload
// @Tags         Payments
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.OrderCompletedRequest  true  "Payment payload"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /invoices/order-completed [post]
func (h *InvoiceHandler) OrderCompleted(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	var req dto.OrderCompletedRequest
	var receiptReader io.Reader
	var receiptName, contentType string

	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		if err := r.ParseMultipartForm(20 << 20); err != nil {
			respond.WriteError(w, http.StatusBadRequest, "Invalid multipart upload")
			return
		}
		req.InvoicesID, _ = strconv.Atoi(r.FormValue("invoices_id"))
		req.InvoiceID, _ = strconv.Atoi(r.FormValue("invoice_id"))
		req.PaymentType = r.FormValue("payment_type")
		req.Amount, _ = strconv.ParseFloat(r.FormValue("amount"), 64)
		if errs, msg := respond.ValidateStruct(&req); len(errs) > 0 {
			respond.WriteValidationErrors(w, errs, msg)
			return
		}
		if f, hdr, err := r.FormFile("receipt"); err == nil {
			defer f.Close()
			receiptReader = f
			receiptName = hdr.Filename
			contentType = hdr.Header.Get("Content-Type")
		}
	} else {
		if !respond.DecodeAndValidate(w, r, &req) {
			return
		}
	}

	msg, err := h.svc.OrderCompleted(r.Context(), u, req.ResolveInvoiceID(), req.PaymentType, req.Amount, receiptReader, receiptName, contentType)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, msg, nil)
}

// AcceptBankTransfer godoc
// @Summary      Approve bank transfer payment (Admin)
// @Tags         Payments
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.BankTransferActionRequest  true  "Invoice ID"
// @Success      200   {object}  respond.APIResponse
// @Router       /invoices/accept-bank [post]
func (h *InvoiceHandler) AcceptBankTransfer(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	var req dto.BankTransferActionRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	if err := h.svc.AcceptBankTransfer(r.Context(), u, req.ResolveInvoiceID()); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Bank transfer approved", nil)
}

// RejectBankTransfer godoc
// @Summary      Reject bank transfer payment (Admin)
// @Tags         Payments
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.BankTransferActionRequest  true  "Invoice ID"
// @Success      200   {object}  respond.APIResponse
// @Router       /invoices/reject-bank [post]
func (h *InvoiceHandler) RejectBankTransfer(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	var req dto.BankTransferActionRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	if err := h.svc.RejectBankTransfer(r.Context(), u, req.ResolveInvoiceID()); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Bank transfer rejected", nil)
}

// CreateChapaSession godoc
// @Summary      Initialize Chapa checkout session for invoice
// @Tags         Payments
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Invoice ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /invoices/{id}/chapa-session [post]
func (h *InvoiceHandler) CreateChapaSession(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	res, err := h.svc.CreateChapaSession(r.Context(), u, id)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Chapa checkout initialized", res)
}

// VerifyChapaTransaction godoc
// @Summary      Verify Chapa payment transaction
// @Tags         Payments
// @Security     BearerAuth
// @Produce      json
// @Param        tx_ref  query     string  true  "Chapa transaction reference"
// @Success      200     {object}  respond.APIResponse
// @Router       /invoices/chapa-verify [get]
func (h *InvoiceHandler) VerifyChapaTransaction(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	res, err := h.svc.VerifyChapaTransaction(r.Context(), u, r.URL.Query().Get("tx_ref"))
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Chapa transaction verified", res)
}
