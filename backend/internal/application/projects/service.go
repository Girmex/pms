package projects

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"

	"pms-backend/internal/domain"
	"pms-backend/internal/domain/auth"
	"pms-backend/internal/domain/projects"
	"pms-backend/internal/ports"
	"pms-backend/internal/shared/utils"
)

type ProjectService struct {
	projects    ports.ProjectRepository
	users       ports.UserRepository
	collab      ports.CollaborationRepository
	settings    ports.SettingsRepository
	email       ports.EmailService
	storage     ports.FileStorage
	frontendURL string
}

func NewProjectService(
	projects ports.ProjectRepository,
	users ports.UserRepository,
	collab ports.CollaborationRepository,
	settings ports.SettingsRepository,
	email ports.EmailService,
	storage ports.FileStorage,
	frontendURL string,
) *ProjectService {
	return &ProjectService{
		projects: projects, users: users, collab: collab, settings: settings, email: email, storage: storage, frontendURL: frontendURL,
	}
}

func (s *ProjectService) ensureProjectAccess(ctx context.Context, user *auth.AuthUser, projectID int) error {
	if user.IsAdmin() {
		return nil
	}
	if user.IsClient() {
		cid, err := s.projects.GetProjectClientID(ctx, projectID)
		if err != nil || cid == nil || *cid != user.ID {
			return domain.NewError(domain.ErrForbidden, "Access Denied")
		}
		return nil
	}
	ok, err := s.projects.IsUserInProject(ctx, projectID, user.ID)
	if err != nil || !ok {
		return domain.NewError(domain.ErrForbidden, "Access Denied")
	}
	return nil
}

func (s *ProjectService) GetProjects(ctx context.Context, user *auth.AuthUser, filter projects.ProjectFilter) ([]projects.Project, error) {
	list, _, err := s.GetProjectsPaged(ctx, user, filter, domain.PageQuery{All: true})
	return list, err
}

func (s *ProjectService) GetProjectsPaged(ctx context.Context, user *auth.AuthUser, filter projects.ProjectFilter, pq domain.PageQuery) ([]projects.Project, int, error) {
	list, total, err := s.projects.ListProjectsPaged(ctx, user, filter, pq)
	if err != nil {
		return nil, 0, err
	}
	if !user.IsAdmin() && !s.settings.HasPermission(ctx, user.GroupID, "project_budget") {
		for i := range list {
			list[i].Budget = 0
		}
	}
	return list, total, nil
}

func (s *ProjectService) GetProjectDetail(ctx context.Context, user *auth.AuthUser, id int) (*projects.Project, error) {
	if id <= 0 {
		return nil, domain.NewError(domain.ErrBadRequest, "Invalid project ID")
	}
	p, err := s.projects.GetProjectByID(ctx, id)
	if err != nil {
		return nil, domain.NewError(domain.ErrNotFound, "Project not found")
	}
	if err := s.ensureProjectAccess(ctx, user, id); err != nil {
		return nil, err
	}
	if !user.IsAdmin() && !s.settings.HasPermission(ctx, user.GroupID, "project_budget") {
		p.Budget = 0
	}
	for _, nt := range []string{"new_project", "project_status", "project_file", "project_comment"} {
		s.collab.MarkNotificationsRead(ctx, user.ID, nt, id)
	}
	return p, nil
}

func (s *ProjectService) GetProjectStatuses(ctx context.Context) ([]projects.StatusOption, error) {
	return s.projects.ListProjectStatuses(ctx)
}

