package timesheet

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

type TimesheetHandler struct {
	svc ports.TimesheetService
}

func NewTimesheetHandler(svc ports.TimesheetService) *TimesheetHandler {
	return &TimesheetHandler{svc: svc}
}

// GetTimesheet godoc
// @Summary      List timesheet entries (paginated)
// @Tags         Timesheet
// @Security     BearerAuth
// @Produce      json
// @Param        user_id     query     int     false  "User ID"
// @Param        project_id  query     int     false  "Project ID"
// @Param        from        query     string  false  "From date"
// @Param        to          query     string  false  "To date"
// @Param        search      query     string  false  "Search"
// @Param        page        query     int     false  "Page"
// @Param        per_page    query     int     false  "Per page"
// @Success      200         {object}  respond.APIResponse
// @Router       /timesheet [get]
func (h *TimesheetHandler) GetTimesheet(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	q := r.URL.Query()
	userFilter, _ := strconv.Atoi(q.Get("user_id"))
	if userFilter == 0 {
		userFilter, _ = strconv.Atoi(q.Get("user"))
	}
	projFilter, _ := strconv.Atoi(q.Get("project_id"))
	taskFilter, _ := strconv.Atoi(q.Get("task_id"))
	pq := respond.ParsePageQuery(r)
	list, total, err := h.svc.GetTimesheetPaged(r.Context(), u, userFilter, projFilter, taskFilter, q.Get("from"), q.Get("to"), q.Get("search"), pq)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WritePaginated(w, dto.FromTimesheetEntries(list), pq, total)
}

// ExportTimesheet godoc
// @Summary      Export timesheet entries to Excel (.xlsx)
// @Tags         Timesheet
// @Security     BearerAuth
// @Produce      application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param        from    query     string  false  "From date"
// @Param        to      query     string  false  "To date"
// @Param        search  query     string  false  "Search"
// @Param        lang    query     string  false  "Language"
// @Success      200     {file}    binary
// @Router       /timesheet/export [get]
func (h *TimesheetHandler) ExportTimesheet(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	q := r.URL.Query()
	userFilter, _ := strconv.Atoi(q.Get("user_id"))
	if userFilter == 0 {
		userFilter, _ = strconv.Atoi(q.Get("user"))
	}
	projFilter, _ := strconv.Atoi(q.Get("project_id"))
	taskFilter, _ := strconv.Atoi(q.Get("task_id"))
	list, _, err := h.svc.GetTimesheetPaged(r.Context(), u, userFilter, projFilter, taskFilter, q.Get("from"), q.Get("to"), q.Get("search"), domain.PageQuery{All: true})
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	rows := make([][]interface{}, 0, len(list))
	for _, ts := range list {
		startStr, endStr := "-", "-"
		if ts.StartingTime != nil {
			startStr = ts.StartingTime.Format("2006-01-02 15:04")
		}
		if ts.EndingTime != nil {
			endStr = ts.EndingTime.Format("2006-01-02 15:04")
		}
		rows = append(rows, []interface{}{
			ts.ID, ts.UserName, ts.ProjectTitle, ts.TaskTitle, startStr, endStr, ts.TotalTime, ts.Note,
		})
	}
	respond.WriteExcel(w, r, fmt.Sprintf("Timesheet_%s.xlsx", time.Now().Format("2006-01-02")), respond.ExcelSheet{
		Name:    "Timesheet",
		Headers: []string{"ID", "User", "Project", "Task", "Starting Time", "Ending Time", "Total Time", "Note"},
		Rows:    rows,
	})
}

// CreateTimesheet godoc
// @Summary      Create timesheet entry or start timer
// @Tags         Timesheet
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.SaveTimesheetRequest  true  "Timesheet payload"
// @Success      200   {object}  respond.APIResponse
// @Router       /timesheet [post]
func (h *TimesheetHandler) CreateTimesheet(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	var req dto.SaveTimesheetRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	id, err := h.svc.CreateTimesheet(r.Context(), u, req.ToDomainInput())
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Timesheet entry created", dto.IDResponse{ID: id})
}

// EditTimesheet godoc
// @Summary      Update timesheet entry
// @Tags         Timesheet
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.SaveTimesheetRequest  true  "Timesheet payload"
// @Success      200   {object}  respond.APIResponse
// @Router       /timesheet [put]
func (h *TimesheetHandler) EditTimesheet(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	var req dto.SaveTimesheetRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	if err := h.svc.EditTimesheet(r.Context(), u, req.ToDomainInput()); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Timesheet entry updated", nil)
}

// StopTimesheetTimer godoc
// @Summary      Stop active timesheet timer
// @Tags         Timesheet
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.StopTimerRequest  true  "Timer info"
// @Success      200   {object}  respond.APIResponse
// @Router       /timesheet/stop [post]
func (h *TimesheetHandler) StopTimesheetTimer(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	var req dto.StopTimerRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	if err := h.svc.StopTimer(r.Context(), u, req.ID, req.TaskID, req.Note); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Timer stopped", nil)
}

// DeleteTimesheet godoc
// @Summary      Delete timesheet entry
// @Tags         Timesheet
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Timesheet ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /timesheet/{id} [delete]
func (h *TimesheetHandler) DeleteTimesheet(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.DeleteTimesheet(r.Context(), u, id); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Timesheet entry deleted", nil)
}
