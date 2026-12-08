package dto

import (
	"time"

	"pms-backend/internal/domain"
)

type IDResponse struct {
	ID int `json:"id"`
}

type TokenResponse struct {
	Token string `json:"token"`
}

type UploadAssetResponse struct {
	URL string `json:"url"`
}

type CommentRequest struct {
	Message string `json:"message" validate:"required"`
}

type StatusOptionDTO struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Class string `json:"class"`
}

func FromStatusOptions(src []domain.StatusOption) []StatusOptionDTO {
	out := make([]StatusOptionDTO, len(src))
	for i, s := range src {
		out[i] = StatusOptionDTO{ID: s.ID, Title: s.Title, Class: s.Class}
	}
	return out
}

type UserSummaryDTO struct {
	ID            int    `json:"id"`
	Email         string `json:"email"`
	Active        int    `json:"active"`
	FirstName     string `json:"first_name"`
	LastName      string `json:"last_name"`
	FullName      string `json:"full_name"`
	ShortName     string `json:"short_name"`
	Phone         string `json:"phone"`
	Profile       string `json:"profile"`
	Company       string `json:"company"`
	GroupID       int    `json:"group_id"`
	Role          string `json:"role"`
	ProjectsCount int    `json:"projects_count"`
	TasksCount    int    `json:"tasks_count"`
}

func FromUserItem(u domain.UserItem) UserSummaryDTO {
	return UserSummaryDTO{
		ID:            u.ID,
		Email:         u.Email,
		Active:        u.Active,
		FirstName:     u.FirstName,
		LastName:      u.LastName,
		FullName:      u.FullName,
		ShortName:     u.ShortName,
		Phone:         u.Phone,
		Profile:       u.Profile,
		Company:       u.Company,
		GroupID:       u.GroupID,
		Role:          u.Role,
		ProjectsCount: u.ProjectsCount,
		TasksCount:    u.TasksCount,
	}
}

func FromUserItems(src []domain.UserItem) []UserSummaryDTO {
	out := make([]UserSummaryDTO, len(src))
	for i, u := range src {
		out[i] = FromUserItem(u)
	}
	return out
}

type CommentDTO struct {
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

func FromComment(c domain.Comment) CommentDTO {
	return CommentDTO{
		ID:        c.ID,
		FromID:    c.FromID,
		ToID:      c.ToID,
		Message:   c.Message,
		Created:   c.Created,
		FullName:  c.FullName,
		ShortName: c.ShortName,
		Profile:   c.Profile,
		CanDelete: c.CanDelete,
	}
}

func FromComments(src []domain.Comment) []CommentDTO {
	out := make([]CommentDTO, len(src))
	for i, c := range src {
		out[i] = FromComment(c)
	}
	return out
}

type MediaFileDTO struct {
	ID       int       `json:"id"`
	UserID   int       `json:"user_id"`
	FileName string    `json:"file_name"`
	FileType string    `json:"file_type"`
	FileSize string    `json:"file_size"`
	Created  time.Time `json:"created"`
	Uploader string    `json:"uploader"`
}

func FromMediaFile(f domain.MediaFile) MediaFileDTO {
	return MediaFileDTO{
		ID:       f.ID,
		UserID:   f.UserID,
		FileName: f.FileName,
		FileType: f.FileType,
		FileSize: f.FileSize,
		Created:  f.Created,
		Uploader: f.Uploader,
	}
}

func FromMediaFiles(src []domain.MediaFile) []MediaFileDTO {
	out := make([]MediaFileDTO, len(src))
	for i, f := range src {
		out[i] = FromMediaFile(f)
	}
	return out
}
