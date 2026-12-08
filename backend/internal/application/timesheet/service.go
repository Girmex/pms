package timesheet

import (
	"context"
	"strings"
	"time"

	"pms-backend/internal/domain"
	"pms-backend/internal/domain/auth"
	"pms-backend/internal/domain/timesheet"
	"pms-backend/internal/ports"
	"pms-backend/internal/shared/utils"
)

type TimesheetService struct {
	repo ports.TimesheetRepository
}

func NewTimesheetService(repo ports.TimesheetRepository) *TimesheetService {
	return &TimesheetService{repo: repo}
}

func (s *TimesheetService) GetTimesheet(ctx context.Context, user *auth.AuthUser, userFilter, projectFilter, taskFilter int, search string) ([]timesheet.TimesheetEntry, error) {
	return s.repo.ListTimesheets(ctx, user, userFilter, projectFilter, taskFilter, search)
}

func (s *TimesheetService) GetTimesheetPaged(ctx context.Context, user *auth.AuthUser, userFilter, projectFilter, taskFilter int, fromDate, toDate, search string, pq domain.PageQuery) ([]timesheet.TimesheetEntry, int, error) {
	return s.repo.ListTimesheetsPaged(ctx, user, userFilter, projectFilter, taskFilter, fromDate, toDate, search, pq)
}

func (s *TimesheetService) CreateTimesheet(ctx context.Context, user *auth.AuthUser, input timesheet.SaveTimesheetInput) (int, error) {
	if input.ProjectID <= 0 || input.TaskID <= 0 {
		return 0, domain.NewError(domain.ErrBadRequest, "Project and task are required")
	}
	targetUser := user.ID
	if user.IsAdmin() && input.UserID > 0 {
		targetUser = input.UserID
	}
	if strings.TrimSpace(input.EndingTime) == "" {
		if _, err := s.repo.HasRunningTimer(ctx, input.TaskID, targetUser); err == nil {
			return 0, domain.NewError(domain.ErrConflict, "A timer is already running for this task")
		}
	}
	startTime := time.Now()
	if strings.TrimSpace(input.StartingTime) != "" {
		if parsed, err := utils.ParseDateTime(input.StartingTime); err == nil {
			startTime = parsed
		}
	}
	var endTime *time.Time
	if strings.TrimSpace(input.EndingTime) != "" {
		if parsed, err := utils.ParseDateTime(input.EndingTime); err == nil {
			endTime = &parsed
		}
	}
	return s.repo.CreateTimesheet(ctx, input.ProjectID, input.TaskID, targetUser, input.Note, startTime, endTime)
}

func (s *TimesheetService) EditTimesheet(ctx context.Context, user *auth.AuthUser, input timesheet.SaveTimesheetInput) error {
	if input.UpdateID <= 0 || input.ProjectID <= 0 || input.TaskID <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Valid update_id, project_id, and task_id are required")
	}
	ownerID, err := s.repo.GetOwnerID(ctx, input.UpdateID)
	if err != nil {
		return domain.NewError(domain.ErrNotFound, "Timesheet entry not found")
	}
	if !user.IsAdmin() && ownerID != user.ID {
		return domain.NewError(domain.ErrForbidden, "Access Denied")
	}
	targetUser := ownerID
	if user.IsAdmin() && input.UserID > 0 {
		targetUser = input.UserID
	}
	var startPtr, endPtr *time.Time
	if strings.TrimSpace(input.StartingTime) != "" {
		if parsed, err := utils.ParseDateTime(input.StartingTime); err == nil {
			startPtr = &parsed
		}
	}
	if strings.TrimSpace(input.EndingTime) != "" {
		if parsed, err := utils.ParseDateTime(input.EndingTime); err == nil {
			endPtr = &parsed
		}
	}
	return s.repo.UpdateTimesheet(ctx, input.UpdateID, input.ProjectID, input.TaskID, targetUser, input.Note, startPtr, endPtr)
}

func (s *TimesheetService) StopTimer(ctx context.Context, user *auth.AuthUser, id, taskID int, note string) error {
	return s.repo.StopTimer(ctx, id, taskID, user.ID, user.IsAdmin(), note)
}

func (s *TimesheetService) DeleteTimesheet(ctx context.Context, user *auth.AuthUser, id int) error {
	if id <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Invalid timesheet ID")
	}
	return s.repo.DeleteTimesheet(ctx, id, user.ID, user.IsAdmin())
}