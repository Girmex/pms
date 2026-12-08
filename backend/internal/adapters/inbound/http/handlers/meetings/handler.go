package meetings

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

type MeetingHandler struct {
	svc ports.MeetingService
}

func NewMeetingHandler(svc ports.MeetingService) *MeetingHandler {
	return &MeetingHandler{svc: svc}
}

// GetMeetings godoc
// @Summary      List video meetings (paginated)
// @Tags         Meetings
// @Security     BearerAuth
// @Produce      json
// @Param        status    query     string  false  "Status"
// @Param        from      query     string  false  "From date"
// @Param        to        query     string  false  "To date"
// @Param        search    query     string  false  "Search"
// @Param        page      query     int     false  "Page"
// @Param        per_page  query     int     false  "Per page"
// @Success      200       {object}  respond.APIResponse
// @Router       /meetings [get]
func (h *MeetingHandler) GetMeetings(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	q := r.URL.Query()
	pq := respond.ParsePageQuery(r)
	list, total, err := h.svc.GetMeetingsPaged(r.Context(), u, q.Get("status"), q.Get("from"), q.Get("to"), q.Get("search"), pq)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WritePaginated(w, dto.FromMeetings(list), pq, total)
}

// ExportMeetings godoc
// @Summary      Export meetings to Excel (.xlsx)
// @Tags         Meetings
// @Security     BearerAuth
// @Produce      application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param        status  query     string  false  "Status"
// @Param        search  query     string  false  "Search"
// @Param        lang    query     string  false  "Language"
// @Success      200     {file}    binary
// @Router       /meetings/export [get]
func (h *MeetingHandler) ExportMeetings(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	q := r.URL.Query()
	list, _, err := h.svc.GetMeetingsPaged(r.Context(), u, q.Get("status"), q.Get("from"), q.Get("to"), q.Get("search"), domain.PageQuery{All: true})
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	rows := make([][]interface{}, 0, len(list))
	for _, m := range list {
		rows = append(rows, []interface{}{
			m.ID, m.Title, m.CreatedUser, m.StartingDateAndTime.Format("2006-01-02 15:04"), m.Duration, m.StatusLabel,
		})
	}
	respond.WriteExcel(w, r, fmt.Sprintf("Meetings_%s.xlsx", time.Now().Format("2006-01-02")), respond.ExcelSheet{
		Name:    "Meetings",
		Headers: []string{"ID", "Title", "Host", "Starting Time", "Duration (mins)", "Status"},
		Rows:    rows,
	})
}

// GetMeetingByID godoc
// @Summary      Get meeting details
// @Tags         Meetings
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Meeting ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /meetings/{id} [get]
func (h *MeetingHandler) GetMeetingByID(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	m, err := h.svc.GetMeetingByID(r.Context(), u, id)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "OK", dto.FromMeeting(*m))
}

// CreateMeeting godoc
// @Summary      Schedule video meeting
// @Tags         Meetings
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.SaveMeetingRequest  true  "Meeting payload"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /meetings [post]
func (h *MeetingHandler) CreateMeeting(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	var req dto.SaveMeetingRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	id, err := h.svc.CreateMeeting(r.Context(), u, req.ToDomainInput())
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Meeting created", dto.IDResponse{ID: id})
}

// EditMeeting godoc
// @Summary      Update video meeting
// @Tags         Meetings
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.SaveMeetingRequest  true  "Meeting payload"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /meetings [put]
func (h *MeetingHandler) EditMeeting(w http.ResponseWriter, r *http.Request) {
	var req dto.SaveMeetingRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	if err := h.svc.EditMeeting(r.Context(), req.ToDomainInput()); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Meeting updated", nil)
}

// EndMeeting godoc
// @Summary      End live meeting
// @Tags         Meetings
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Meeting ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /meetings/{id}/end [post]
func (h *MeetingHandler) EndMeeting(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.EndMeeting(r.Context(), u, id); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Meeting ended", nil)
}

// DeleteMeeting godoc
// @Summary      Delete meeting
// @Tags         Meetings
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Meeting ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /meetings/{id} [delete]
func (h *MeetingHandler) DeleteMeeting(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.DeleteMeeting(r.Context(), id); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Meeting deleted", nil)
}
