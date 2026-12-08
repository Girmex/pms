package dto

import "pms-backend/internal/domain"

type SaveProjectRequest struct {
	UpdateID              int     `json:"update_id"`
	Title                 string  `json:"title" validate:"required,min=1,max=255"`
	Description           string  `json:"description"`
	StartingDate          string  `json:"starting_date"`
	EndingDate            string  `json:"ending_date"`
	Status                int     `json:"status" validate:"gte=0"`
	ClientID              *int    `json:"client_id"`
	Budget                float64 `json:"budget" validate:"gte=0"`
	Users                 []int   `json:"users"`
	SendEmailNotification bool    `json:"send_email_notification"`
}

func (r SaveProjectRequest) ToDomainInput() domain.SaveProjectInput {
	return domain.SaveProjectInput{
		UpdateID:              r.UpdateID,
		Title:                 r.Title,
		Description:           r.Description,
		StartingDate:          r.StartingDate,
		EndingDate:            r.EndingDate,
		Status:                r.Status,
		ClientID:              r.ClientID,
		Budget:                r.Budget,
		Users:                 r.Users,
		SendEmailNotification: r.SendEmailNotification,
	}
}

type ProjectResponse struct {
	ID             int              `json:"id"`
	ClientID       *int             `json:"client_id"`
	CreatedBy      int              `json:"created_by"`
	Title          string           `json:"title"`
	Description    string           `json:"description"`
	StartingDate   string           `json:"starting_date"`
	EndingDate     string           `json:"ending_date"`
	Status         int              `json:"status"`
	StatusTitle    string           `json:"status_title"`
	StatusClass    string           `json:"status_class"`
	Budget         float64          `json:"budget"`
	Created        string           `json:"created"`
	ClientName     string           `json:"client_name"`
	Users          []UserSummaryDTO `json:"users"`
	UserIDs        []int            `json:"user_ids"`
	TotalTasks     int              `json:"total_tasks"`
	CompletedTasks int              `json:"completed_tasks"`
	DaysLeft       int              `json:"days_left"`
	DaysStatus     string           `json:"days_status"`
}

func FromProject(p domain.Project) ProjectResponse {
	return ProjectResponse{
		ID:             p.ID,
		ClientID:       p.ClientID,
		CreatedBy:      p.CreatedBy,
		Title:          p.Title,
		Description:    p.Description,
		StartingDate:   p.StartingDate,
		EndingDate:     p.EndingDate,
		Status:         p.Status,
		StatusTitle:    p.StatusTitle,
		StatusClass:    p.StatusClass,
		Budget:         p.Budget,
		Created:        p.Created,
		ClientName:     p.ClientName,
		Users:          FromUserItems(p.Users),
		UserIDs:        p.UserIDs,
		TotalTasks:     p.TotalTasks,
		CompletedTasks: p.CompletedTasks,
		DaysLeft:       p.DaysLeft,
		DaysStatus:     p.DaysStatus,
	}
}

func FromProjects(src []domain.Project) []ProjectResponse {
	out := make([]ProjectResponse, len(src))
	for i, p := range src {
		out[i] = FromProject(p)
	}
	return out
}
