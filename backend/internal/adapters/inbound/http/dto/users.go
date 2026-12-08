package dto

import "pms-backend/internal/domain"

type ProfileResponse struct {
	User          interface{} `json:"user,omitempty"`
	ProjectsCount int         `json:"projects_count,omitempty"`
	TasksCount    int         `json:"tasks_count,omitempty"`
}

func FromUsersList(src []domain.UserItem) []UserSummaryDTO {
	return FromUserItems(src)
}