func (s *ProjectService) CreateProject(ctx context.Context, user *auth.AuthUser, input projects.SaveProjectInput) (int, error) {
	input.Title = strings.TrimSpace(input.Title)
	if input.Title == "" || input.StartingDate == "" || input.EndingDate == "" {
		return 0, domain.NewError(domain.ErrBadRequest, "Title, starting date, and ending date are required")
	}
	startDt, err1 := utils.ParseDate(input.StartingDate)
	endDt, err2 := utils.ParseDate(input.EndingDate)
	if err1 != nil || err2 != nil {
		return 0, domain.NewError(domain.ErrBadRequest, "Invalid date format")
	}
	if endDt.Before(startDt) {
		return 0, domain.NewError(domain.ErrBadRequest, "Ending date cannot be before starting date")
	}
	if input.Status <= 0 {
		input.Status = 1
	}
	input.StartingDate = startDt.Format("2006-01-02")
	input.EndingDate = endDt.Format("2006-01-02")

	assigned := input.Users
	if len(assigned) == 0 {
		assigned = []int{user.ID}
	} else if !user.IsAdmin() {
		hasCreator := false
		for _, id := range assigned {
			if id == user.ID {
				hasCreator = true
				break
			}
		}
		if !hasCreator {
			assigned = append(assigned, user.ID)
		}
	}

	projID, err := s.projects.CreateProject(ctx, user.ID, input, assigned)
	if err != nil {
		return 0, err
	}

	for _, uid := range assigned {
		if uid != user.ID {
			s.collab.CreateNotification(ctx, "new_project", projID, user.ID, uid, input.Title)
		}
	}
	if input.ClientID != nil && *input.ClientID > 0 && *input.ClientID != user.ID {
		s.collab.CreateNotification(ctx, "new_project", projID, user.ID, *input.ClientID, input.Title)
	}
	utils.NotifyAdmins(ctx, s.users, s.collab, "new_project", projID, user.ID, input.Title)

	if input.SendEmailNotification {
		projURL := strings.TrimRight(s.frontendURL, "/") + "/portal/projects/" + strconv.Itoa(projID)
		vars := map[string]string{
			"{PROJECT_TITLE}":       input.Title,
			"{PROJET_TITLE}":        input.Title,
			"{PROJECT_DESCRIPTION}": input.Description,
			"{STARTING_DATE}":       input.StartingDate,
			"{ENDING_DATE}":         input.EndingDate,
			"{BUDGET}":              fmt.Sprintf("%.2f", input.Budget),
			"{PROJECT_URL}":         projURL,
		}
		for _, uid := range assigned {
			if em, err := s.users.GetUserEmail(ctx, uid); err == nil {
				_ = s.email.SendTemplate(ctx, em, "new_project", vars)
			}
		}
		if input.ClientID != nil && *input.ClientID > 0 {
			if em, err := s.users.GetUserEmail(ctx, *input.ClientID); err == nil {
				_ = s.email.SendTemplate(ctx, em, "new_project", vars)
			}
		}
	}
	return projID, nil
}

func (s *ProjectService) EditProject(ctx context.Context, user *auth.AuthUser, input projects.SaveProjectInput) error {
	if input.UpdateID <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Valid project update_id is required")
	}
	if err := s.ensureProjectAccess(ctx, user, input.UpdateID); err != nil {
		return err
	}
	startDt, err1 := utils.ParseDate(input.StartingDate)
	endDt, err2 := utils.ParseDate(input.EndingDate)
	if err1 != nil || err2 != nil || endDt.Before(startDt) {
		return domain.NewError(domain.ErrBadRequest, "Invalid project dates")
	}
	input.Title = strings.TrimSpace(input.Title)
	input.StartingDate = startDt.Format("2006-01-02")
	input.EndingDate = endDt.Format("2006-01-02")

	assigned := input.Users
	if len(assigned) == 0 {
		assigned = []int{user.ID}
	} else if !user.IsAdmin() {
		hasCreator := false
		for _, id := range assigned {
			if id == user.ID {
				hasCreator = true
				break
			}
		}
		if !hasCreator {
			assigned = append(assigned, user.ID)
		}
	}

	oldStatus, err := s.projects.UpdateProject(ctx, input, assigned)
	if err != nil {
		if err == domain.ErrNotFound {
			return domain.NewError(domain.ErrNotFound, "Project not found")
		}
		return err
	}

		if oldStatus != input.Status {
		statusTxt := strconv.Itoa(oldStatus)
		for _, uid := range assigned {
			if uid != user.ID {
				s.collab.CreateNotification(ctx, "project_status", input.UpdateID, user.ID, uid, statusTxt)
			}
		}
		if input.ClientID != nil && *input.ClientID > 0 && *input.ClientID != user.ID {
			s.collab.CreateNotification(ctx, "project_status", input.UpdateID, user.ID, *input.ClientID, statusTxt)
		}
		utils.NotifyAdmins(ctx, s.users, s.collab, "project_status", input.UpdateID, user.ID, statusTxt)
	}
	return nil
}

