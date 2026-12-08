package leaves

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

type LeaveHandler struct {
	svc ports.LeaveService
}

func NewLeaveHandler(svc ports.LeaveService) *LeaveHandler {
	return &LeaveHandler{svc: svc}
}

// GetLeaves godoc
// @Summary      List leave requests (paginated)
// @Tags         Leaves
// @Security     BearerAuth
// @Produce      json
// @Param        user_id   query     int     false  "User ID"
// @Param        status    query     string  false  "Status"
// @Param        from      query     string  false  "From date"
// @Param        to        query     string  false  "To date"
// @Param        search    query     string  false  "Search"
// @Param        page      query     int     false  "Page"
// @Param        per_page  query     int     false  "Per page"
// @Success      200       {object}  respond.APIResponse
// @Router       /leaves [get]
func (h *LeaveHandler) GetLeaves(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	q := r.URL.Query()
	userFilter, _ := strconv.Atoi(q.Get("user_id"))
	if userFilter == 0 {
		userFilter, _ = strconv.Atoi(q.Get("user"))
	}
	pq := respond.ParsePageQuery(r)
	list, total, err := h.svc.GetLeavesPaged(r.Context(), u, userFilter, q.Get("status"), q.Get("from"), q.Get("to"), q.Get("search"), pq)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WritePaginated(w, dto.FromLeaveRequests(list), pq, total)
}

// ExportLeaves godoc
// @Summary      Export leave requests to Excel (.xlsx)
// @Tags         Leaves
// @Security     BearerAuth
// @Produce      application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param        status  query     string  false  "Status"
// @Param        search  query     string  false  "Search"
// @Param        lang    query     string  false  "Language"
// @Success      200     {file}    binary
// @Router       /leaves/export [get]
func (h *LeaveHandler) ExportLeaves(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	q := r.URL.Query()
	userFilter, _ := strconv.Atoi(q.Get("user_id"))
	if userFilter == 0 {
		userFilter, _ = strconv.Atoi(q.Get("user"))
	}
	list, _, err := h.svc.GetLeavesPaged(r.Context(), u, userFilter, q.Get("status"), q.Get("from"), q.Get("to"), q.Get("search"), domain.PageQuery{All: true})
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	rows := make([][]interface{}, 0, len(list))
	for _, l := range list {
		rows = append(rows, []interface{}{
			l.ID, l.UserName, l.LeaveReason, l.LeaveDays, l.StartingDate, l.EndingDate, l.StatusLabel,
		})
	}
	respond.WriteExcel(w, r, fmt.Sprintf("Leaves_%s.xlsx", time.Now().Format("2006-01-02")), respond.ExcelSheet{
		Name:    "Leaves",
		Headers: []string{"ID", "Member", "Reason", "Days", "Start Date", "End Date", "Status"},
		Rows:    rows,
	})
}

// CreateLeave godoc
// @Summary      Submit leave request
// @Tags         Leaves
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.SaveLeaveRequest  true  "Leave payload"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /leaves [post]
func (h *LeaveHandler) CreateLeave(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	var req dto.SaveLeaveRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	id, err := h.svc.CreateLeave(r.Context(), u, req.ToDomainInput())
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Leave request submitted", dto.IDResponse{ID: id})
}

// EditLeave godoc
// @Summary      Update or approve/reject leave request
// @Tags         Leaves
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.SaveLeaveRequest  true  "Leave payload"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /leaves [put]
func (h *LeaveHandler) EditLeave(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	var req dto.SaveLeaveRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	if err := h.svc.EditLeave(r.Context(), u, req.ToDomainInput()); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Leave request updated", nil)
}

// DeleteLeave godoc
// @Summary      Delete leave request
// @Tags         Leaves
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Leave ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /leaves/{id} [delete]
func (h *LeaveHandler) DeleteLeave(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.DeleteLeave(r.Context(), u, id); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Leave request deleted", nil)
}
