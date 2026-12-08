package dto

import (
	"time"

	"pms-backend/internal/domain"
)

type ToggleAttendanceResponse struct {
	Action string `json:"action"`
	ID     int    `json:"id"`
}

type SaveAttendanceRequest struct {
	UpdateID int    `json:"update_id"`
	UserID   int    `json:"user_id"`
	CheckIn  string `json:"check_in"`
	CheckOut string `json:"check_out"`
	Note     string `json:"note"`
}

func (r SaveAttendanceRequest) ToDomainInput() domain.SaveAttendanceInput {
	return domain.SaveAttendanceInput{
		UpdateID: r.UpdateID,
		UserID:   r.UserID,
		CheckIn:  r.CheckIn,
		CheckOut: r.CheckOut,
		Note:     r.Note,
	}
}

type AttendanceResponse struct {
	ID        int        `json:"id"`
	UserID    int        `json:"user_id"`
	UserName  string     `json:"user_name"`
	Note      string     `json:"note"`
	CheckIn   time.Time  `json:"check_in"`
	CheckOut  *time.Time `json:"check_out"`
	TotalTime string     `json:"total_time"`
	Created   time.Time  `json:"created"`
}

func FromAttendanceRecords(src []domain.AttendanceRecord) []AttendanceResponse {
	out := make([]AttendanceResponse, len(src))
	for i, a := range src {
		out[i] = AttendanceResponse{
			ID: a.ID, UserID: a.UserID, UserName: a.UserName, Note: a.Note,
			CheckIn: a.CheckIn, CheckOut: a.CheckOut, TotalTime: a.TotalTime, Created: a.Created,
		}
	}
	return out
}
