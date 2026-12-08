package collaboration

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

type CollabHandler struct {
	svc ports.CollaborationService
}

func NewCollabHandler(svc ports.CollaborationService) *CollabHandler {
	return &CollabHandler{svc: svc}
}

// GetTodos godoc
// @Summary      List user ToDo items (paginated)
// @Tags         Collaboration
// @Security     BearerAuth
// @Produce      json
// @Param        filter    query     string  false  "Filter (today/upcoming/pending/overdue/finished)"
// @Param        search    query     string  false  "Search"
// @Param        page      query     int     false  "Page"
// @Param        per_page  query     int     false  "Per page"
// @Success      200       {object}  respond.APIResponse
// @Router       /todo [get]
func (h *CollabHandler) GetTodos(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	q := r.URL.Query()
	pq := respond.ParsePageQuery(r)
	list, total, err := h.svc.GetTodosPaged(r.Context(), u, q.Get("filter"), q.Get("search"), pq)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WritePaginated(w, dto.FromTodos(list), pq, total)
}

// ExportTodos godoc
// @Summary      Export ToDo items to Excel (.xlsx)
// @Tags         Collaboration
// @Security     BearerAuth
// @Produce      application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param        filter  query     string  false  "Filter"
// @Param        search  query     string  false  "Search"
// @Param        lang    query     string  false  "Language"
// @Success      200     {file}    binary
// @Router       /todo/export [get]
func (h *CollabHandler) ExportTodos(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	q := r.URL.Query()
	list, _, err := h.svc.GetTodosPaged(r.Context(), u, q.Get("filter"), q.Get("search"), domain.PageQuery{All: true})
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	rows := make([][]interface{}, 0, len(list))
	for _, it := range list {
		status := it.DaysStatus
		if it.Done == 1 {
			status = "Finished"
		}
		rows = append(rows, []interface{}{it.ID, it.Todo, it.DueDate, status})
	}
	respond.WriteExcel(w, r, fmt.Sprintf("ToDo_%s.xlsx", time.Now().Format("2006-01-02")), respond.ExcelSheet{
		Name:    "ToDo",
		Headers: []string{"ID", "Title", "Due Date", "Status"},
		Rows:    rows,
	})
}

// CreateTodo godoc
// @Summary      Create ToDo item
// @Tags         Collaboration
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.SaveTodoRequest  true  "ToDo payload"
// @Success      200   {object}  respond.APIResponse
// @Router       /todo [post]
func (h *CollabHandler) CreateTodo(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	var req dto.SaveTodoRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	id, err := h.svc.CreateTodo(r.Context(), u, req.Todo, req.DueDate)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "ToDo created", dto.IDResponse{ID: id})
}

// EditTodo godoc
// @Summary      Update ToDo item
// @Tags         Collaboration
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.SaveTodoRequest  true  "ToDo payload"
// @Success      200   {object}  respond.APIResponse
// @Router       /todo [put]
func (h *CollabHandler) EditTodo(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	var req dto.SaveTodoRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	if err := h.svc.EditTodo(r.Context(), u, req.ResolveID(), req.Todo, req.DueDate); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "ToDo updated", nil)
}

// UpdateTodoStatus godoc
// @Summary      Toggle ToDo completion status
// @Tags         Collaboration
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.UpdateTodoStatusRequest  true  "Status payload"
// @Success      200   {object}  respond.APIResponse
// @Router       /todo/status [patch]
func (h *CollabHandler) UpdateTodoStatus(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	var req dto.UpdateTodoStatusRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	if err := h.svc.UpdateTodoStatus(r.Context(), u, req.ID, req.Status); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "ToDo status updated", nil)
}

// DeleteTodo godoc
// @Summary      Delete ToDo item
// @Tags         Collaboration
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "ToDo ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /todo/{id} [delete]
func (h *CollabHandler) DeleteTodo(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.DeleteTodo(r.Context(), u, id); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "ToDo deleted", nil)
}

// GetNotes godoc
// @Summary      List personal notes (paginated)
// @Tags         Collaboration
// @Security     BearerAuth
// @Produce      json
// @Param        search    query     string  false  "Search"
// @Param        page      query     int     false  "Page"
// @Param        per_page  query     int     false  "Per page"
// @Success      200       {object}  respond.APIResponse
// @Router       /notes [get]
func (h *CollabHandler) GetNotes(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	pq := respond.ParsePageQuery(r)
	list, total, err := h.svc.GetNotesPaged(r.Context(), u, r.URL.Query().Get("search"), pq)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WritePaginated(w, dto.FromNotes(list), pq, total)
}

// CreateNote godoc
// @Summary      Create note
// @Tags         Collaboration
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.SaveNoteRequest  true  "Note payload"
// @Success      200   {object}  respond.APIResponse
// @Router       /notes [post]
func (h *CollabHandler) CreateNote(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	var req dto.SaveNoteRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	id, err := h.svc.CreateNote(r.Context(), u, req.Description)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Note created", dto.IDResponse{ID: id})
}

// EditNote godoc
// @Summary      Update note
// @Tags         Collaboration
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.SaveNoteRequest  true  "Note payload"
// @Success      200   {object}  respond.APIResponse
// @Router       /notes [put]
func (h *CollabHandler) EditNote(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	var req dto.SaveNoteRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	if err := h.svc.EditNote(r.Context(), u, req.ResolveID(), req.Description); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Note updated", nil)
}

