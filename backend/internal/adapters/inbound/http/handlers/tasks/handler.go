package tasks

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

type TaskHandler struct {
	svc ports.TaskService
}

func NewTaskHandler(svc ports.TaskService) *TaskHandler {
	return &TaskHandler{svc: svc}
}

// GetTaskStatusesAndPriorities godoc
// @Summary      Get task status and priority metadata
// @Tags         Tasks
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  respond.APIResponse
// @Router       /tasks/meta [get]
func (h *TaskHandler) GetTaskStatusesAndPriorities(w http.ResponseWriter, r *http.Request) {
	statuses, priorities, err := h.svc.GetMeta(r.Context())
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "OK", dto.TaskMetaResponse{
		Statuses:   dto.FromStatusOptions(statuses),
		Priorities: dto.FromStatusOptions(priorities),
	})
}

func parseTaskFilter(r *http.Request) domain.TaskFilter {
	q := r.URL.Query()
	var filter domain.TaskFilter
	filter.ProjectID, _ = strconv.Atoi(q.Get("project_id"))
	filter.User, _ = strconv.Atoi(q.Get("user"))
	filter.Status, _ = strconv.Atoi(q.Get("status"))
	filter.Priority, _ = strconv.Atoi(q.Get("priority"))
	filter.UpcomingDays, _ = strconv.Atoi(q.Get("upcoming"))
	filter.Search = q.Get("search")
	filter.SortBy = q.Get("sort")
	return filter
}

// GetTasks godoc
// @Summary      List tasks (paginated)
// @Tags         Tasks
// @Security     BearerAuth
// @Produce      json
// @Param        project_id  query     int     false  "Project ID"
// @Param        user        query     int     false  "User ID"
// @Param        status      query     int     false  "Status ID"
// @Param        priority    query     int     false  "Priority ID"
// @Param        upcoming    query     int     false  "Upcoming days"
// @Param        search      query     string  false  "Search"
// @Param        page        query     int     false  "Page"
// @Param        per_page    query     int     false  "Per page"
// @Success      200         {object}  respond.APIResponse
// @Router       /tasks [get]
func (h *TaskHandler) GetTasks(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	filter := parseTaskFilter(r)
	pq := respond.ParsePageQuery(r)
	list, total, err := h.svc.GetTasksPaged(r.Context(), u, filter, pq)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WritePaginated(w, dto.FromTasks(list), pq, total)
}

// ExportTasks godoc
// @Summary      Export tasks to Excel (.xlsx)
// @Tags         Tasks
// @Security     BearerAuth
// @Produce      application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param        project_id  query     int     false  "Project ID"
// @Param        status      query     int     false  "Status ID"
// @Param        search      query     string  false  "Search"
// @Param        lang        query     string  false  "Language"
// @Success      200         {file}    binary
// @Router       /tasks/export [get]
func (h *TaskHandler) ExportTasks(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	list, _, err := h.svc.GetTasksPaged(r.Context(), u, parseTaskFilter(r), domain.PageQuery{All: true})
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	rows := make([][]interface{}, 0, len(list))
	for _, t := range list {
		names := make([]string, 0, len(t.Users))
		for _, usr := range t.Users {
			names = append(names, usr.FullName)
		}
		rows = append(rows, []interface{}{
			t.ID, t.Title, t.ProjectTitle, t.StatusTitle, t.PriorityTitle,
			t.StartingDate, t.DueDate, strings.Join(names, ", "), t.Description,
		})
	}
	respond.WriteExcel(w, r, fmt.Sprintf("Tasks_%s.xlsx", time.Now().Format("2006-01-02")), respond.ExcelSheet{
		Name:    "Tasks",
		Headers: []string{"ID", "Title", "Project", "Status", "Priority", "Start Date", "Due Date", "Assigned To", "Description"},
		Rows:    rows,
	})
}

// GetTaskByID godoc
// @Summary      Get task by ID
// @Tags         Tasks
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Task ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /tasks/{id} [get]
func (h *TaskHandler) GetTaskByID(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	t, err := h.svc.GetTaskByID(r.Context(), u, id)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "OK", dto.FromTask(*t))
}

// CreateTask godoc
// @Summary      Create task
// @Tags         Tasks
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.SaveTaskRequest  true  "Task payload"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /tasks [post]
func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	var req dto.SaveTaskRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	id, err := h.svc.CreateTask(r.Context(), u, req.ToDomainInput())
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Task created successfully", dto.IDResponse{ID: id})
}

