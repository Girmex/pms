package settings

import (
	"io"
	"net/http"
	"strconv"
	"strings"

	"pms-backend/internal/adapters/inbound/http/dto"
	appmw "pms-backend/internal/adapters/inbound/http/middleware"
	"pms-backend/internal/adapters/inbound/http/respond"
	"pms-backend/internal/ports"

	"github.com/go-chi/chi/v5"
)

type SettingsHandler struct {
	svc ports.SettingsService
}

func NewSettingsHandler(svc ports.SettingsService) *SettingsHandler {
	return &SettingsHandler{svc: svc}
}

// GetPublicSettings godoc
// @Summary      Get public site settings and Website CMS content
// @Tags         Public
// @Produce      json
// @Success      200  {object}  respond.APIResponse
// @Router       /settings/public [get]
func (h *SettingsHandler) GetPublicSettings(w http.ResponseWriter, r *http.Request) {
	respond.WriteSuccess(w, "OK", h.svc.GetPublicSettings(r.Context()))
}

// GetAllSettings godoc
// @Summary      Get all portal configuration settings
// @Tags         Settings
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  respond.APIResponse
// @Router       /settings [get]
func (h *SettingsHandler) GetAllSettings(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	res, err := h.svc.GetAllSettings(r.Context(), u)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "OK", res)
}

// SaveGeneralSetting godoc
// @Summary      Save general settings & branding logos
// @Tags         Settings
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Success      200  {object}  respond.APIResponse
// @Router       /settings/general [post]
func (h *SettingsHandler) SaveGeneralSetting(w http.ResponseWriter, r *http.Request) {
	updates := map[string]interface{}{}
	uploads := map[string]struct {
		Reader      io.Reader
		FileName    string
		ContentType string
	}{}
	var closers []io.Closer
	defer func() {
		for _, c := range closers {
			_ = c.Close()
		}
	}()

	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		if err := r.ParseMultipartForm(20 << 20); err != nil {
			respond.WriteError(w, http.StatusBadRequest, "Invalid multipart form")
			return
		}
		if r.MultipartForm != nil {
			for k, vals := range r.MultipartForm.Value {
				if len(vals) > 0 {
					updates[k] = vals[0]
				}
			}
			for _, field := range []string{"full_logo", "half_logo", "favicon"} {
				if f, hdr, err := r.FormFile(field); err == nil {
					closers = append(closers, f)
					uploads[field] = struct {
						Reader      io.Reader
						FileName    string
						ContentType string
					}{
						Reader:      f,
						FileName:    hdr.Filename,
						ContentType: hdr.Header.Get("Content-Type"),
					}
				}
			}
		}
	} else {
		if err := respond.DecodeJSON(r, &updates); err != nil {
			respond.WriteError(w, http.StatusBadRequest, "Invalid JSON payload")
			return
		}
	}

	res, err := h.svc.SaveGeneralSetting(r.Context(), updates, uploads)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "General settings saved", res)
}

