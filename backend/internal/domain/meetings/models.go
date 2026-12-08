package meetings

import "time"

type Meeting struct {
	ID                  int       `json:"id"`
	CreatedBy           int       `json:"created_by"`
	CreatedUser         string    `json:"created_user"`
	Title               string    `json:"title"`
	Duration            int       `json:"duration"`
	Users               []int     `json:"users"`
	Status              int       `json:"status"`
	StatusLabel         string    `json:"status_label"`
	RoomName            string    `json:"room_name"`
	StartingDateAndTime time.Time `json:"starting_date_and_time"`
	Created             time.Time `json:"created"`
	CanStart            bool      `json:"can_start,omitempty"`
}

type SaveMeetingInput struct {
	UpdateID              int    `json:"update_id"`
	Title                 string `json:"title"`
	StartingDateAndTime   string `json:"starting_date_and_time"`
	Duration              int    `json:"duration"`
	Users                 []int  `json:"users"`
	Status                int    `json:"status"`
	SendEmailNotification bool   `json:"send_email_notification"`
}