func (s *ProjectService) DeleteProject(ctx context.Context, user *auth.AuthUser, id int) error {
	if id <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Invalid project ID")
	}
	if err := s.ensureProjectAccess(ctx, user, id); err != nil {
		return err
	}
	files, err := s.projects.DeleteProjectCascade(ctx, id)
	for _, f := range files {
		sub := "projects"
		if f.Type == "task" {
			sub = "tasks"
		}
		s.storage.Delete(sub, f.FileName)
	}
	return err
}

func (s *ProjectService) GetProjectComments(ctx context.Context, user *auth.AuthUser, projectID int) ([]domain.Comment, error) {
	if projectID <= 0 {
		return nil, domain.NewError(domain.ErrBadRequest, "Invalid project ID")
	}
	if err := s.ensureProjectAccess(ctx, user, projectID); err != nil {
		return nil, err
	}
	return s.projects.ListComments(ctx, "project_comment", projectID, user.ID, user.IsAdmin())
}

func (s *ProjectService) CreateProjectComment(ctx context.Context, user *auth.AuthUser, projectID int, message string) (int, error) {
	message = strings.TrimSpace(message)
	if projectID <= 0 || message == "" {
		return 0, domain.NewError(domain.ErrBadRequest, "Project ID and message are required")
	}
	if err := s.ensureProjectAccess(ctx, user, projectID); err != nil {
		return 0, err
	}
	id, err := s.projects.CreateComment(ctx, "project_comment", user.ID, projectID, message)
	if err != nil {
		return 0, err
	}
	pUsers, _ := s.projects.ListProjectUsers(ctx, projectID)
	for _, pu := range pUsers {
		if pu.ID != user.ID {
			s.collab.CreateNotification(ctx, "project_comment", projectID, user.ID, pu.ID, message)
		}
	}
	if cid, err := s.projects.GetProjectClientID(ctx, projectID); err == nil && cid != nil && *cid != user.ID {
		s.collab.CreateNotification(ctx, "project_comment", projectID, user.ID, *cid, message)
	}
	utils.NotifyAdmins(ctx, s.users, s.collab, "project_comment", projectID, user.ID, message)
	return id, nil
}

func (s *ProjectService) GetProjectFiles(ctx context.Context, user *auth.AuthUser, projectID int) ([]domain.MediaFile, error) {
	if projectID <= 0 {
		return nil, domain.NewError(domain.ErrBadRequest, "Invalid project ID")
	}
	if err := s.ensureProjectAccess(ctx, user, projectID); err != nil {
		return nil, err
	}
	return s.projects.ListMediaFiles(ctx, "project", projectID)
}

func (s *ProjectService) UploadProjectFile(ctx context.Context, user *auth.AuthUser, projectID int, r io.Reader, filename, contentType string) (domain.MediaFile, error) {
	if projectID <= 0 {
		return domain.MediaFile{}, domain.NewError(domain.ErrBadRequest, "Invalid project ID")
	}
	if err := s.ensureProjectAccess(ctx, user, projectID); err != nil {
		return domain.MediaFile{}, err
	}
	allowed := utils.AllowedUploadFormats(ctx, s.settings)
	saved, err := s.storage.Save("projects", filename, contentType, r, allowed)
	if err != nil {
		return domain.MediaFile{}, err
	}
	fid, err := s.projects.CreateMediaFile(ctx, "project", projectID, user.ID, saved)
	if err != nil {
		return domain.MediaFile{}, err
	}
	pUsers, _ := s.projects.ListProjectUsers(ctx, projectID)
	for _, pu := range pUsers {
		if pu.ID != user.ID {
			s.collab.CreateNotification(ctx, "project_file", projectID, user.ID, pu.ID, saved.FileName)
		}
	}
	utils.NotifyAdmins(ctx, s.users, s.collab, "project_file", projectID, user.ID, saved.FileName)
	return domain.MediaFile{ID: fid, FileName: saved.FileName}, nil
}

func (s *ProjectService) DeleteProjectFile(ctx context.Context, user *auth.AuthUser, fileID int) error {
	if fileID <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Invalid file ID")
	}
	if !user.IsAdmin() && !s.settings.HasPermission(ctx, user.GroupID, "project_edit") {
		return domain.NewError(domain.ErrForbidden, "Access Denied")
	}
	fname, err := s.projects.DeleteMediaFile(ctx, fileID, "project")
	s.storage.Delete("projects", fname)
	return err
}