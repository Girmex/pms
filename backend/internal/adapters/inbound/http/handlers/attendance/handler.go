package attendance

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

type AttendanceHandler struct {
	svc ports.AttendanceService
}

func NewAttendanceHandler(svc ports.AttendanceService) *AttendanceHandler {
	return &AttendanceHandler{svc: svc}
}

// ToggleAttendance godoc
// @Summary      Clock in or clock out
// @Tags         Attendance
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  respond.APIResponse
// @Router       /attendance/in-out [post]
func (h *AttendanceHandler) ToggleAttendance(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	action, id, err := h.svc.ToggleAttendance(r.Context(), u)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Attendance updated", dto.ToggleAttendanceResponse{Action: action, ID: id})
}

// GetAttendance godoc
// @Summary      List attendance records (paginated)
// @Tags         Attendance
// @Security     BearerAuth
// @Produce      json
// @Param        user_id   query     int     false  "User ID"
// @Param        from      query     string  false  "From date"
// @Param        to        query     string  false  "To date"
// @Param        search    query     string  false  "Search"
// @Param        page      query     int     false  "Page"
// @Param        per_page  query     int     false  "Per page"
// @Success      200       {object}  respond.APIResponse
// @Router       /attendance [get]
func (h *AttendanceHandler) GetAttendance(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	q := r.URL.Query()
	userFilter, _ := strconv.Atoi(q.Get("user_id"))
	if userFilter == 0 {
		userFilter, _ = strconv.Atoi(q.Get("user"))
	}
	toDate := q.Get("to")
	if toDate == "" {
		toDate = q.Get("too")
	}
	pq := respond.ParsePageQuery(r)
	list, total, err := h.svc.GetAttendancePaged(r.Context(), u, userFilter, q.Get("from"), toDate, q.Get("search"), pq)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WritePaginated(w, dto.FromAttendanceRecords(list), pq, total)
}

// ExportAttendance godoc
// @Summary      Export attendance records to Excel (.xlsx)
// @Tags         Attendance
// @Security     BearerAuth
// @Produce      application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param        from    query     string  false  "From date"
// @Param        to      query     string  false  "To date"
// @Param        search  query     string  false  "Search"
// @Param        lang    query     string  false  "Language"
// @Success      200     {file}    binary
// @Router       /attendance/export [get]
func (h *AttendanceHandler) ExportAttendance(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	q := r.URL.Query()
	userFilter, _ := strconv.Atoi(q.Get("user_id"))
	if userFilter == 0 {
		userFilter, _ = strconv.Atoi(q.Get("user"))
	}
	toDate := q.Get("to")
	if toDate == "" {
		toDate = q.Get("too")
	}
	list, _, err := h.svc.GetAttendancePaged(r.Context(), u, userFilter, q.Get("from"), toDate, q.Get("search"), domain.PageQuery{All: true})
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	rows := make([][]interface{}, 0, len(list))
	for _, rec := range list {
		outStr := "-"
		if rec.CheckOut != nil {
			outStr = rec.CheckOut.Format("2006-01-02 15:04")
		}
		rows = append(rows, []interface{}{
			rec.ID, rec.UserName, rec.CheckIn.Format("2006-01-02 15:04"), outStr, rec.TotalTime, rec.Note,
		})
	}
	respond.WriteExcel(w, r, fmt.Sprintf("Attendance_%s.xlsx", time.Now().Format("2006-01-02")), respond.ExcelSheet{
		Name:    "Attendance",
		Headers: []string{"ID", "User", "Check In", "Check Out", "Total Time", "Note"},
		Rows:    rows,
	})
}

// CreateAttendance godoc
// @Summary      Create attendance entry
// @Tags         Attendance
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.SaveAttendanceRequest  true  "Attendance record"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /attendance [post]
func (h *AttendanceHandler) CreateAttendance(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	var req dto.SaveAttendanceRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	id, err := h.svc.CreateAttendance(r.Context(), u, req.ToDomainInput())
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Attendance created", dto.IDResponse{ID: id})
}

// EditAttendance godoc
// @Summary      Update attendance entry
// @Tags         Attendance
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.SaveAttendanceRequest  true  "Attendance record"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /attendance [put]
func (h *AttendanceHandler) EditAttendance(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	var req dto.SaveAttendanceRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	if err := h.svc.EditAttendance(r.Context(), u, req.ToDomainInput()); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Attendance updated", nil)
}

// DeleteAttendance godoc
// @Summary      Delete attendance record
// @Tags         Attendance
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Attendance ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /attendance/{id} [delete]
func (h *AttendanceHandler) DeleteAttendance(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.DeleteAttendance(r.Context(), u, id); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Attendance deleted", nil)
}
