package dto

import (
	"time"

	"pms-backend/internal/domain"
)

type SaveTaskRequest struct {
	UpdateID              int    `json:"update_id"`
	ProjectID             int    `json:"project_id" validate:"required,gt=0"`
	Title                 string `json:"title" validate:"required,min=1,max=255"`
	Description           string `json:"description"`
	StartingDate          string `json:"starting_date"`
	DueDate               string `json:"due_date"`
	Priority              int    `json:"priority" validate:"gte=0"`
	Status                int    `json:"status" validate:"gte=0"`
	Users                 []int  `json:"users"`
	SendEmailNotification bool   `json:"send_email_notification"`
}

func (r SaveTaskRequest) ToDomainInput() domain.SaveTaskInput {
	return domain.SaveTaskInput{
		UpdateID:              r.UpdateID,
		ProjectID:             r.ProjectID,
		Title:                 r.Title,
		Description:           r.Description,
		StartingDate:          r.StartingDate,
		DueDate:               r.DueDate,
		Priority:              r.Priority,
		Status:                r.Status,
		Users:                 r.Users,
		SendEmailNotification: r.SendEmailNotification,
	}
}

type UpdateTaskStatusRequest struct {
	ID     int `json:"id" validate:"required,gt=0"`
	Status int `json:"status" validate:"gte=0"`
}

type TaskMetaResponse struct {
	Statuses   []StatusOptionDTO `json:"statuses"`
	Priorities []StatusOptionDTO `json:"priorities"`
}

type TaskResponse struct {
	ID            int              `json:"id"`
	ProjectID     int              `json:"project_id"`
	ProjectTitle  string           `json:"project_title"`
	CreatedBy     int              `json:"created_by"`
	Title         string           `json:"title"`
	Description   string           `json:"description"`
	StartingDate  string           `json:"starting_date"`
	DueDate       string           `json:"due_date"`
	Priority      int              `json:"priority"`
	PriorityTitle string           `json:"priority_title"`
	PriorityClass string           `json:"priority_class"`
	Status        int              `json:"status"`
	StatusTitle   string           `json:"status_title"`
	StatusClass   string           `json:"status_class"`
	Created       time.Time        `json:"created"`
	Users         []UserSummaryDTO `json:"users"`
	UserIDs       []int            `json:"user_ids"`
	CommentsCount int              `json:"comments_count"`
	FilesCount    int              `json:"files_count"`
	DaysLeft      int              `json:"days_left"`
	DaysStatus    string           `json:"days_status"`
	TimerRunning  bool             `json:"timer_running"`
}

func FromTask(t domain.Task) TaskResponse {
	return TaskResponse{
		ID:            t.ID,
		ProjectID:     t.ProjectID,
		ProjectTitle:  t.ProjectTitle,
		CreatedBy:     t.CreatedBy,
		Title:         t.Title,
		Description:   t.Description,
		StartingDate:  t.StartingDate,
		DueDate:       t.DueDate,
		Priority:      t.Priority,
		PriorityTitle: t.PriorityTitle,
		PriorityClass: t.PriorityClass,
		Status:        t.Status,
		StatusTitle:   t.StatusTitle,
		StatusClass:   t.StatusClass,
		Created:       t.Created,
		Users:         FromUserItems(t.Users),
		UserIDs:       t.UserIDs,
		CommentsCount: t.CommentsCount,
		FilesCount:    t.FilesCount,
		DaysLeft:      t.DaysLeft,
		DaysStatus:    t.DaysStatus,
		TimerRunning:  t.TimerRunning,
	}
}

func FromTasks(src []domain.Task) []TaskResponse {
	out := make([]TaskResponse, len(src))
	for i, t := range src {
		out[i] = FromTask(t)
	}
	return out
}
