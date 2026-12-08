package collaboration

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"pms-backend/internal/domain"
	"pms-backend/internal/domain/auth"
	"pms-backend/internal/domain/collaboration"
	"pms-backend/internal/ports"
	"pms-backend/internal/shared/utils"
)

type CollaborationService struct {
	repo  ports.CollaborationRepository
	chat  ports.ChatRepository
	users ports.UserRepository
	email ports.EmailService
}

func NewCollaborationService(repo ports.CollaborationRepository, chat ports.ChatRepository, users ports.UserRepository, email ports.EmailService) *CollaborationService {
	return &CollaborationService{repo: repo, chat: chat, users: users, email: email}
}

func (s *CollaborationService) GetTodos(ctx context.Context, user *auth.AuthUser, filter string) ([]collaboration.TodoItem, error) {
	return s.repo.ListTodos(ctx, user.ID, filter, time.Now().Format("2006-01-02"))
}

func (s *CollaborationService) GetTodosPaged(ctx context.Context, user *auth.AuthUser, filter, search string, pq domain.PageQuery) ([]collaboration.TodoItem, int, error) {
	return s.repo.ListTodosPaged(ctx, user.ID, filter, time.Now().Format("2006-01-02"), search, pq)
}

func (s *CollaborationService) CreateTodo(ctx context.Context, user *auth.AuthUser, todo, dueDate string) (int, error) {
	todo = strings.TrimSpace(todo)
	if todo == "" || dueDate == "" {
		return 0, domain.NewError(domain.ErrBadRequest, "Todo text and due date are required")
	}
	dt, err := utils.ParseDate(dueDate)
	if err != nil {
		return 0, domain.NewError(domain.ErrBadRequest, "Invalid due date")
	}
	return s.repo.CreateTodo(ctx, user.ID, todo, dt.Format("2006-01-02"))
}

func (s *CollaborationService) EditTodo(ctx context.Context, user *auth.AuthUser, id int, todo, dueDate string) error {
	todo = strings.TrimSpace(todo)
	if id <= 0 || todo == "" {
		return domain.NewError(domain.ErrBadRequest, "Valid update_id and todo are required")
	}
	dt, err := utils.ParseDate(dueDate)
	if err != nil {
		return domain.NewError(domain.ErrBadRequest, "Invalid due date")
	}
	return s.repo.UpdateTodo(ctx, id, user.ID, todo, dt.Format("2006-01-02"))
}

func (s *CollaborationService) UpdateTodoStatus(ctx context.Context, user *auth.AuthUser, id, status int) error {
	if id <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Valid todo id is required")
	}
	return s.repo.UpdateTodoStatus(ctx, id, user.ID, status)
}

func (s *CollaborationService) DeleteTodo(ctx context.Context, user *auth.AuthUser, id int) error {
	return s.repo.DeleteTodo(ctx, id, user.ID)
}

func (s *CollaborationService) GetNotes(ctx context.Context, user *auth.AuthUser) ([]collaboration.Note, error) {
	return s.repo.ListNotes(ctx, user.ID)
}

func (s *CollaborationService) GetNotesPaged(ctx context.Context, user *auth.AuthUser, search string, pq domain.PageQuery) ([]collaboration.Note, int, error) {
	return s.repo.ListNotesPaged(ctx, user.ID, search, pq)
}

func (s *CollaborationService) CreateNote(ctx context.Context, user *auth.AuthUser, description string) (int, error) {
	description = strings.TrimSpace(description)
	if description == "" {
		return 0, domain.NewError(domain.ErrBadRequest, "Note description is required")
	}
	return s.repo.CreateNote(ctx, user.ID, description)
}

func (s *CollaborationService) EditNote(ctx context.Context, user *auth.AuthUser, id int, description string) error {
	description = strings.TrimSpace(description)
	if id <= 0 || description == "" {
		return domain.NewError(domain.ErrBadRequest, "Valid update_id and description are required")
	}
	return s.repo.UpdateNote(ctx, id, user.ID, description)
}

func (s *CollaborationService) DeleteNote(ctx context.Context, user *auth.AuthUser, id int) error {
	return s.repo.DeleteNote(ctx, id, user.ID)
}

func (s *CollaborationService) GetNotifications(ctx context.Context, user *auth.AuthUser) ([]collaboration.Notification, error) {
	return s.repo.ListNotifications(ctx, user.ID, false, 0)
}

func (s *CollaborationService) GetNotificationsPaged(ctx context.Context, user *auth.AuthUser, readFilter, notifType, search string, pq domain.PageQuery) ([]collaboration.Notification, int, error) {
	return s.repo.ListNotificationsPaged(ctx, user.ID, readFilter, notifType, search, pq)
}

func (s *CollaborationService) GetLiveNotifications(ctx context.Context, user *auth.AuthUser) ([]collaboration.Notification, int, error) {
	notifs, err := s.repo.ListNotifications(ctx, user.ID, true, 10)
	if err != nil {
		notifs = []collaboration.Notification{}
	}
	unreadChat, _ := s.chat.CountUnreadMessages(ctx, user.ID)
	return notifs, unreadChat, nil
}

func (s *CollaborationService) MarkAllNotificationsRead(ctx context.Context, user *auth.AuthUser) error {
	return s.repo.MarkAllNotificationsRead(ctx, user.ID)
}

func (s *CollaborationService) DeleteNotification(ctx context.Context, user *auth.AuthUser, id int) error {
	return s.repo.DeleteNotification(ctx, id, user.ID)
}

func (s *CollaborationService) GetBroadcasts(ctx context.Context, fromDate, toDate, search string) ([]collaboration.Broadcast, error) {
	return s.repo.ListBroadcasts(ctx, fromDate, toDate, search)
}

func (s *CollaborationService) GetBroadcastsPaged(ctx context.Context, fromDate, toDate, search string, pq domain.PageQuery) ([]collaboration.Broadcast, int, error) {
	return s.repo.ListBroadcastsPaged(ctx, fromDate, toDate, search, pq)
}

func (s *CollaborationService) CreateBroadcast(ctx context.Context, user *auth.AuthUser, toUser []string, subject, message string) (int, int, error) {
	subject = strings.TrimSpace(subject)
	if len(toUser) == 0 || subject == "" || strings.TrimSpace(message) == "" {
		return 0, 0, domain.NewError(domain.ErrBadRequest, "Recipients, subject, and message are required")
	}
	emailSet := map[string]bool{}
	for _, target := range toUser {
		var emails []string
		switch target {
		case "all":
			emails, _ = s.users.GetAllActiveEmails(ctx)
		case "admins":
			emails, _ = s.users.GetEmailsByGroup(ctx, 1)
		case "team_members":
			emails, _ = s.users.GetEmailsByGroup(ctx, 2)
		case "clients":
			emails, _ = s.users.GetEmailsByGroup(ctx, 3)
		default:
			if strings.Contains(target, "@") {
				emails = []string{strings.TrimSpace(target)}
			}
		}
		for _, em := range emails {
			emailSet[em] = true
		}
	}
	for em := range emailSet {
		_ = s.email.SendHTML(ctx, em, subject, message)
	}
	toWhomJSON, _ := json.Marshal(toUser)
	id, err := s.repo.CreateBroadcast(ctx, user.ID, string(toWhomJSON), subject, message)
	return id, len(emailSet), err
}

func (s *CollaborationService) DeleteBroadcast(ctx context.Context, id int) error {
	return s.repo.DeleteBroadcast(ctx, id)
}