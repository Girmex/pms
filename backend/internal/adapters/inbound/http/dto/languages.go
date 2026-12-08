package dto

import (
	"time"

	"pms-backend/internal/domain"
)

type CreateLanguageRequest struct {
	Language  string `json:"language" validate:"required"`
	ShortCode string `json:"short_code" validate:"required,min=2,max=10"`
	Active    int    `json:"active" validate:"gte=0,lte=1"`
}

type EditLanguageRequest struct {
	ID           int               `json:"id" validate:"required,gt=0"`
	Language     string            `json:"language" validate:"required"`
	ShortCode    string            `json:"short_code" validate:"required,min=2,max=10"`
	Active       int               `json:"active" validate:"gte=0,lte=1"`
	RTL          bool              `json:"rtl"`
	Status       int               `json:"status"`
	Translations map[string]string `json:"translations"`
}

func (r EditLanguageRequest) ToDomain() domain.Language {
	return domain.Language{
		ID:           r.ID,
		Language:     r.Language,
		ShortCode:    r.ShortCode,
		Active:       r.Active,
		RTL:          r.RTL,
		Status:       r.Status,
		Translations: r.Translations,
	}
}

type LanguageResponse struct {
	ID           int               `json:"id"`
	Language     string            `json:"language"`
	ShortCode    string            `json:"short_code"`
	Active       int               `json:"active"`
	RTL          bool              `json:"rtl"`
	Status       int               `json:"status"`
	Translations map[string]string `json:"translations"`
	Created      time.Time         `json:"created"`
}

func FromLanguages(src []domain.Language) []LanguageResponse {
	out := make([]LanguageResponse, len(src))
	for i, l := range src {
		out[i] = LanguageResponse{
			ID: l.ID, Language: l.Language, ShortCode: l.ShortCode, Active: l.Active,
			RTL: l.RTL, Status: l.Status, Translations: l.Translations, Created: l.Created,
		}
	}
	return out
}
