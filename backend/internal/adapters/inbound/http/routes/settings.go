package routes

import (
	"pms-backend/internal/adapters/inbound/http/handlers"
	appmw "pms-backend/internal/adapters/inbound/http/middleware"
	"pms-backend/internal/ports"

	"github.com/go-chi/chi/v5"
)

func RegisterSettingsRoutes(
	r chi.Router,
	h *handlers.Handlers,
	settings ports.SettingsRepository,
) {
	r.With(appmw.RequirePermission(settings, "setting_view")).Get("/settings", h.GetAllSettings)
	r.With(appmw.RequirePermission(settings, "setting_update")).Post("/settings/general", h.SaveGeneralSetting)
	r.Post("/settings/company", h.SaveCompanySetting)
	r.With(appmw.RequirePermission(settings, "setting_update")).Post("/settings/payment", h.SavePaymentSetting)
	r.With(appmw.RequirePermission(settings, "setting_update")).Post("/settings/email", h.SaveEmailSetting)
	r.With(appmw.RequirePermission(settings, "setting_view")).Get("/settings/email-templates/{name}", h.GetEmailTemplateByName)
	r.With(appmw.RequirePermission(settings, "setting_update")).Post("/settings/email-templates", h.SaveEmailTemplate)
	r.With(appmw.RequireAdmin).Post("/settings/permissions", h.SavePermissionsSetting)
	r.Get("/roles", h.GetRoles)
	r.With(appmw.RequireAdmin).Post("/roles", h.CreateRole)
	r.With(appmw.RequireAdmin).Put("/roles/{id}", h.UpdateRole)
	r.With(appmw.RequireAdmin).Delete("/roles/{id}", h.DeleteRole)
	r.With(appmw.RequireAdmin).Get("/permission-modules", h.GetPermissionModules)
	r.With(appmw.RequireAdmin).Get("/permission-audit-logs", h.GetPermissionAuditLogs)
	r.With(appmw.RequirePermission(settings, "setting_update")).Post("/settings/custom-code", h.SaveCustomCodeSetting)
	r.With(appmw.RequirePermission(settings, "setting_update")).Post("/settings/maintenance-mode", h.SaveMaintenanceModeSetting)
	r.With(appmw.RequirePermission(settings, "setting_update")).Post("/settings/livechat", h.SaveLivechatSetting)
	r.With(appmw.RequireAdmin).Put("/settings/website", h.SaveWebsiteCMSSetting)
	r.With(appmw.RequireAdmin).Post("/settings/website/upload", h.UploadWebsiteAsset)
}