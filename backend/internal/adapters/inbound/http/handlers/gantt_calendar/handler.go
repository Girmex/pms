package gantt_calendar

import (
	"net/http"
	"strconv"

	"pms-backend/internal/adapters/inbound/http/dto"
	appmw "pms-backend/internal/adapters/inbound/http/middleware"
	"pms-backend/internal/adapters/inbound/http/respond"
	"pms-backend/internal/ports"
)

type GanttCalendarHandler struct {
	svc ports.GanttCalendarService
}

func NewGanttCalendarHandler(svc ports.GanttCalendarService) *GanttCalendarHandler {
	return &GanttCalendarHandler{svc: svc}
}

// GetGanttData godoc
// @Summary      Get Gantt timeline items
// @Tags         Schedule
// @Security     BearerAuth
// @Produce      json
// @Param        project_id  query     int  false  "Project ID"
// @Param        status      query     int  false  "Status ID"
// @Param        user        query     int  false  "User ID"
// @Param        client      query     int  false  "Client ID"
// @Success      200         {object}  respond.APIResponse
// @Router       /gantt [get]
func (h *GanttCalendarHandler) GetGanttData(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	q := r.URL.Query()
	projID, _ := strconv.Atoi(q.Get("project_id"))
	status, _ := strconv.Atoi(q.Get("status"))
	userF, _ := strconv.Atoi(q.Get("user"))
	clientF, _ := strconv.Atoi(q.Get("client"))
	items, err := h.svc.GetGanttData(r.Context(), u, projID, status, userF, clientF)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "OK", dto.FromGanttItems(items))
}

// EditGantt godoc
// @Summary      Update Gantt bar start/end dates
// @Tags         Schedule
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.EditGanttRequest  true  "Timeline dates"
// @Success      200   {object}  respond.APIResponse
// @Router       /gantt [post]
func (h *GanttCalendarHandler) EditGantt(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	var req dto.EditGanttRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	if err := h.svc.EditGantt(r.Context(), u, req.UpdateID, req.IsProject, req.StartingDate, req.EndingDate); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Timeline updated", nil)
}

// GetCalendarEvents godoc
// @Summary      Get calendar events
// @Tags         Schedule
// @Security     BearerAuth
// @Produce      json
// @Param        project_id  query     int  false  "Project ID"
// @Param        status      query     int  false  "Status ID"
// @Success      200         {object}  respond.APIResponse
// @Router       /calendar [get]
func (h *GanttCalendarHandler) GetCalendarEvents(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	q := r.URL.Query()
	projID, _ := strconv.Atoi(q.Get("project_id"))
	status, _ := strconv.Atoi(q.Get("status"))
	userF, _ := strconv.Atoi(q.Get("user"))
	clientF, _ := strconv.Atoi(q.Get("client"))
	items, err := h.svc.GetCalendarEvents(r.Context(), u, projID, status, userF, clientF)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "OK", dto.FromCalendarEvents(items))
}
