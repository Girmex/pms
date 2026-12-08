package dto

import (
	"time"

	"pms-backend/internal/domain"
)

type SaveMeetingRequest struct {
	UpdateID              int    `json:"update_id"`
	Title                 string `json:"title" validate:"required"`
	StartingDateAndTime   string `json:"starting_date_and_time" validate:"required"`
	Duration              int    `json:"duration" validate:"gt=0"`
	Users                 []int  `json:"users"`
	Status                int    `json:"status" validate:"gte=0"`
	SendEmailNotification bool   `json:"send_email_notification"`
}

func (r SaveMeetingRequest) ToDomainInput() domain.SaveMeetingInput {
	return domain.SaveMeetingInput{
		UpdateID:              r.UpdateID,
		Title:                 r.Title,
		StartingDateAndTime:   r.StartingDateAndTime,
		Duration:              r.Duration,
		Users:                 r.Users,
		Status:                r.Status,
		SendEmailNotification: r.SendEmailNotification,
	}
}

type MeetingResponse struct {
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

func FromMeeting(m domain.Meeting) MeetingResponse {
	return MeetingResponse{
		ID: m.ID, CreatedBy: m.CreatedBy, CreatedUser: m.CreatedUser, Title: m.Title,
		Duration: m.Duration, Users: m.Users, Status: m.Status, StatusLabel: m.StatusLabel,
		RoomName: m.RoomName, StartingDateAndTime: m.StartingDateAndTime,
		Created: m.Created, CanStart: m.CanStart,
	}
}

func FromMeetings(src []domain.Meeting) []MeetingResponse {
	out := make([]MeetingResponse, len(src))
	for i, m := range src {
		out[i] = FromMeeting(m)
	}
	return out
}
