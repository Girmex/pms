package meetings

import (
	"context"
	"regexp"
	"strconv"
	"strings"

	"pms-backend/internal/domain"
	"pms-backend/internal/domain/auth"
	"pms-backend/internal/domain/meetings"
	"pms-backend/internal/ports"
	"pms-backend/internal/shared/utils"
)

var safeRoomTitleRe = regexp.MustCompile(`[^A-Za-z0-9 ]+`)

type MeetingService struct {
	repo        ports.MeetingRepository
	users       ports.UserRepository
	collab      ports.CollaborationRepository
	email       ports.EmailService
	frontendURL string
}

func NewMeetingService(repo ports.MeetingRepository, users ports.UserRepository, collab ports.CollaborationRepository, email ports.EmailService, frontendURL string) *MeetingService {
	return &MeetingService{repo: repo, users: users, collab: collab, email: email, frontendURL: frontendURL}
}

func (s *MeetingService) GetMeetings(ctx context.Context, user *auth.AuthUser, search string) ([]meetings.Meeting, error) {
	return s.repo.ListMeetings(ctx, user, search)
}

func (s *MeetingService) GetMeetingsPaged(ctx context.Context, user *auth.AuthUser, statusFilter, fromDate, toDate, search string, pq domain.PageQuery) ([]meetings.Meeting, int, error) {
	return s.repo.ListMeetingsPaged(ctx, user, statusFilter, fromDate, toDate, search, pq)
}

func (s *MeetingService) GetMeetingByID(ctx context.Context, user *auth.AuthUser, id int) (*meetings.Meeting, error) {
	if id <= 0 {
		return nil, domain.NewError(domain.ErrBadRequest, "Invalid meeting ID")
	}
	m, err := s.repo.GetMeetingByID(ctx, id)
	if err != nil {
		return nil, domain.NewError(domain.ErrNotFound, "Meeting not found")
	}
	if (user.IsAdmin() || m.CreatedBy == user.ID) && m.Status == 0 {
		m.Status = 1
		_ = s.repo.UpdateMeetingStatus(ctx, id, 1)
	}
	m.CanStart = user.IsAdmin() || m.CreatedBy == user.ID
	s.collab.MarkNotificationsRead(ctx, user.ID, "new_meeting", id)
	return m, nil
}

func (s *MeetingService) CreateMeeting(ctx context.Context, user *auth.AuthUser, input meetings.SaveMeetingInput) (int, error) {
	title := strings.TrimSpace(safeRoomTitleRe.ReplaceAllString(input.Title, ""))
	if title == "" || input.StartingDateAndTime == "" || input.Duration <= 0 {
		return 0, domain.NewError(domain.ErrBadRequest, "Title, starting time, and duration are required")
	}
	startDt, err := utils.ParseDateTime(input.StartingDateAndTime)
	if err != nil {
		return 0, domain.NewError(domain.ErrBadRequest, "Invalid starting date/time")
	}
	users := input.Users
	if len(users) == 0 {
		users = []int{user.ID}
	}
	id, err := s.repo.CreateMeeting(ctx, user.ID, title, startDt, input.Duration, utils.JoinInts(users))
	if err != nil {
		return 0, err
	}
	for _, uid := range users {
		if uid != user.ID {
			s.collab.CreateNotification(ctx, "new_meeting", id, user.ID, uid, title)
		}
		if input.SendEmailNotification {
			if em, err := s.users.GetUserEmail(ctx, uid); err == nil {
				_ = s.email.SendTemplate(ctx, em, "new_meeting", map[string]string{
					"{MEETING_TITLE}":          title,
					"{meeting_TITLE}":          title,
					"{STARTING_DATE_AND_TIME}": startDt.Format("2006-01-02 15:04"),
					"{DURATION}":               strconv.Itoa(input.Duration),
					"{MEETING_URL}":            strings.TrimRight(s.frontendURL, "/") + "/portal/meetings/" + strconv.Itoa(id),
				})
			}
		}
	}
	return id, nil
}

func (s *MeetingService) EditMeeting(ctx context.Context, input meetings.SaveMeetingInput) error {
	if input.UpdateID <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Valid update_id is required")
	}
	title := strings.TrimSpace(safeRoomTitleRe.ReplaceAllString(input.Title, ""))
	startDt, err := utils.ParseDateTime(input.StartingDateAndTime)
	if err != nil || title == "" {
		return domain.NewError(domain.ErrBadRequest, "Valid title and starting time are required")
	}
	return s.repo.UpdateMeeting(ctx, input.UpdateID, title, startDt, input.Duration, utils.JoinInts(input.Users), input.Status)
}

func (s *MeetingService) EndMeeting(ctx context.Context, user *auth.AuthUser, id int) error {
	m, err := s.repo.GetMeetingByID(ctx, id)
	if err != nil {
		return domain.NewError(domain.ErrNotFound, "Meeting not found")
	}
	if !user.IsAdmin() && m.CreatedBy != user.ID {
		return domain.NewError(domain.ErrForbidden, "Access Denied")
	}
	return s.repo.UpdateMeetingStatus(ctx, id, 2)
}

func (s *MeetingService) DeleteMeeting(ctx context.Context, id int) error {
	if id <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Invalid meeting ID")
	}
	s.collab.DeleteNotificationsByType(ctx, []string{"new_meeting"}, id)
	return s.repo.DeleteMeeting(ctx, id)
}