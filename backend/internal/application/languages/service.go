package languages

import (
	"context"
	"strings"

	"pms-backend/internal/domain"
	"pms-backend/internal/domain/languages"
	"pms-backend/internal/ports"
)

type LanguageService struct {
	repo ports.LanguageRepository
}

func NewLanguageService(repo ports.LanguageRepository) *LanguageService {
	return &LanguageService{repo: repo}
}

func isSupportedLanguage(lang, code string) bool {
	return (lang == "english" && (code == "" || code == "en")) ||
		(lang == "amharic" && (code == "" || code == "am"))
}

func (s *LanguageService) GetLanguages(ctx context.Context, onlyActive bool) ([]languages.Language, error) {
	all, err := s.repo.ListLanguages(ctx, onlyActive)
	if err != nil {
		return nil, err
	}
	out := make([]languages.Language, 0, 2)
	for _, l := range all {
		name := strings.ToLower(strings.TrimSpace(l.Language))
		if name == "english" || name == "amharic" {
			out = append(out, l)
		}
	}
	return out, nil
}

func (s *LanguageService) GetLanguagesPaged(ctx context.Context, onlyActive bool, search string, pq domain.PageQuery) ([]languages.Language, int, error) {
	return s.repo.ListLanguagesPaged(ctx, onlyActive, search, pq)
}

func (s *LanguageService) CreateLanguage(ctx context.Context, language, shortCode string, active int) (int, error) {
	lang := strings.ToLower(strings.TrimSpace(language))
	code := strings.ToLower(strings.TrimSpace(shortCode))
	if lang == "" || code == "" {
		return 0, domain.NewError(domain.ErrBadRequest, "Language name and short code are required")
	}
	if !isSupportedLanguage(lang, code) {
		return 0, domain.NewError(domain.ErrBadRequest, "Only English and Amharic languages are supported")
	}
	id, err := s.repo.CreateLanguage(ctx, lang, code, active)
	if err != nil {
		return 0, domain.NewError(domain.ErrConflict, "Language already exists or failed to create")
	}
	return id, nil
}

func (s *LanguageService) EditLanguage(ctx context.Context, lang languages.Language) error {
	lang.Language = strings.ToLower(strings.TrimSpace(lang.Language))
	lang.ShortCode = strings.ToLower(strings.TrimSpace(lang.ShortCode))
	if !isSupportedLanguage(lang.Language, lang.ShortCode) {
		return domain.NewError(domain.ErrBadRequest, "Only English and Amharic languages are supported")
	}
	return s.repo.UpdateLanguage(ctx, lang)
}

func (s *LanguageService) DeleteLanguage(ctx context.Context, id int) error {
	if id <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Invalid language ID")
	}
	all, err := s.repo.ListLanguages(ctx, false)
	if err == nil {
		for _, l := range all {
			if l.ID == id {
				name := strings.ToLower(strings.TrimSpace(l.Language))
				if name == "english" || name == "amharic" {
					return domain.NewError(domain.ErrBadRequest, "English and Amharic are built-in languages and cannot be deleted")
				}
			}
		}
	}
	return s.repo.DeleteLanguage(ctx, id)
}