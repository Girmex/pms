package timesheet

import "time"

type TimesheetEntry struct {
	ID           int        `json:"id"`
	ProjectID    int        `json:"project_id"`
	ProjectTitle string     `json:"project_title"`
	TaskID       int        `json:"task_id"`
	TaskTitle    string     `json:"task_title"`
	UserID       int        `json:"user_id"`
	UserName     string     `json:"user_name"`
	Note         string     `json:"note"`
	StartingTime *time.Time `json:"starting_time"`
	EndingTime   *time.Time `json:"ending_time"`
	TotalTime    string     `json:"total_time"`
	IsRunning    bool       `json:"is_running"`
	Created      time.Time  `json:"created"`
}

type SaveTimesheetInput struct {
	UpdateID     int    `json:"update_id"`
	ProjectID    int    `json:"project_id"`
	TaskID       int    `json:"task_id"`
	UserID       int    `json:"user_id"`
	Note         string `json:"note"`
	StartingTime string `json:"starting_time"`
	EndingTime   string `json:"ending_time"`
}