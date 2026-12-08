package gantt_calendar

import (
	"context"
	"strconv"
	"strings"

	"pms-backend/internal/domain"
	"pms-backend/internal/domain/auth"
	"pms-backend/internal/domain/gantt_calendar"
	"pms-backend/internal/ports"
	"pms-backend/internal/shared/utils"
)

type GanttCalendarService struct {
	projects ports.ProjectRepository
	tasks    ports.TaskRepository
}

func NewGanttCalendarService(projects ports.ProjectRepository, tasks ports.TaskRepository) *GanttCalendarService {
	return &GanttCalendarService{projects: projects, tasks: tasks}
}

func (s *GanttCalendarService) GetGanttData(ctx context.Context, user *auth.AuthUser, projectID, status, userFilter, clientFilter int) ([]gantt_calendar.GanttItem, error) {
	pItems, err := s.projects.ListProjectsForGantt(ctx, user, projectID, status, userFilter, clientFilter)
	if err != nil {
		return nil, err
	}
	var projIDs []int
	for _, p := range pItems {
		projIDs = append(projIDs, p.RawID)
	}
	tItems, _ := s.tasks.ListTasksForGantt(ctx, projIDs)
	out := make([]gantt_calendar.GanttItem, 0, len(pItems)+len(tItems))
	out = append(out, pItems...)
	out = append(out, tItems...)
	return out, nil
}

func (s *GanttCalendarService) EditGantt(ctx context.Context, user *auth.AuthUser, updateID string, isProject bool, startingDate, endingDate string) error {
	cleanID := strings.TrimPrefix(updateID, "p_")
	id, _ := strconv.Atoi(cleanID)
	if id <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Invalid update_id")
	}
	startDt, err1 := utils.ParseDate(startingDate)
	endDt, err2 := utils.ParseDate(endingDate)
	if err1 != nil || err2 != nil {
		return domain.NewError(domain.ErrBadRequest, "Invalid dates")
	}
	if isProject || strings.HasPrefix(updateID, "p_") {
		if !user.IsAdmin() {
			if user.IsClient() {
				cid, err := s.projects.GetProjectClientID(ctx, id)
				if err != nil || cid == nil || *cid != user.ID {
					return domain.NewError(domain.ErrForbidden, "Access Denied")
				}
			} else if ok, err := s.projects.IsUserInProject(ctx, id, user.ID); err != nil || !ok {
				return domain.NewError(domain.ErrForbidden, "Access Denied")
			}
		}
		return s.projects.UpdateProjectDates(ctx, id, startDt.Format("2006-01-02"), endDt.Format("2006-01-02"))
	}
	if !user.IsAdmin() {
		if user.IsClient() {
			pid, err := s.tasks.GetTaskProjectID(ctx, id)
			if err != nil {
				return domain.NewError(domain.ErrForbidden, "Access Denied")
			}
			cid, err := s.projects.GetProjectClientID(ctx, pid)
			if err != nil || cid == nil || *cid != user.ID {
				return domain.NewError(domain.ErrForbidden, "Access Denied")
			}
		} else if ok, err := s.tasks.IsUserInTask(ctx, id, user.ID); err != nil || !ok {
			return domain.NewError(domain.ErrForbidden, "Access Denied")
		}
	}
	return s.tasks.UpdateTaskDates(ctx, id, startDt.Format("2006-01-02"), endDt.Format("2006-01-02"))
}

func (s *GanttCalendarService) GetCalendarEvents(ctx context.Context, user *auth.AuthUser, projectID, status, userFilter, clientFilter int) ([]gantt_calendar.CalendarEvent, error) {
	pEvents, err := s.projects.ListProjectsForCalendar(ctx, user, projectID, status, userFilter, clientFilter)
	if err != nil {
		return nil, err
	}
	var projIDs []int
	for _, p := range pEvents {
		projIDs = append(projIDs, p.ID)
	}
	tEvents, _ := s.tasks.ListTasksForCalendar(ctx, projIDs)
	out := make([]gantt_calendar.CalendarEvent, 0, len(pEvents)+len(tEvents))
	out = append(out, pEvents...)
	out = append(out, tEvents...)
	return out, nil
}