// EditTask godoc
// @Summary      Update task
// @Tags         Tasks
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.SaveTaskRequest  true  "Task payload"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /tasks [put]
func (h *TaskHandler) EditTask(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	var req dto.SaveTaskRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	if err := h.svc.EditTask(r.Context(), u, req.ToDomainInput()); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Task updated successfully", nil)
}

// UpdateTaskStatus godoc
// @Summary      Update task status
// @Tags         Tasks
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.UpdateTaskStatusRequest  true  "Status payload"
// @Success      200   {object}  respond.APIResponse
// @Router       /tasks/status [patch]
func (h *TaskHandler) UpdateTaskStatus(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	var req dto.UpdateTaskStatusRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	if err := h.svc.UpdateTaskStatus(r.Context(), u, req.ID, req.Status); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Task status updated", nil)
}

// DeleteTask godoc
// @Summary      Delete task
// @Tags         Tasks
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Task ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /tasks/{id} [delete]
func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.DeleteTask(r.Context(), u, id); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Task deleted successfully", nil)
}

// GetTaskComments godoc
// @Summary      List task comments
// @Tags         Tasks
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Task ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /tasks/{id}/comments [get]
func (h *TaskHandler) GetTaskComments(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	list, err := h.svc.GetTaskComments(r.Context(), u, id)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "OK", dto.FromComments(list))
}

// CreateTaskComment godoc
// @Summary      Add task comment
// @Tags         Tasks
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id    path      int                 true  "Task ID"
// @Param        body  body      dto.CommentRequest  true  "Comment text"
// @Success      200   {object}  respond.APIResponse
// @Router       /tasks/{id}/comments [post]
func (h *TaskHandler) CreateTaskComment(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	var req dto.CommentRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	cid, err := h.svc.CreateTaskComment(r.Context(), u, id, req.Message)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Comment added", dto.IDResponse{ID: cid})
}

// DeleteComment godoc
// @Summary      Delete a comment
// @Tags         Tasks
// @Security     BearerAuth
// @Produce      json
// @Param        commentId  path      int  true  "Comment ID"
// @Success      200        {object}  respond.APIResponse
// @Router       /comments/{commentId} [delete]
func (h *TaskHandler) DeleteComment(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	cid, _ := strconv.Atoi(chi.URLParam(r, "commentId"))
	if err := h.svc.DeleteComment(r.Context(), u, cid); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Comment deleted", nil)
}

// GetTaskFiles godoc
// @Summary      List task files
// @Tags         Tasks
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Task ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /tasks/{id}/files [get]
func (h *TaskHandler) GetTaskFiles(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	list, err := h.svc.GetTaskFiles(r.Context(), u, id)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "OK", dto.FromMediaFiles(list))
}

// UploadTaskFile godoc
// @Summary      Upload task file
// @Tags         Tasks
// @Security     BearerAuth
// @Accept       multipart/form-data
// @Produce      json
// @Param        id    path      int   true  "Task ID"
// @Param        file  formData  file  true  "Attachment"
// @Success      200   {object}  respond.APIResponse
// @Router       /tasks/{id}/files [post]
func (h *TaskHandler) UploadTaskFile(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		respond.WriteError(w, http.StatusBadRequest, "Invalid multipart upload")
		return
	}
	f, hdr, err := r.FormFile("file")
	if err != nil {
		respond.WriteError(w, http.StatusBadRequest, "File is required")
		return
	}
	defer f.Close()
	mf, err := h.svc.UploadTaskFile(r.Context(), u, id, f, hdr.Filename, hdr.Header.Get("Content-Type"))
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "File uploaded", dto.FromMediaFile(mf))
}

// DeleteTaskFile godoc
// @Summary      Delete task file
// @Tags         Tasks
// @Security     BearerAuth
// @Produce      json
// @Param        fileId  path      int  true  "File ID"
// @Success      200     {object}  respond.APIResponse
// @Router       /tasks/files/{fileId} [delete]
func (h *TaskHandler) DeleteTaskFile(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	fid, _ := strconv.Atoi(chi.URLParam(r, "fileId"))
	if err := h.svc.DeleteTaskFile(r.Context(), u, fid); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "File deleted", nil)
}
