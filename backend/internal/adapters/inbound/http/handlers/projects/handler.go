package projects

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

type ProjectHandler struct {
	svc ports.ProjectService
}

func NewProjectHandler(svc ports.ProjectService) *ProjectHandler {
	return &ProjectHandler{svc: svc}
}

// GetProjectStatuses godoc
// @Summary      List project statuses
// @Tags         Projects
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  respond.APIResponse
// @Router       /projects/statuses [get]
func (h *ProjectHandler) GetProjectStatuses(w http.ResponseWriter, r *http.Request) {
	list, err := h.svc.GetProjectStatuses(r.Context())
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "OK", dto.FromStatusOptions(list))
}

func parseProjectFilter(r *http.Request) domain.ProjectFilter {
	q := r.URL.Query()
	var filter domain.ProjectFilter
	filter.Status, _ = strconv.Atoi(q.Get("status"))
	filter.User, _ = strconv.Atoi(q.Get("user"))
	filter.Client, _ = strconv.Atoi(q.Get("client"))
	filter.Search = q.Get("search")
	filter.SortBy = q.Get("sort")
	return filter
}

// GetProjects godoc
// @Summary      List projects (paginated)
// @Tags         Projects
// @Security     BearerAuth
// @Produce      json
// @Param        status    query     int     false  "Status ID"
// @Param        user      query     int     false  "Assigned user ID"
// @Param        client    query     int     false  "Client user ID"
// @Param        search    query     string  false  "Search keyword"
// @Param        sort      query     string  false  "Sort mode (latest/oldest/name)"
// @Param        page      query     int     false  "Page"
// @Param        per_page  query     int     false  "Per page"
// @Success      200       {object}  respond.APIResponse
// @Router       /projects [get]
func (h *ProjectHandler) GetProjects(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	filter := parseProjectFilter(r)
	pq := respond.ParsePageQuery(r)
	list, total, err := h.svc.GetProjectsPaged(r.Context(), u, filter, pq)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WritePaginated(w, dto.FromProjects(list), pq, total)
}

// ExportProjects godoc
// @Summary      Export projects to Excel (.xlsx)
// @Tags         Projects
// @Security     BearerAuth
// @Produce      application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param        status  query     int     false  "Status ID"
// @Param        user    query     int     false  "User ID"
// @Param        client  query     int     false  "Client ID"
// @Param        search  query     string  false  "Search"
// @Param        sort    query     string  false  "Sort"
// @Param        lang    query     string  false  "Language"
// @Success      200     {file}    binary
// @Router       /projects/export [get]
func (h *ProjectHandler) ExportProjects(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	list, _, err := h.svc.GetProjectsPaged(r.Context(), u, parseProjectFilter(r), domain.PageQuery{All: true})
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	rows := make([][]interface{}, 0, len(list))
	for _, p := range list {
		names := make([]string, 0, len(p.Users))
		for _, usr := range p.Users {
			names = append(names, usr.FullName)
		}
		rows = append(rows, []interface{}{
			p.ID, p.Title, p.ClientName, p.StatusTitle, p.Budget,
			p.StartingDate, p.EndingDate, p.CompletedTasks, p.TotalTasks,
			strings.Join(names, ", "), p.Description,
		})
	}
	respond.WriteExcel(w, r, fmt.Sprintf("Projects_%s.xlsx", time.Now().Format("2006-01-02")), respond.ExcelSheet{
		Name:    "Projects",
		Headers: []string{"ID", "Title", "Client", "Status", "Budget", "Start Date", "Due Date", "Completed Tasks", "Total Tasks", "Assigned To", "Description"},
		Rows:    rows,
	})
}

// GetProjectDetail godoc
// @Summary      Get project details
// @Tags         Projects
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Project ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /projects/{id} [get]
func (h *ProjectHandler) GetProjectDetail(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	p, err := h.svc.GetProjectDetail(r.Context(), u, id)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "OK", dto.FromProject(*p))
}

// CreateProject godoc
// @Summary      Create project
// @Tags         Projects
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.SaveProjectRequest  true  "Project payload"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /projects [post]
func (h *ProjectHandler) CreateProject(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	var req dto.SaveProjectRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	id, err := h.svc.CreateProject(r.Context(), u, req.ToDomainInput())
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Project created successfully", dto.IDResponse{ID: id})
}

// EditProject godoc
// @Summary      Update project
// @Tags         Projects
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.SaveProjectRequest  true  "Project payload"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /projects [put]
func (h *ProjectHandler) EditProject(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	var req dto.SaveProjectRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	if err := h.svc.EditProject(r.Context(), u, req.ToDomainInput()); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Project updated successfully", nil)
}

// DeleteProject godoc
// @Summary      Delete project
// @Tags         Projects
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Project ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /projects/{id} [delete]
func (h *ProjectHandler) DeleteProject(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.DeleteProject(r.Context(), u, id); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Project deleted successfully", nil)
}

// GetProjectComments godoc
// @Summary      List project comments
// @Tags         Projects
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Project ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /projects/{id}/comments [get]
func (h *ProjectHandler) GetProjectComments(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	list, err := h.svc.GetProjectComments(r.Context(), u, id)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "OK", dto.FromComments(list))
}

// CreateProjectComment godoc
// @Summary      Add project comment
// @Tags         Projects
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id    path      int                 true  "Project ID"
// @Param        body  body      dto.CommentRequest  true  "Comment text"
// @Success      200   {object}  respond.APIResponse
// @Router       /projects/{id}/comments [post]
func (h *ProjectHandler) CreateProjectComment(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	var req dto.CommentRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	cid, err := h.svc.CreateProjectComment(r.Context(), u, id, req.Message)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Comment added", dto.IDResponse{ID: cid})
}

// GetProjectFiles godoc
// @Summary      List project files
// @Tags         Projects
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Project ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /projects/{id}/files [get]
func (h *ProjectHandler) GetProjectFiles(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	list, err := h.svc.GetProjectFiles(r.Context(), u, id)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "OK", dto.FromMediaFiles(list))
}

// UploadProjectFile godoc
// @Summary      Upload file to project
// @Tags         Projects
// @Security     BearerAuth
// @Accept       multipart/form-data
// @Produce      json
// @Param        id    path      int   true  "Project ID"
// @Param        file  formData  file  true  "Attachment"
// @Success      200   {object}  respond.APIResponse
// @Router       /projects/{id}/files [post]
func (h *ProjectHandler) UploadProjectFile(w http.ResponseWriter, r *http.Request) {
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
	mf, err := h.svc.UploadProjectFile(r.Context(), u, id, f, hdr.Filename, hdr.Header.Get("Content-Type"))
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "File uploaded", dto.FromMediaFile(mf))
}

// DeleteProjectFile godoc
// @Summary      Delete project file
// @Tags         Projects
// @Security     BearerAuth
// @Produce      json
// @Param        fileId  path      int  true  "File ID"
// @Success      200     {object}  respond.APIResponse
// @Router       /projects/files/{fileId} [delete]
func (h *ProjectHandler) DeleteProjectFile(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	fid, _ := strconv.Atoi(chi.URLParam(r, "fileId"))
	if err := h.svc.DeleteProjectFile(r.Context(), u, fid); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "File deleted", nil)
}
