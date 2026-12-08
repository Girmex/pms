package dto

import (
	"time"

	"pms-backend/internal/domain"
)

type SaveTimesheetRequest struct {
	UpdateID     int    `json:"update_id"`
	ProjectID    int    `json:"project_id" validate:"required,gt=0"`
	TaskID       int    `json:"task_id"`
	UserID       int    `json:"user_id"`
	Note         string `json:"note"`
	StartingTime string `json:"starting_time"`
	EndingTime   string `json:"ending_time"`
}

func (r SaveTimesheetRequest) ToDomainInput() domain.SaveTimesheetInput {
	return domain.SaveTimesheetInput{
		UpdateID:     r.UpdateID,
		ProjectID:    r.ProjectID,
		TaskID:       r.TaskID,
		UserID:       r.UserID,
		Note:         r.Note,
		StartingTime: r.StartingTime,
		EndingTime:   r.EndingTime,
	}
}

type StopTimerRequest struct {
	ID     int    `json:"id"`
	TaskID int    `json:"task_id"`
	Note   string `json:"note"`
}

type TimesheetResponse struct {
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

func FromTimesheetEntries(src []domain.TimesheetEntry) []TimesheetResponse {
	out := make([]TimesheetResponse, len(src))
	for i, e := range src {
		out[i] = TimesheetResponse{
			ID: e.ID, ProjectID: e.ProjectID, ProjectTitle: e.ProjectTitle,
			TaskID: e.TaskID, TaskTitle: e.TaskTitle, UserID: e.UserID, UserName: e.UserName,
			Note: e.Note, StartingTime: e.StartingTime, EndingTime: e.EndingTime,
			TotalTime: e.TotalTime, IsRunning: e.IsRunning, Created: e.Created,
		}
	}
	return out
}
