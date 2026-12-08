package leaves

import "time"

type LeaveRequest struct {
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

type SaveLeaveInput struct {
	UpdateID     int    `json:"update_id"`
	UserID       int    `json:"user_id"`
	LeaveDays    int    `json:"leave_days"`
	StartingDate string `json:"starting_date"`
	EndingDate   string `json:"ending_date"`
	LeaveReason  string `json:"leave_reason"`
	Status       int    `json:"status"`
}