package projects

import "pms-backend/internal/domain/users"

type StatusOption struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Class string `json:"class"`
}

type Project struct {
	ID             int        `json:"id"`
	ClientID       *int       `json:"client_id"`
	CreatedBy      int        `json:"created_by"`
	Title          string     `json:"title"`
	Description    string     `json:"description"`
	StartingDate   string     `json:"starting_date"`
	EndingDate     string     `json:"ending_date"`
	Status         int        `json:"status"`
	StatusTitle    string     `json:"status_title"`
	StatusClass    string     `json:"status_class"`
	Budget         float64    `json:"budget"`
	Created        string     `json:"created"`
	ClientName     string     `json:"client_name"`
	Users          []UserItem `json:"users"`
	UserIDs        []int      `json:"user_ids"`
	TotalTasks     int        `json:"total_tasks"`
	CompletedTasks int        `json:"completed_tasks"`
	DaysLeft       int        `json:"days_left"`
	DaysStatus     string     `json:"days_status"`
}

type ProjectFilter struct {
	Status int
	User   int
	Client int
	Search string
	SortBy string
}

type SaveProjectInput struct {
	UpdateID              int     `json:"update_id"`
	Title                 string  `json:"title"`
	Description           string  `json:"description"`
	StartingDate          string  `json:"starting_date"`
	EndingDate            string  `json:"ending_date"`
	Status                int     `json:"status"`
	ClientID              *int    `json:"client_id"`
	Budget                float64 `json:"budget"`
	Users                 []int   `json:"users"`
	SendEmailNotification bool    `json:"send_email_notification"`
}

type UserItem = users.UserItem