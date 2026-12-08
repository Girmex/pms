package attendance

import "time"

type AttendanceRecord struct {
	ID        int        `json:"id"`
	UserID    int        `json:"user_id"`
	UserName  string     `json:"user_name"`
	Note      string     `json:"note"`
	CheckIn   time.Time  `json:"check_in"`
	CheckOut  *time.Time `json:"check_out"`
	TotalTime string     `json:"total_time"`
	Created   time.Time  `json:"created"`
}

type SaveAttendanceInput struct {
	UpdateID int    `json:"update_id"`
	UserID   int    `json:"user_id"`
	CheckIn  string `json:"check_in"`
	CheckOut string `json:"check_out"`
	Note     string `json:"note"`
}