// SaveCompanySetting godoc
// @Summary      Save company profile settings
// @Tags         Settings
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Success      200  {object}  respond.APIResponse
// @Router       /settings/company [post]
func (h *SettingsHandler) SaveCompanySetting(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	var data map[string]string
	if err := respond.DecodeJSON(r, &data); err != nil {
		respond.WriteError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	if err := h.svc.SaveCompanySetting(r.Context(), u, data); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Company settings saved", nil)
}

// SavePaymentSetting godoc
// @Summary      Save payment gateway configuration
// @Tags         Settings
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Success      200  {object}  respond.APIResponse
// @Router       /settings/payment [post]
func (h *SettingsHandler) SavePaymentSetting(w http.ResponseWriter, r *http.Request) {
	var data map[string]interface{}
	if err := respond.DecodeJSON(r, &data); err != nil {
		respond.WriteError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	if err := h.svc.SavePaymentSetting(r.Context(), data); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Payment settings saved", nil)
}

// SaveEmailSetting godoc
// @Summary      Save SMTP email configuration
// @Tags         Settings
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Success      200  {object}  respond.APIResponse
// @Router       /settings/email [post]
func (h *SettingsHandler) SaveEmailSetting(w http.ResponseWriter, r *http.Request) {
	var raw map[string]interface{}
	if err := respond.DecodeJSON(r, &raw); err != nil {
		respond.WriteError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	testEmail, _ := raw["test_email"].(string)
	delete(raw, "test_email")
	data := map[string]string{}
	for k, v := range raw {
		if s, ok := v.(string); ok {
			data[k] = s
		}
	}
	if err := h.svc.SaveEmailSetting(r.Context(), data, testEmail); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Email settings saved", nil)
}

// GetEmailTemplateByName godoc
// @Summary      Get email template by name
// @Tags         Settings
// @Security     BearerAuth
// @Produce      json
// @Param        name  path      string  true  "Template name"
// @Success      200   {object}  respond.APIResponse
// @Router       /settings/email-templates/{name} [get]
func (h *SettingsHandler) GetEmailTemplateByName(w http.ResponseWriter, r *http.Request) {
	t, err := h.svc.GetEmailTemplateByName(r.Context(), chi.URLParam(r, "name"))
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "OK", dto.FromEmailTemplate(t))
}

// SaveEmailTemplate godoc
// @Summary      Update email template
// @Tags         Settings
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.SaveEmailTemplateRequest  true  "Template payload"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /settings/email-templates [post]
func (h *SettingsHandler) SaveEmailTemplate(w http.ResponseWriter, r *http.Request) {
	var req dto.SaveEmailTemplateRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	if err := h.svc.SaveEmailTemplate(r.Context(), req.Name, req.Subject, req.Message); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Email template updated", nil)
}

// SavePermissionsSetting godoc
// @Summary      Save system role permissions matrix (Admin)
// @Tags         Roles & Permissions
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.SavePermissionsRequest  true  "Permissions matrix"
// @Success      200   {object}  respond.APIResponse
// @Router       /settings/permissions [post]
func (h *SettingsHandler) SavePermissionsSetting(w http.ResponseWriter, r *http.Request) {
	var req dto.SavePermissionsRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	if err := h.svc.SavePermissionsSetting(r.Context(), req.Permissions, req.ClientsPermissions); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Permissions updated", nil)
}

// GetRoles godoc
// @Summary      List role groups and permissions
// @Tags         Roles & Permissions
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  respond.APIResponse
// @Router       /roles [get]
func (h *SettingsHandler) GetRoles(w http.ResponseWriter, r *http.Request) {
	roles, err := h.svc.ListRoles(r.Context())
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "OK", dto.FromRoleGroups(roles))
}

// CreateRole godoc
// @Summary      Create custom role group (Admin)
// @Tags         Roles & Permissions
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.CreateRoleRequest  true  "Role payload"
// @Success      200   {object}  respond.APIResponse
// @Router       /roles [post]
func (h *SettingsHandler) CreateRole(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateRoleRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	role, err := h.svc.CreateRole(r.Context(), req.ResolveName(), req.Description, req.IsAdmin, req.Permissions, req.ResolveInheritsFrom())
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Role created", dto.FromRoleGroup(role))
}

// UpdateRole godoc
// @Summary      Update role group and permissions (Admin)
// @Tags         Roles & Permissions
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id    path      int                    true  "Role ID"
// @Param        body  body      dto.UpdateRoleRequest  true  "Role payload"
// @Success      200   {object}  respond.APIResponse
// @Router       /roles/{id} [put]
func (h *SettingsHandler) UpdateRole(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	var req dto.UpdateRoleRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	if err := h.svc.UpdateRole(r.Context(), id, req.Name, req.Description, req.IsAdmin, req.Permissions, req.InheritsFrom); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Role updated", nil)
}

// DeleteRole godoc
// @Summary      Delete custom role group (Admin)
// @Tags         Roles & Permissions
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "Role ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /roles/{id} [delete]
func (h *SettingsHandler) DeleteRole(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.DeleteRole(r.Context(), id); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Role deleted", nil)
}

// GetPermissionModules godoc
// @Summary      List permission modules catalog (Admin)
// @Tags         Roles & Permissions
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  respond.APIResponse
// @Router       /permission-modules [get]
func (h *SettingsHandler) GetPermissionModules(w http.ResponseWriter, r *http.Request) {
	respond.WriteSuccess(w, "OK", dto.FromPermissionModules(h.svc.GetPermissionModules(r.Context())))
}

// GetPermissionAuditLogs godoc
// @Summary      List permission audit logs (Admin, paginated)
// @Tags         Roles & Permissions
// @Security     BearerAuth
// @Produce      json
// @Param        action    query     string  false  "Action filter"
// @Param        search    query     string  false  "Search"
// @Param        page      query     int     false  "Page"
// @Param        per_page  query     int     false  "Per page"
// @Success      200       {object}  respond.APIResponse
// @Router       /permission-audit-logs [get]
func (h *SettingsHandler) GetPermissionAuditLogs(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	pq := respond.ParsePageQuery(r)
	logs, total, err := h.svc.GetPermissionAuditLogsPaged(r.Context(), q.Get("action"), q.Get("search"), pq)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WritePaginated(w, dto.FromPermissionAuditLogs(logs), pq, total)
}

// SaveCustomCodeSetting godoc
// @Summary      Save custom header/footer scripts
// @Tags         Settings
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.SaveCustomCodeRequest  true  "Custom code"
// @Success      200   {object}  respond.APIResponse
// @Router       /settings/custom-code [post]
func (h *SettingsHandler) SaveCustomCodeSetting(w http.ResponseWriter, r *http.Request) {
	var req dto.SaveCustomCodeRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	if err := h.svc.SaveCustomCodeSetting(r.Context(), req.HeaderCode, req.FooterCode); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Custom code saved", nil)
}

// SaveMaintenanceModeSetting godoc
// @Summary      Toggle maintenance mode
// @Tags         Settings
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.SaveMaintenanceModeRequest  true  "Maintenance mode (0 or 1)"
// @Success      200   {object}  respond.APIResponse
// @Router       /settings/maintenance-mode [post]
func (h *SettingsHandler) SaveMaintenanceModeSetting(w http.ResponseWriter, r *http.Request) {
	var req dto.SaveMaintenanceModeRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	if err := h.svc.SaveMaintenanceModeSetting(r.Context(), req.MaintenanceMode); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Maintenance mode updated", nil)
}

// SaveLivechatSetting godoc
// @Summary      Save livechat configuration
// @Tags         Settings
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Success      200  {object}  respond.APIResponse
// @Router       /settings/livechat [post]
func (h *SettingsHandler) SaveLivechatSetting(w http.ResponseWriter, r *http.Request) {
	var data map[string]interface{}
	if err := respond.DecodeJSON(r, &data); err != nil {
		respond.WriteError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	if err := h.svc.SaveLivechatSetting(r.Context(), data); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Livechat settings saved", nil)
}

// SaveWebsiteCMSSetting godoc
// @Summary      Save public Website CMS configuration (Admin)
// @Tags         Settings
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Success      200  {object}  respond.APIResponse
// @Router       /settings/website [put]
func (h *SettingsHandler) SaveWebsiteCMSSetting(w http.ResponseWriter, r *http.Request) {
	var data map[string]interface{}
	if err := respond.DecodeJSON(r, &data); err != nil {
		respond.WriteError(w, http.StatusBadRequest, "Invalid JSON payload")
		return
	}
	if err := h.svc.SaveWebsiteCMSSetting(r.Context(), data); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Website settings saved", nil)
}

// UploadWebsiteAsset godoc
// @Summary      Upload Website CMS asset image (Admin)
// @Tags         Settings
// @Security     BearerAuth
// @Accept       multipart/form-data
// @Produce      json
// @Param        image  formData  file  true  "Asset image"
// @Success      200    {object}  respond.APIResponse
// @Router       /settings/website/upload [post]
func (h *SettingsHandler) UploadWebsiteAsset(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(20 << 20); err != nil {
		respond.WriteError(w, http.StatusBadRequest, "Invalid multipart upload")
		return
	}
	f, hdr, err := r.FormFile("image")
	if err != nil {
		f, hdr, err = r.FormFile("file")
	}
	if err != nil {
		respond.WriteError(w, http.StatusBadRequest, "Image file is required")
		return
	}
	defer f.Close()
	url, err := h.svc.UploadWebsiteAsset(r.Context(), f, hdr.Filename, hdr.Header.Get("Content-Type"))
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Image uploaded", dto.UploadAssetResponse{URL: url})
}