// DeleteNote godoc
// @Summary      Delete note
// @Tags         Collaboration
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Note ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /notes/{id} [delete]
func (h *CollabHandler) DeleteNote(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.DeleteNote(r.Context(), u, id); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Note deleted", nil)
}

// GetNotifications godoc
// @Summary      List notifications (paginated)
// @Tags         Notifications
// @Security     BearerAuth
// @Produce      json
// @Param        is_read   query     string  false  "0 or 1"
// @Param        type      query     string  false  "Type"
// @Param        search    query     string  false  "Search"
// @Param        page      query     int     false  "Page"
// @Param        per_page  query     int     false  "Per page"
// @Success      200       {object}  respond.APIResponse
// @Router       /notifications [get]
func (h *CollabHandler) GetNotifications(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	q := r.URL.Query()
	pq := respond.ParsePageQuery(r)
	list, total, err := h.svc.GetNotificationsPaged(r.Context(), u, q.Get("is_read"), q.Get("type"), q.Get("search"), pq)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WritePaginated(w, dto.FromNotifications(list), pq, total)
}

// GetLiveNotifications godoc
// @Summary      Poll live notifications and unread chat count
// @Tags         Notifications
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  respond.APIResponse
// @Router       /notifications/live [get]
func (h *CollabHandler) GetLiveNotifications(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	notifs, unreadChat, err := h.svc.GetLiveNotifications(r.Context(), u)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "OK", dto.LiveNotificationsResponse{
		Notifications:  dto.FromNotifications(notifs),
		UnreadChat:     unreadChat,
		UnreadMsgCount: unreadChat,
	})
}

// MarkAllNotificationsRead godoc
// @Summary      Mark all notifications read
// @Tags         Notifications
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  respond.APIResponse
// @Router       /notifications/mark-read [post]
func (h *CollabHandler) MarkAllNotificationsRead(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	if err := h.svc.MarkAllNotificationsRead(r.Context(), u); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "All notifications marked read", nil)
}

// DeleteNotification godoc
// @Summary      Delete notification
// @Tags         Notifications
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Notification ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /notifications/{id} [delete]
func (h *CollabHandler) DeleteNotification(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.DeleteNotification(r.Context(), u, id); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Notification deleted", nil)
}

// GetBroadcasts godoc
// @Summary      List broadcast mail logs (Admin, paginated)
// @Tags         Broadcast
// @Security     BearerAuth
// @Produce      json
// @Param        from      query     string  false  "From date"
// @Param        to        query     string  false  "To date"
// @Param        search    query     string  false  "Search"
// @Param        page      query     int     false  "Page"
// @Param        per_page  query     int     false  "Per page"
// @Success      200       {object}  respond.APIResponse
// @Router       /broadcast [get]
func (h *CollabHandler) GetBroadcasts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	pq := respond.ParsePageQuery(r)
	list, total, err := h.svc.GetBroadcastsPaged(r.Context(), q.Get("from"), q.Get("to"), q.Get("search"), pq)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WritePaginated(w, dto.FromBroadcasts(list), pq, total)
}

// ExportBroadcasts godoc
// @Summary      Export broadcast mail logs to Excel (.xlsx)
// @Tags         Broadcast
// @Security     BearerAuth
// @Produce      application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param        from    query     string  false  "From date"
// @Param        to      query     string  false  "To date"
// @Param        search  query     string  false  "Search"
// @Param        lang    query     string  false  "Language"
// @Success      200     {file}    binary
// @Router       /broadcast/export [get]
func (h *CollabHandler) ExportBroadcasts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	list, _, err := h.svc.GetBroadcastsPaged(r.Context(), q.Get("from"), q.Get("to"), q.Get("search"), domain.PageQuery{All: true})
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	rows := make([][]interface{}, 0, len(list))
	for _, b := range list {
		rows = append(rows, []interface{}{
			b.ID, b.Subject, strings.Join(b.ToWhom, ", "), b.FromUser, b.Created.Format("2006-01-02 15:04"),
		})
	}
	respond.WriteExcel(w, r, fmt.Sprintf("Broadcast_%s.xlsx", time.Now().Format("2006-01-02")), respond.ExcelSheet{
		Name:    "Broadcast Mail",
		Headers: []string{"ID", "Subject", "Recipients", "Sent By", "Created"},
		Rows:    rows,
	})
}

// CreateBroadcast godoc
// @Summary      Send broadcast email (Admin)
// @Tags         Broadcast
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.CreateBroadcastRequest  true  "Broadcast payload"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /broadcast [post]
func (h *CollabHandler) CreateBroadcast(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	var req dto.CreateBroadcastRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	id, sent, err := h.svc.CreateBroadcast(r.Context(), u, req.ToUser, req.Subject, req.Message)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Broadcast sent", dto.CreateBroadcastResponse{ID: id, RecipientsCount: sent})
}

// DeleteBroadcast godoc
// @Summary      Delete broadcast log (Admin)
// @Tags         Broadcast
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Broadcast ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /broadcast/{id} [delete]
func (h *CollabHandler) DeleteBroadcast(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.DeleteBroadcast(r.Context(), id); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Broadcast deleted", nil)
}
