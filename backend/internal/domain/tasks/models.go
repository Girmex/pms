package tasks

import (
	"time"

	"pms-backend/internal/domain/projects"
	"pms-backend/internal/domain/users"
)

type Task struct {
	ID            int        `json:"id"`
	ProjectID     int        `json:"project_id"`
	ProjectTitle  string     `json:"project_title"`
	CreatedBy     int        `json:"created_by"`
	Title         string     `json:"title"`
	Description   string     `json:"description"`
	StartingDate  string     `json:"starting_date"`
	DueDate       string     `json:"due_date"`
	Priority      int        `json:"priority"`
	PriorityTitle string     `json:"priority_title"`
	PriorityClass string     `json:"priority_class"`
	Status        int        `json:"status"`
	StatusTitle   string     `json:"status_title"`
	StatusClass   string     `json:"status_class"`
	Created       time.Time  `json:"created"`
	Users         []UserItem `json:"users"`
	UserIDs       []int      `json:"user_ids"`
	CommentsCount int        `json:"comments_count"`
	FilesCount    int        `json:"files_count"`
	DaysLeft      int        `json:"days_left"`
	DaysStatus    string     `json:"days_status"`
	TimerRunning  bool       `json:"timer_running"`
}

type TaskFilter struct {
	ProjectID    int
	User         int
	Status       int
	Priority     int
	UpcomingDays int
	Search       string
	SortBy       string
}

type SaveTaskInput struct {
	UpdateID              int    `json:"update_id"`
	ProjectID             int    `json:"project_id"`
	Title                 string `json:"title"`
	Description           string `json:"description"`
	StartingDate          string `json:"starting_date"`
	DueDate               string `json:"due_date"`
	Priority              int    `json:"priority"`
	Status                int    `json:"status"`
	Users                 []int  `json:"users"`
	SendEmailNotification bool   `json:"send_email_notification"`
}

type UserItem = users.UserItem

type Comment struct {
	ID        int       `json:"id"`
	FromID    int       `json:"from_id"`
	ToID      int       `json:"to_id"`
	Message   string    `json:"message"`
	Created   time.Time `json:"created"`
	FullName  string    `json:"full_name"`
	ShortName string    `json:"short_name"`
	Profile   string    `json:"profile"`
	CanDelete bool      `json:"can_delete"`
}

type MediaFile struct {
	ID       int       `json:"id"`
	UserID   int       `json:"user_id"`
	FileName string    `json:"file_name"`
	FileType string    `json:"file_type"`
	FileSize string    `json:"file_size"`
	Created  time.Time `json:"created"`
	Uploader string    `json:"uploader"`
}

type StatusOption = projects.StatusOption