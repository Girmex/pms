package users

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

type UserHandler struct {
	svc ports.UserService
}

func NewUserHandler(svc ports.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

// GetTeamList godoc
// @Summary      List internal team members (paginated)
// @Tags         Users
// @Security     BearerAuth
// @Produce      json
// @Param        search    query     string  false  "Search name/email/role"
// @Param        group_id  query     int     false  "Role group ID"
// @Param        active    query     string  false  "1 or 0"
// @Param        page      query     int     false  "Page number"
// @Param        per_page  query     int     false  "Items per page"
// @Success      200       {object}  respond.APIResponse
// @Router       /users/team [get]
func (h *UserHandler) GetTeamList(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	q := r.URL.Query()
	groupID, _ := strconv.Atoi(q.Get("group_id"))
	if groupID == 0 {
		groupID, _ = strconv.Atoi(q.Get("role"))
	}
	pq := respond.ParsePageQuery(r)
	list, total, err := h.svc.GetTeamListPaged(r.Context(), u, q.Get("search"), groupID, q.Get("active"), pq)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WritePaginated(w, dto.FromUsersList(list), pq, total)
}

// ExportTeam godoc
// @Summary      Export team members to Excel (.xlsx)
// @Tags         Users
// @Security     BearerAuth
// @Produce      application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param        search    query     string  false  "Search"
// @Param        group_id  query     int     false  "Role group ID"
// @Param        active    query     string  false  "Active flag"
// @Param        lang      query     string  false  "Language (en/amharic)"
// @Success      200       {file}    binary
// @Router       /users/team/export [get]
func (h *UserHandler) ExportTeam(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	q := r.URL.Query()
	groupID, _ := strconv.Atoi(q.Get("group_id"))
	if groupID == 0 {
		groupID, _ = strconv.Atoi(q.Get("role"))
	}
	list, _, err := h.svc.GetTeamListPaged(r.Context(), u, q.Get("search"), groupID, q.Get("active"), domain.PageQuery{All: true})
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	rows := make([][]interface{}, 0, len(list))
	for _, usr := range list {
		status := "Inactive"
		if usr.Active == 1 {
			status = "Active"
		}
		rows = append(rows, []interface{}{
			usr.ID, usr.FullName, usr.Email, usr.Phone, usr.Role, usr.ProjectsCount, usr.TasksCount, status,
		})
	}
	respond.WriteExcel(w, r, fmt.Sprintf("Team_Members_%s.xlsx", time.Now().Format("2006-01-02")), respond.ExcelSheet{
		Name:    "Team Members",
		Headers: []string{"ID", "Name", "Email", "Phone", "Role", "Projects Count", "Tasks Count", "Status"},
		Rows:    rows,
	})
}

// GetClientList godoc
// @Summary      List clients (paginated)
// @Tags         Users
// @Security     BearerAuth
// @Produce      json
// @Param        search    query     string  false  "Search"
// @Param        active    query     string  false  "1 or 0"
// @Param        page      query     int     false  "Page"
// @Param        per_page  query     int     false  "Per page"
// @Success      200       {object}  respond.APIResponse
// @Router       /users/clients [get]
func (h *UserHandler) GetClientList(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	q := r.URL.Query()
	pq := respond.ParsePageQuery(r)
	list, total, err := h.svc.GetClientListPaged(r.Context(), u, q.Get("search"), q.Get("active"), pq)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WritePaginated(w, dto.FromUsersList(list), pq, total)
}

// ExportClients godoc
// @Summary      Export clients to Excel (.xlsx)
// @Tags         Users
// @Security     BearerAuth
// @Produce      application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param        search  query     string  false  "Search"
// @Param        active  query     string  false  "Active flag"
// @Param        lang    query     string  false  "Language"
// @Success      200     {file}    binary
// @Router       /users/clients/export [get]
func (h *UserHandler) ExportClients(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	q := r.URL.Query()
	list, _, err := h.svc.GetClientListPaged(r.Context(), u, q.Get("search"), q.Get("active"), domain.PageQuery{All: true})
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	rows := make([][]interface{}, 0, len(list))
	for _, c := range list {
		status := "Inactive"
		if c.Active == 1 {
			status = "Active"
		}
		rows = append(rows, []interface{}{
			c.ID, c.FullName, c.Company, c.Email, c.Phone, c.ProjectsCount, status,
		})
	}
	respond.WriteExcel(w, r, fmt.Sprintf("Clients_%s.xlsx", time.Now().Format("2006-01-02")), respond.ExcelSheet{
		Name:    "Clients",
		Headers: []string{"ID", "Name", "Company", "Email", "Phone", "Projects Count", "Status"},
		Rows:    rows,
	})
}

// GetAllSystemUsers godoc
// @Summary      List all system users (paginated)
// @Tags         Users
// @Security     BearerAuth
// @Produce      json
// @Param        search    query     string  false  "Search"
// @Param        group_id  query     int     false  "Role ID"
// @Param        active    query     string  false  "Active"
// @Param        page      query     int     false  "Page"
// @Param        per_page  query     int     false  "Per page"
// @Success      200       {object}  respond.APIResponse
// @Router       /users/all [get]
func (h *UserHandler) GetAllSystemUsers(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	q := r.URL.Query()
	groupID, _ := strconv.Atoi(q.Get("group_id"))
	if groupID == 0 {
		groupID, _ = strconv.Atoi(q.Get("role"))
	}
	pq := respond.ParsePageQuery(r)
	list, total, err := h.svc.GetAllSystemUsersPaged(r.Context(), u, q.Get("search"), groupID, q.Get("active"), pq)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WritePaginated(w, dto.FromUsersList(list), pq, total)
}

// GetUserByID godoc
// @Summary      Get user by ID
// @Tags         Users
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "User ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /users/{id} [get]
func (h *UserHandler) GetUserByID(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	item, err := h.svc.GetUserByID(r.Context(), u, id)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "OK", dto.FromUserItem(*item))
}

// GetProfile godoc
// @Summary      Get authenticated user profile
// @Tags         Users
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  respond.APIResponse
// @Router       /users/profile [get]
func (h *UserHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	prof, err := h.svc.GetProfile(r.Context(), u)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "OK", prof)
}

// GetCompanyDetails godoc
// @Summary      Get company details for user
// @Tags         Users
// @Security     BearerAuth
// @Produce      json
// @Param        user_id  query     int  false  "Target user ID (Admin)"
// @Success      200      {object}  respond.APIResponse
// @Router       /users/company [get]
func (h *UserHandler) GetCompanyDetails(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	uid := u.ID
	if qid, err := strconv.Atoi(r.URL.Query().Get("user_id")); err == nil && qid > 0 && u.IsAdmin() {
		uid = qid
	}
	respond.WriteSuccess(w, "OK", h.svc.GetCompanyDetails(r.Context(), uid))
}
