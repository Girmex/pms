package tasks

import (
	"context"
	"io"
	"strconv"
	"strings"
	"time"

	"pms-backend/internal/domain"
	"pms-backend/internal/domain/auth"
	"pms-backend/internal/domain/tasks"
	"pms-backend/internal/ports"
	"pms-backend/internal/shared/utils"
)

type TaskService struct {
	tasks       ports.TaskRepository
	projects    ports.ProjectRepository
	timesheet   ports.TimesheetRepository
	users       ports.UserRepository
	collab      ports.CollaborationRepository
	settings    ports.SettingsRepository
	email       ports.EmailService
	storage     ports.FileStorage
	frontendURL string
}

func NewTaskService(
	tasks ports.TaskRepository,
	projects ports.ProjectRepository,
	timesheet ports.TimesheetRepository,
	users ports.UserRepository,
	collab ports.CollaborationRepository,
	settings ports.SettingsRepository,
	email ports.EmailService,
	storage ports.FileStorage,
	frontendURL string,
) *TaskService {
	return &TaskService{
		tasks: tasks, projects: projects, timesheet: timesheet, users: users, collab: collab,
		settings: settings, email: email, storage: storage, frontendURL: frontendURL,
	}
}

func (s *TaskService) ensureTaskAccess(ctx context.Context, user *auth.AuthUser, taskID int) error {
	if user.IsAdmin() {
		return nil
	}
	if user.IsClient() {
		pid, err := s.tasks.GetTaskProjectID(ctx, taskID)
		if err != nil {
			return domain.NewError(domain.ErrNotFound, "Task not found")
		}
		cid, err := s.projects.GetProjectClientID(ctx, pid)
		if err != nil || cid == nil || *cid != user.ID {
			return domain.NewError(domain.ErrForbidden, "Access Denied")
		}
		return nil
	}
	ok, err := s.tasks.IsUserInTask(ctx, taskID, user.ID)
	if err != nil || !ok {
		return domain.NewError(domain.ErrForbidden, "Access Denied")
	}
	return nil
}

func (s *TaskService) GetTasks(ctx context.Context, user *auth.AuthUser, filter tasks.TaskFilter) ([]tasks.Task, error) {
	return s.tasks.ListTasks(ctx, user, filter)
}

func (s *TaskService) GetTasksPaged(ctx context.Context, user *auth.AuthUser, filter tasks.TaskFilter, pq domain.PageQuery) ([]tasks.Task, int, error) {
	return s.tasks.ListTasksPaged(ctx, user, filter, pq)
}

func (s *TaskService) GetTaskByID(ctx context.Context, user *auth.AuthUser, id int) (*tasks.Task, error) {
	if id <= 0 {
		return nil, domain.NewError(domain.ErrBadRequest, "Invalid task ID")
	}
	t, err := s.tasks.GetTaskByID(ctx, id, user.ID)
	if err != nil {
		return nil, domain.NewError(domain.ErrNotFound, "Task not found")
	}
	if err := s.ensureTaskAccess(ctx, user, id); err != nil {
		return nil, err
	}
	for _, nt := range []string{"new_task", "task_status", "task_file", "task_comment"} {
		s.collab.MarkNotificationsRead(ctx, user.ID, nt, id)
	}
	return t, nil
}

func (s *TaskService) GetMeta(ctx context.Context) ([]tasks.StatusOption, []tasks.StatusOption, error) {
	st, err := s.tasks.ListTaskStatuses(ctx)
	if err != nil {
		return nil, nil, err
	}
	pr, err := s.tasks.ListPriorities(ctx)
	return st, pr, err
}

