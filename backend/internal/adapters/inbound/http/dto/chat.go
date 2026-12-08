package dto

import (
	"time"

	"pms-backend/internal/domain"
)

type SendChatMessageRequest struct {
	ToID           int    `json:"to_id" validate:"required_without=OppositeUserID"`
	OppositeUserID int    `json:"opposite_user_id" validate:"required_without=ToID"`
	Message        string `json:"message" validate:"required"`
}

func (r SendChatMessageRequest) ResolveToID() int {
	if r.ToID > 0 {
		return r.ToID
	}
	return r.OppositeUserID
}

type ChatPeerRequest struct {
	OppositeUserID int `json:"opposite_user_id"`
	UserID         int `json:"user_id"`
}

func (r ChatPeerRequest) ResolveOppositeUserID() int {
	if r.OppositeUserID > 0 {
		return r.OppositeUserID
	}
	return r.UserID
}

type ChatUserResponse struct {
	ID          int    `json:"id"`
	Email       string `json:"email"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	FullName    string `json:"full_name"`
	ShortName   string `json:"short_name"`
	Profile     string `json:"profile"`
	GroupID     int    `json:"group_id"`
	Role        string `json:"role"`
	UnreadCount int    `json:"unread_count"`
}

func FromChatUsers(src []domain.ChatUser) []ChatUserResponse {
	out := make([]ChatUserResponse, len(src))
	for i, u := range src {
		out[i] = ChatUserResponse{
			ID: u.ID, Email: u.Email, FirstName: u.FirstName, LastName: u.LastName,
			FullName: u.FullName, ShortName: u.ShortName, Profile: u.Profile,
			GroupID: u.GroupID, Role: u.Role, UnreadCount: u.UnreadCount,
		}
	}
	return out
}

type ChatMessageResponse struct {
	ID       int       `json:"id"`
	FromID   int       `json:"from_id"`
	ToID     int       `json:"to_id"`
	Text     string    `json:"text"`
	Message  string    `json:"message"`
	IsRead   int       `json:"is_read"`
	Position string    `json:"position"`
	Created  time.Time `json:"created"`
}

func FromChatMessages(src []domain.ChatMessage) []ChatMessageResponse {
	out := make([]ChatMessageResponse, len(src))
	for i, m := range src {
		out[i] = ChatMessageResponse{
			ID: m.ID, FromID: m.FromID, ToID: m.ToID, Text: m.Text,
			Message: m.Message, IsRead: m.IsRead, Position: m.Position, Created: m.Created,
		}
	}
	return out
}
