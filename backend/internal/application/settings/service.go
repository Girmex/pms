package settings

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"pms-backend/internal/domain"
	"pms-backend/internal/domain/auth"
	"pms-backend/internal/domain/settings"
	"pms-backend/internal/ports"
)

type SettingsService struct {
	repo    ports.SettingsRepository
	storage ports.FileStorage
	email   ports.EmailService
}

func NewSettingsService(repo ports.SettingsRepository, storage ports.FileStorage, email ports.EmailService) *SettingsService {
	return &SettingsService{repo: repo, storage: storage, email: email}
}

func (s *SettingsService) GetPublicSettings(ctx context.Context) map[string]interface{} {
	return map[string]interface{}{
		"general":          s.repo.GetMap(ctx, "general"),
		"custom_code":      s.repo.GetMap(ctx, "custom_code"),
		"livechat":         s.repo.GetMap(ctx, "livechat"),
		"maintenance_mode": s.repo.IsMaintenanceMode(ctx),
		"website_cms":      s.repo.GetMap(ctx, "website_cms"),
	}
}

func (s *SettingsService) SaveWebsiteCMSSetting(ctx context.Context, data map[string]interface{}) error {
	return s.repo.SaveMap(ctx, "website_cms", data)
}

func (s *SettingsService) UploadWebsiteAsset(ctx context.Context, reader io.Reader, fileName, contentType string) (string, error) {
	if reader == nil || fileName == "" {
		return "", domain.NewError(domain.ErrBadRequest, "Image file is required")
	}
	saved, err := s.storage.Save("website", fileName, contentType, reader, []string{"jpg", "jpeg", "png", "webp", "gif"})
	if err != nil {
		return "", err
	}
	return "/uploads/website/" + saved.FileName, nil
}

func (s *SettingsService) GetAllSettings(ctx context.Context, user *auth.AuthUser) (map[string]interface{}, error) {
	df, _ := s.repo.ListDateFormats(ctx)
	tf, _ := s.repo.ListTimeFormats(ctx)
	tpls, _ := s.repo.ListEmailTemplates(ctx)
	roles, _ := s.repo.ListRoles(ctx)
	modules := s.repo.GetPermissionModules(ctx)
	return map[string]interface{}{
		"general":             s.repo.GetMap(ctx, "general"),
		"company":             s.repo.GetMap(ctx, "company_"+strconv.Itoa(user.ID)),
		"payment":             s.repo.GetMap(ctx, "payment"),
		"email":               s.repo.GetMap(ctx, "email"),
		"permissions":         s.repo.GetPermissionsForGroup(ctx, 2),
		"clients_permissions": s.repo.GetPermissionsForGroup(ctx, 3),
		"roles":               roles,
		"permission_modules":  modules,
		"custom_code":         s.repo.GetMap(ctx, "custom_code"),
		"maintenance_mode":    s.repo.GetMap(ctx, "maintenance_mode"),
		"livechat":            s.repo.GetMap(ctx, "livechat"),
		"system_version":      s.repo.GetRaw(ctx, "system_version"),
		"date_formats":        df,
		"time_formats":        tf,
		"email_templates":     tpls,
	}, nil
}