func (s *TaskService) CreateTask(ctx context.Context, user *auth.AuthUser, input tasks.SaveTaskInput) (int, error) {
	input.Title = strings.TrimSpace(input.Title)
	if input.ProjectID <= 0 || input.Title == "" || input.DueDate == "" {
		return 0, domain.NewError(domain.ErrBadRequest, "Project, title, and due date are required")
	}
	if !user.IsAdmin() {
		if user.IsClient() {
			cid, err := s.projects.GetProjectClientID(ctx, input.ProjectID)
			if err != nil || cid == nil || *cid != user.ID {
				return 0, domain.NewError(domain.ErrForbidden, "Access Denied")
			}
		} else {
			ok, err := s.projects.IsUserInProject(ctx, input.ProjectID, user.ID)
			if err != nil || !ok {
				return 0, domain.NewError(domain.ErrForbidden, "Access Denied")
			}
		}
	}
	dueDt, err := utils.ParseDate(input.DueDate)
	if err != nil {
		return 0, domain.NewError(domain.ErrBadRequest, "Invalid due date")
	}
	startDt := dueDt
	if input.StartingDate != "" {
		if parsed, err := utils.ParseDate(input.StartingDate); err == nil {
			startDt = parsed
		}
	}
	if input.Priority <= 0 {
		input.Priority = 2
	}
	if input.Status <= 0 {
		input.Status = 1
	}
	input.StartingDate = startDt.Format("2006-01-02")
	input.DueDate = dueDt.Format("2006-01-02")

	assigned := input.Users
	if len(assigned) == 0 {
		assigned = []int{user.ID}
	}
	taskID, err := s.tasks.CreateTask(ctx, user.ID, input, assigned)
	if err != nil {
		return 0, err
	}

	for _, uid := range assigned {
		if uid != user.ID {
			s.collab.CreateNotification(ctx, "new_task", taskID, user.ID, uid, input.Title)
		}
	}
	if cid, err := s.projects.GetProjectClientID(ctx, input.ProjectID); err == nil && cid != nil && *cid != user.ID {
		s.collab.CreateNotification(ctx, "new_task", taskID, user.ID, *cid, input.Title)
	}
	utils.NotifyAdmins(ctx, s.users, s.collab, "new_task", taskID, user.ID, input.Title)

	if input.SendEmailNotification {
		taskURL := strings.TrimRight(s.frontendURL, "/") + "/portal/tasks?project=" + strconv.Itoa(input.ProjectID)
		vars := map[string]string{
			"{TASK_TITLE}":       input.Title,
			"{TASK_DESCRIPTION}": input.Description,
			"{STARTING_DATE}":    input.StartingDate,
			"{DUE_DATE}":         input.DueDate,
			"{TASK_URL}":         taskURL,
		}
		for _, uid := range assigned {
			if em, err := s.users.GetUserEmail(ctx, uid); err == nil {
				_ = s.email.SendTemplate(ctx, em, "new_task", vars)
			}
		}
	}
	return taskID, nil
}

func (s *TaskService) EditTask(ctx context.Context, user *auth.AuthUser, input tasks.SaveTaskInput) error {
	if input.UpdateID <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Valid task update_id is required")
	}
	if err := s.ensureTaskAccess(ctx, user, input.UpdateID); err != nil {
		return err
	}
	dueDt, err := utils.ParseDate(input.DueDate)
	if err != nil {
		return domain.NewError(domain.ErrBadRequest, "Invalid due date")
	}
	startDt := dueDt
	if input.StartingDate != "" {
		if parsed, err := utils.ParseDate(input.StartingDate); err == nil {
			startDt = parsed
		}
	}
	input.Title = strings.TrimSpace(input.Title)
	input.StartingDate = startDt.Format("2006-01-02")
	input.DueDate = dueDt.Format("2006-01-02")

	assigned := input.Users
	if len(assigned) == 0 {
		assigned = []int{user.ID}
	}
	oldStatus, _, err := s.tasks.UpdateTask(ctx, input, assigned)
	if err != nil {
		if err == domain.ErrNotFound {
			return domain.NewError(domain.ErrNotFound, "Task not found")
		}
		return err
	}
	if oldStatus != input.Status {
		statusTxt := strconv.Itoa(oldStatus)
		for _, uid := range assigned {
			if uid != user.ID {
				s.collab.CreateNotification(ctx, "task_status", input.UpdateID, user.ID, uid, statusTxt)
			}
		}
		utils.NotifyAdmins(ctx, s.users, s.collab, "task_status", input.UpdateID, user.ID, statusTxt)
	}
	return nil
}

func (s *TaskService) UpdateTaskStatus(ctx context.Context, user *auth.AuthUser, taskID, newStatus int) error {
	if !user.IsAdmin() && !s.settings.HasPermission(ctx, user.GroupID, "task_status") {
		return domain.NewError(domain.ErrForbidden, "Access Denied")
	}
	if taskID <= 0 || newStatus <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Valid task id and status are required")
	}
	if err := s.ensureTaskAccess(ctx, user, taskID); err != nil {
		return err
	}
	oldStatus, projID, err := s.tasks.UpdateTaskStatus(ctx, taskID, newStatus)
	if err != nil {
		if err == domain.ErrNotFound {
			return domain.NewError(domain.ErrNotFound, "Task not found")
		}
		return err
	}

	if !user.IsClient() {
		runningID, runErr := s.timesheet.HasRunningTimer(ctx, taskID, user.ID)
		if newStatus == 2 && runErr != nil {
			_, _ = s.timesheet.CreateTimesheet(ctx, projID, taskID, user.ID, "", time.Now(), nil)
		} else if newStatus != 2 && runErr == nil && runningID > 0 {
			_ = s.timesheet.StopTimer(ctx, runningID, taskID, user.ID, user.IsAdmin(), "")
		}
	}

	if oldStatus != newStatus {
		statusTxt := strconv.Itoa(oldStatus)
		tUsers, _ := s.tasks.ListTaskUsers(ctx, taskID)
		for _, tu := range tUsers {
			if tu.ID != user.ID {
				s.collab.CreateNotification(ctx, "task_status", taskID, user.ID, tu.ID, statusTxt)
			}
		}
		if cid, err := s.projects.GetProjectClientID(ctx, projID); err == nil && cid != nil && *cid != user.ID {
			s.collab.CreateNotification(ctx, "task_status", taskID, user.ID, *cid, statusTxt)
		}
		utils.NotifyAdmins(ctx, s.users, s.collab, "task_status", taskID, user.ID, statusTxt)
	}
	return nil
}

