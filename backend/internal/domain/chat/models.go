package chat

import "time"

type ChatUser struct {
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

type ChatMessage struct {
	ID       int       `json:"id"`
	FromID   int       `json:"from_id"`
	ToID     int       `json:"to_id"`
	Text     string    `json:"text"`
	Message  string    `json:"message"`
	IsRead   int       `json:"is_read"`
	Position string    `json:"position"`
	Created  time.Time `json:"created"`
}