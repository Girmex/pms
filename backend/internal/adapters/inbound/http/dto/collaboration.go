package dto

import (
	"time"

	"pms-backend/internal/domain"
)

type SaveTodoRequest struct {
	UpdateID int    `json:"update_id"`
	ID       int    `json:"id"`
	Todo     string `json:"todo" validate:"required"`
	DueDate  string `json:"due_date"`
}

func (r SaveTodoRequest) ResolveID() int {
	if r.UpdateID > 0 {
		return r.UpdateID
	}
	return r.ID
}

type UpdateTodoStatusRequest struct {
	ID     int `json:"id" validate:"required,gt=0"`
	Status int `json:"status" validate:"gte=0,lte=1"`
}

type TodoResponse struct {
	ID         int       `json:"id"`
	Todo       string    `json:"todo"`
	DueDate    string    `json:"due_date"`
	Done       int       `json:"done"`
	DaysCount  int       `json:"days_count"`
	DaysStatus string    `json:"days_status"`
	Created    time.Time `json:"created"`
}

func FromTodos(src []domain.TodoItem) []TodoResponse {
	out := make([]TodoResponse, len(src))
	for i, t := range src {
		out[i] = TodoResponse{
			ID: t.ID, Todo: t.Todo, DueDate: t.DueDate, Done: t.Done,
			DaysCount: t.DaysCount, DaysStatus: t.DaysStatus, Created: t.Created,
		}
	}
	return out
}

type SaveNoteRequest struct {
	UpdateID    int    `json:"update_id"`
	ID          int    `json:"id"`
	Description string `json:"description" validate:"required"`
}

func (r SaveNoteRequest) ResolveID() int {
	if r.UpdateID > 0 {
		return r.UpdateID
	}
	return r.ID
}

type NoteResponse struct {
	ID          int       `json:"id"`
	Description string    `json:"description"`
	Created     time.Time `json:"created"`
}

func FromNotes(src []domain.Note) []NoteResponse {
	out := make([]NoteResponse, len(src))
	for i, n := range src {
		out[i] = NoteResponse{ID: n.ID, Description: n.Description, Created: n.Created}
	}
	return out
}

type NotificationResponse struct {
	ID           int       `json:"id"`
	Notification string    `json:"notification"`
	Type         string    `json:"type"`
	TypeID       int       `json:"type_id"`
	FromID       int       `json:"from_id"`
	FromName     string    `json:"from_name"`
	Profile      string    `json:"profile,omitempty"`
	IsRead       int       `json:"is_read"`
	Created      time.Time `json:"created"`
}

func FromNotifications(src []domain.Notification) []NotificationResponse {
	out := make([]NotificationResponse, len(src))
	for i, n := range src {
		out[i] = NotificationResponse{
			ID: n.ID, Notification: n.Notification, Type: n.Type, TypeID: n.TypeID,
			FromID: n.FromID, FromName: n.FromName, Profile: n.Profile,
			IsRead: n.IsRead, Created: n.Created,
		}
	}
	return out
}

type LiveNotificationsResponse struct {
	Notifications  []NotificationResponse `json:"notifications"`
	UnreadChat     int                    `json:"unread_chat"`
	UnreadMsgCount int                    `json:"unread_msg_count"`
}

type CreateBroadcastRequest struct {
	ToUser  []string `json:"to_user" validate:"required,min=1"`
	Subject string   `json:"subject" validate:"required"`
	Message string   `json:"message" validate:"required"`
}

type CreateBroadcastResponse struct {
	ID              int `json:"id"`
	RecipientsCount int `json:"recipients_count"`
}

type BroadcastResponse struct {
	ID       int       `json:"id"`
	FromID   int       `json:"from_id"`
	FromUser string    `json:"from_user"`
	ToWhom   []string  `json:"to_whom"`
	Subject  string    `json:"subject"`
	Msg      string    `json:"msg"`
	Created  time.Time `json:"created"`
}

func FromBroadcasts(src []domain.Broadcast) []BroadcastResponse {
	out := make([]BroadcastResponse, len(src))
	for i, b := range src {
		out[i] = BroadcastResponse{
			ID: b.ID, FromID: b.FromID, FromUser: b.FromUser,
			ToWhom: b.ToWhom, Subject: b.Subject, Msg: b.Msg, Created: b.Created,
		}
	}
	return out
}