func (s *TaskService) DeleteTask(ctx context.Context, user *auth.AuthUser, id int) error {
	if id <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Invalid task ID")
	}
	if err := s.ensureTaskAccess(ctx, user, id); err != nil {
		return err
	}
	files, err := s.tasks.DeleteTaskCascade(ctx, id)
	for _, fn := range files {
		s.storage.Delete("tasks", fn)
	}
	return err
}

func (s *TaskService) GetTaskComments(ctx context.Context, user *auth.AuthUser, taskID int) ([]domain.Comment, error) {
	if taskID <= 0 {
		return nil, domain.NewError(domain.ErrBadRequest, "Invalid task ID")
	}
	if err := s.ensureTaskAccess(ctx, user, taskID); err != nil {
		return nil, err
	}
	return s.projects.ListComments(ctx, "task_comment", taskID, user.ID, user.IsAdmin())
}

func (s *TaskService) CreateTaskComment(ctx context.Context, user *auth.AuthUser, taskID int, message string) (int, error) {
	message = strings.TrimSpace(message)
	if taskID <= 0 || message == "" {
		return 0, domain.NewError(domain.ErrBadRequest, "Task ID and message are required")
	}
	if err := s.ensureTaskAccess(ctx, user, taskID); err != nil {
		return 0, err
	}
	cid, err := s.projects.CreateComment(ctx, "task_comment", user.ID, taskID, message)
	if err != nil {
		return 0, err
	}
	tUsers, _ := s.tasks.ListTaskUsers(ctx, taskID)
	for _, tu := range tUsers {
		if tu.ID != user.ID {
			s.collab.CreateNotification(ctx, "task_comment", taskID, user.ID, tu.ID, message)
		}
	}
	utils.NotifyAdmins(ctx, s.users, s.collab, "task_comment", taskID, user.ID, message)
	return cid, nil
}

func (s *TaskService) DeleteComment(ctx context.Context, user *auth.AuthUser, commentID int) error {
	if commentID <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Invalid comment ID")
	}
	return s.projects.DeleteComment(ctx, commentID, user.ID, user.IsAdmin())
}

func (s *TaskService) GetTaskFiles(ctx context.Context, user *auth.AuthUser, taskID int) ([]domain.MediaFile, error) {
	if taskID <= 0 {
		return nil, domain.NewError(domain.ErrBadRequest, "Invalid task ID")
	}
	if err := s.ensureTaskAccess(ctx, user, taskID); err != nil {
		return nil, err
	}
	return s.projects.ListMediaFiles(ctx, "task", taskID)
}

func (s *TaskService) UploadTaskFile(ctx context.Context, user *auth.AuthUser, taskID int, r io.Reader, filename, contentType string) (domain.MediaFile, error) {
	if taskID <= 0 {
		return domain.MediaFile{}, domain.NewError(domain.ErrBadRequest, "Invalid task ID")
	}
	if err := s.ensureTaskAccess(ctx, user, taskID); err != nil {
		return domain.MediaFile{}, err
	}
	allowed := utils.AllowedUploadFormats(ctx, s.settings)
	saved, err := s.storage.Save("tasks", filename, contentType, r, allowed)
	if err != nil {
		return domain.MediaFile{}, err
	}
	fid, err := s.projects.CreateMediaFile(ctx, "task", taskID, user.ID, saved)
	if err != nil {
		return domain.MediaFile{}, err
	}
	tUsers, _ := s.tasks.ListTaskUsers(ctx, taskID)
	for _, tu := range tUsers {
		if tu.ID != user.ID {
			s.collab.CreateNotification(ctx, "task_file", taskID, user.ID, tu.ID, saved.FileName)
		}
	}
	utils.NotifyAdmins(ctx, s.users, s.collab, "task_file", taskID, user.ID, saved.FileName)
	return domain.MediaFile{ID: fid, FileName: saved.FileName}, nil
}

func (s *TaskService) DeleteTaskFile(ctx context.Context, user *auth.AuthUser, fileID int) error {
	if fileID <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Invalid file ID")
	}
	if !user.IsAdmin() && !s.settings.HasPermission(ctx, user.GroupID, "task_edit") {
		return domain.NewError(domain.ErrForbidden, "Access Denied")
	}
	fname, err := s.projects.DeleteMediaFile(ctx, fileID, "task")
	s.storage.Delete("tasks", fname)
	return err
}