func (s *SettingsService) SaveGeneralSetting(ctx context.Context, updates map[string]interface{}, uploads map[string]struct {
	Reader      io.Reader
	FileName    string
	ContentType string
}) (map[string]interface{}, error) {
	existing := s.repo.GetMap(ctx, "general")
	for k, v := range updates {
		if k == "default_language" {
			dl := strings.ToLower(strings.TrimSpace(fmt.Sprintf("%v", v)))
			if dl != "english" && dl != "amharic" {
				dl = "english"
			}
			v = dl
		}
		existing[k] = v
	}
	for field, up := range uploads {
		saved, err := s.storage.Save("logos", up.FileName, up.ContentType, up.Reader, []string{"gif", "jpg", "jpeg", "png", "ico", "svg", "webp"})
		if err != nil {
			return nil, err
		}
		if old, ok := existing[field].(string); ok && old != "" {
			s.storage.Delete("logos", old)
		}
		existing[field] = saved.FileName
	}
	if err := s.repo.SaveMap(ctx, "general", existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (s *SettingsService) SaveCompanySetting(ctx context.Context, user *auth.AuthUser, data map[string]string) error {
	if strings.TrimSpace(data["company_name"]) == "" {
		return domain.NewError(domain.ErrBadRequest, "Company name is required")
	}
	return s.repo.SaveMap(ctx, "company_"+strconv.Itoa(user.ID), data)
}

func (s *SettingsService) SavePaymentSetting(ctx context.Context, data map[string]interface{}) error {
	return s.repo.SaveMap(ctx, "payment", data)
}

func (s *SettingsService) SaveEmailSetting(ctx context.Context, data map[string]string, testEmail string) error {
	if err := s.repo.SaveMap(ctx, "email", data); err != nil {
		return err
	}
	if strings.TrimSpace(testEmail) != "" {
		if err := s.email.SendHTML(ctx, testEmail, "Testing SMTP", "<p>SMTP configuration test from TimWork PMS at "+time.Now().Format(time.RFC1123)+"</p>"); err != nil {
			return domain.NewError(domain.ErrBadRequest, "Settings saved, but test email failed: "+err.Error())
		}
	}
	return nil
}

func (s *SettingsService) GetEmailTemplateByName(ctx context.Context, name string) (*settings.EmailTemplate, error) {
	t, err := s.repo.GetEmailTemplateByName(ctx, name)
	if err != nil {
		return nil, domain.NewError(domain.ErrNotFound, "Template not found")
	}
	return t, nil
}

func (s *SettingsService) SaveEmailTemplate(ctx context.Context, name, subject, message string) error {
	if strings.TrimSpace(name) == "" || strings.TrimSpace(subject) == "" {
		return domain.NewError(domain.ErrBadRequest, "Template name, subject, and message are required")
	}
	return s.repo.UpdateEmailTemplate(ctx, name, subject, message)
}

func (s *SettingsService) SavePermissionsSetting(ctx context.Context, permissions, clientsPermissions map[string]int) error {
	if permissions != nil {
		if err := s.repo.SaveGroupPermissions(ctx, 2, permissions); err != nil {
			return err
		}
	}
	if clientsPermissions != nil {
		if err := s.repo.SaveGroupPermissions(ctx, 3, clientsPermissions); err != nil {
			return err
		}
	}
	return nil
}

func (s *SettingsService) ListRoles(ctx context.Context) ([]settings.RoleGroup, error) {
	return s.repo.ListRoles(ctx)
}

func (s *SettingsService) CreateRole(ctx context.Context, name, description string, isAdmin bool, permissions map[string]int, inheritsFrom int) (*settings.RoleGroup, error) {
	desc := strings.TrimSpace(name)
	if desc == "" {
		return nil, domain.NewError(domain.ErrBadRequest, "Role name is required")
	}
	perms := map[string]int{}
	if inheritsFrom > 0 {
		for k, v := range s.repo.GetEffectivePermissions(ctx, inheritsFrom) {
			perms[k] = v
		}
	}
	for k, v := range permissions {
		perms[k] = v
	}
	id, err := s.repo.CreateRole(ctx, desc, description, isAdmin, perms, inheritsFrom)
	if err != nil {
		return nil, err
	}
	return s.repo.GetRoleByID(ctx, id)
}

func (s *SettingsService) UpdateRole(ctx context.Context, id int, name, description string, isAdmin bool, permissions map[string]int, inheritsFrom int) error {
	if id <= 0 || !s.repo.RoleExists(ctx, id) {
		return domain.NewError(domain.ErrNotFound, "Role not found")
	}
	oldPerms := s.repo.GetEffectivePermissions(ctx, id)
	if err := s.repo.UpdateRole(ctx, id, description, isAdmin, permissions, inheritsFrom); err != nil {
		return err
	}
	newPerms := s.repo.GetEffectivePermissions(ctx, id)
	return s.repo.LogPermissionChange(ctx, 0, "system", "update_role", "group", id, oldPerms, newPerms)
}

func (s *SettingsService) DeleteRole(ctx context.Context, id int) error {
	role, err := s.repo.GetRoleByID(ctx, id)
	if err != nil {
		return domain.NewError(domain.ErrNotFound, "Role not found")
	}
	if role.IsSystem || role.ID <= 3 {
		return domain.NewError(domain.ErrBadRequest, "System built-in roles cannot be deleted")
	}
	if role.UserCount > 0 {
		return domain.NewError(domain.ErrBadRequest, "Reassign users in this role before deleting")
	}
	return s.repo.DeleteRole(ctx, id)
}

func (s *SettingsService) GetPermissionModules(ctx context.Context) []settings.PermissionModule {
	return s.repo.GetPermissionModules(ctx)
}

func (s *SettingsService) GetPermissionAuditLogs(ctx context.Context, limit, offset int) ([]settings.PermissionAuditLog, error) {
	if limit <= 0 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	return s.repo.GetPermissionAuditLogs(ctx, limit, offset)
}

func (s *SettingsService) GetPermissionAuditLogsPaged(ctx context.Context, action, search string, pq domain.PageQuery) ([]settings.PermissionAuditLog, int, error) {
	return s.repo.GetPermissionAuditLogsPaged(ctx, action, search, pq)
}

func (s *SettingsService) SaveCustomCodeSetting(ctx context.Context, headerCode, footerCode string) error {
	return s.repo.SaveMap(ctx, "custom_code", map[string]string{
		"header_code": headerCode,
		"footer_code": footerCode,
	})
}

func (s *SettingsService) SaveMaintenanceModeSetting(ctx context.Context, mode int) error {
	return s.repo.SaveMap(ctx, "maintenance_mode", map[string]int{"maintenance_mode": mode})
}

func (s *SettingsService) SaveLivechatSetting(ctx context.Context, data map[string]interface{}) error {
	return s.repo.SaveMap(ctx, "livechat", data)
}