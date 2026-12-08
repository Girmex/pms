package dto

import (
	"time"

	"pms-backend/internal/domain"
)

type SaveLeaveRequest struct {
	UpdateID     int    `json:"update_id"`
	UserID       int    `json:"user_id"`
	LeaveDays    int    `json:"leave_days" validate:"gte=0"`
	StartingDate string `json:"starting_date" validate:"required"`
	EndingDate   string `json:"ending_date" validate:"required"`
	LeaveReason  string `json:"leave_reason" validate:"required"`
	Status       int    `json:"status" validate:"gte=0"`
}

func (r SaveLeaveRequest) ToDomainInput() domain.SaveLeaveInput {
	return domain.SaveLeaveInput{
		UpdateID:     r.UpdateID,
		UserID:       r.UserID,
		LeaveDays:    r.LeaveDays,
		StartingDate: r.StartingDate,
		EndingDate:   r.EndingDate,
		LeaveReason:  r.LeaveReason,
		Status:       r.Status,
	}
}

type LeaveResponse struct {
	ID           int       `json:"id"`
	LeaveReason  string    `json:"leave_reason"`
	UserID       int       `json:"user_id"`
	UserName     string    `json:"user_name"`
	LeaveDays    int       `json:"leave_days"`
	StartingDate string    `json:"starting_date"`
	EndingDate   string    `json:"ending_date"`
	Status       int       `json:"status"`
	StatusLabel  string    `json:"status_label"`
	Created      time.Time `json:"created"`
}

func FromLeaveRequests(src []domain.LeaveRequest) []LeaveResponse {
	out := make([]LeaveResponse, len(src))
	for i, l := range src {
		out[i] = LeaveResponse{
			ID: l.ID, LeaveReason: l.LeaveReason, UserID: l.UserID, UserName: l.UserName,
			LeaveDays: l.LeaveDays, StartingDate: l.StartingDate, EndingDate: l.EndingDate,
			Status: l.Status, StatusLabel: l.StatusLabel, Created: l.Created,
		}
	}
	return out
}
