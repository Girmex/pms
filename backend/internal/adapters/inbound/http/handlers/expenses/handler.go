package expenses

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

type ExpenseHandler struct {
	svc ports.ExpenseService
}

func NewExpenseHandler(svc ports.ExpenseService) *ExpenseHandler {
	return &ExpenseHandler{svc: svc}
}

// GetExpenses godoc
// @Summary      List expenses (paginated)
// @Tags         Expenses
// @Security     BearerAuth
// @Produce      json
// @Param        team_member_id  query     int     false  "Team member ID"
// @Param        client_id       query     int     false  "Client ID"
// @Param        project_id      query     int     false  "Project ID"
// @Param        category        query     string  false  "Category"
// @Param        from            query     string  false  "From date"
// @Param        to              query     string  false  "To date"
// @Param        search          query     string  false  "Search"
// @Param        page            query     int     false  "Page"
// @Param        per_page        query     int     false  "Per page"
// @Success      200             {object}  respond.APIResponse
// @Router       /expenses [get]
func (h *ExpenseHandler) GetExpenses(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	q := r.URL.Query()
	teamID, _ := strconv.Atoi(q.Get("team_member_id"))
	clientID, _ := strconv.Atoi(q.Get("client_id"))
	projectID, _ := strconv.Atoi(q.Get("project_id"))
	pq := respond.ParsePageQuery(r)
	list, total, err := h.svc.GetExpensesPaged(r.Context(), u, teamID, clientID, projectID, q.Get("category"), q.Get("from"), q.Get("to"), q.Get("search"), pq)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WritePaginated(w, dto.FromExpenses(list), pq, total)
}

// ExportExpenses godoc
// @Summary      Export expenses to Excel (.xlsx)
// @Tags         Expenses
// @Security     BearerAuth
// @Produce      application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param        category  query     string  false  "Category"
// @Param        from      query     string  false  "From date"
// @Param        to        query     string  false  "To date"
// @Param        search    query     string  false  "Search"
// @Param        lang      query     string  false  "Language"
// @Success      200       {file}    binary
// @Router       /expenses/export [get]
func (h *ExpenseHandler) ExportExpenses(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	q := r.URL.Query()
	teamID, _ := strconv.Atoi(q.Get("team_member_id"))
	clientID, _ := strconv.Atoi(q.Get("client_id"))
	projectID, _ := strconv.Atoi(q.Get("project_id"))
	list, _, err := h.svc.GetExpensesPaged(r.Context(), u, teamID, clientID, projectID, q.Get("category"), q.Get("from"), q.Get("to"), q.Get("search"), domain.PageQuery{All: true})
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	rows := make([][]interface{}, 0, len(list))
	for _, ex := range list {
		rows = append(rows, []interface{}{
			ex.ID, ex.Date, ex.Category, ex.Description, ex.ProjectTitle, ex.ClientName, ex.TeamMemberName, ex.Amount, ex.StatusLabel,
		})
	}
	respond.WriteExcel(w, r, fmt.Sprintf("Expenses_%s.xlsx", time.Now().Format("2006-01-02")), respond.ExcelSheet{
		Name:    "Expenses",
		Headers: []string{"ID", "Date", "Category", "Description", "Project", "Client", "Member", "Amount", "Status"},
		Rows:    rows,
	})
}

func parseExpenseRequest(r *http.Request) (req dto.SaveExpenseRequest, reader io.Reader, name, ct string, cleanup func(), err error) {
	cleanup = func() {}
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		if err = r.ParseMultipartForm(20 << 20); err != nil {
			return
		}
		req.UpdateID, _ = strconv.Atoi(r.FormValue("update_id"))
		req.Description = r.FormValue("description")
		req.Date = r.FormValue("date")
		req.Amount, _ = strconv.ParseFloat(r.FormValue("amount"), 64)
		req.Category = r.FormValue("category")
		req.Status, _ = strconv.Atoi(r.FormValue("status"))
		req.TeamMemberID, _ = strconv.Atoi(r.FormValue("team_member_id"))
		req.ClientID, _ = strconv.Atoi(r.FormValue("client_id"))
		req.ProjectID, _ = strconv.Atoi(r.FormValue("project_id"))
		req.OldReceipt = r.FormValue("old_receipt")
		if f, hdr, ferr := r.FormFile("receipt"); ferr == nil {
			reader = f
			name = hdr.Filename
			ct = hdr.Header.Get("Content-Type")
			cleanup = func() { _ = f.Close() }
		}
		return
	}
	err = respond.DecodeJSON(r, &req)
	return
}

// CreateExpense godoc
// @Summary      Create expense
// @Tags         Expenses
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.SaveExpenseRequest  true  "Expense payload"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /expenses [post]
func (h *ExpenseHandler) CreateExpense(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	req, reader, name, ct, cleanup, err := parseExpenseRequest(r)
	if err != nil {
		respond.WriteError(w, http.StatusBadRequest, "Invalid expense payload")
		return
	}
	defer cleanup()
	if errs, msg := respond.ValidateStruct(&req); len(errs) > 0 {
		respond.WriteValidationErrors(w, errs, msg)
		return
	}
	id, err := h.svc.CreateExpense(r.Context(), u, req.ToDomainInput(), reader, name, ct)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Expense created", dto.IDResponse{ID: id})
}

// EditExpense godoc
// @Summary      Update expense
// @Tags         Expenses
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.SaveExpenseRequest  true  "Expense payload"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /expenses [put]
func (h *ExpenseHandler) EditExpense(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	req, reader, name, ct, cleanup, err := parseExpenseRequest(r)
	if err != nil {
		respond.WriteError(w, http.StatusBadRequest, "Invalid expense payload")
		return
	}
	defer cleanup()
	if errs, msg := respond.ValidateStruct(&req); len(errs) > 0 {
		respond.WriteValidationErrors(w, errs, msg)
		return
	}
	if err := h.svc.EditExpense(r.Context(), u, req.ToDomainInput(), req.OldReceipt, reader, name, ct); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Expense updated", nil)
}

// ApproveExpense godoc
// @Summary      Approve expense (Admin)
// @Tags         Expenses
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Expense ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /expenses/{id}/approve [post]
func (h *ExpenseHandler) ApproveExpense(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.SetExpenseStatus(r.Context(), u, id, 1); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Expense approved", nil)
}

// RejectExpense godoc
// @Summary      Reject expense (Admin)
// @Tags         Expenses
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Expense ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /expenses/{id}/reject [post]
func (h *ExpenseHandler) RejectExpense(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.SetExpenseStatus(r.Context(), u, id, 2); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Expense rejected", nil)
}

// DeleteExpense godoc
// @Summary      Delete expense
// @Tags         Expenses
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Expense ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /expenses/{id} [delete]
func (h *ExpenseHandler) DeleteExpense(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.DeleteExpense(r.Context(), u, id); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Expense deleted", nil)
}
