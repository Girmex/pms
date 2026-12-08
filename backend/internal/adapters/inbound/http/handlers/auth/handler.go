package auth

import (
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"pms-backend/internal/adapters/inbound/http/dto"
	appmw "pms-backend/internal/adapters/inbound/http/middleware"
	"pms-backend/internal/adapters/inbound/http/respond"
	"pms-backend/internal/config"
	"pms-backend/internal/ports"

	"github.com/go-chi/chi/v5"
)

type AuthHandler struct {
	svc    ports.AuthService
	secure bool
}

func NewAuthHandler(svc ports.AuthService, cfg *config.Config) *AuthHandler {
	secure := cfg != nil && strings.HasPrefix(cfg.FrontendURL, "https://")
	return &AuthHandler{svc: svc, secure: secure}
}

// Login godoc
// @Summary      Sign in
// @Description  Authenticate by email or username and set an HTTP-only auth_token cookie
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.LoginRequest  true  "Credentials"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Failure      401   {object}  respond.APIResponse
// @Router       /auth/login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	uid, token, err := h.svc.Login(r.Context(), req.ResolveIdentity(), req.Password, respond.ClientIP(r), req.Remember)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	ttl := 24 * time.Hour
	if req.Remember {
		ttl = 30 * 24 * time.Hour
	}
	appmw.SetAuthCookie(w, token, h.secure, ttl)
	respond.WriteSuccess(w, "Login successful", dto.LoginResponse{UserID: uid, Token: token})
}

// LoginAsAdmin godoc
// @Summary      Impersonate user (Admin)
// @Description  Switch active session to another active user account
// @Tags         Auth
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.LoginAsAdminRequest  true  "Target user"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Failure      403   {object}  respond.APIResponse
// @Router       /auth/login-as-admin [post]
func (h *AuthHandler) LoginAsAdmin(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginAsAdminRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	token, err := h.svc.LoginAsAdmin(r.Context(), req.ResolveUserID())
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	appmw.SetAuthCookie(w, token, h.secure, 24*time.Hour)
	respond.WriteSuccess(w, "Switched session", dto.TokenResponse{Token: token})
}

// Logout godoc
// @Summary      Sign out
// @Description  Clear the auth_token cookie
// @Tags         Auth
// @Produce      json
// @Success      200  {object}  respond.APIResponse
// @Router       /auth/logout [post]
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	appmw.ClearAuthCookie(w, h.secure)
	respond.WriteSuccess(w, "Logged out", nil)
}

// Me godoc
// @Summary      Get current session profile and permissions
// @Tags         Auth
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  respond.APIResponse
// @Failure      401  {object}  respond.APIResponse
// @Router       /auth/me [get]
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	if u == nil {
		respond.WriteError(w, http.StatusUnauthorized, "Unauthorized")
		return
	}
	res := h.svc.Me(r.Context(), u)
	res["user"] = dto.FromAuthUser(u)
	respond.WriteSuccess(w, "OK", res)
}

// RefreshPermissions godoc
// @Summary      Refresh session permissions
// @Tags         Auth
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  respond.APIResponse
// @Failure      401  {object}  respond.APIResponse
// @Router       /auth/refresh-permissions [post]
func (h *AuthHandler) RefreshPermissions(w http.ResponseWriter, r *http.Request) {
	h.Me(w, r)
}

// ChangePassword godoc
// @Summary      Change own password
// @Tags         Auth
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.ChangePasswordRequest  true  "Password update"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /auth/change-password [post]
func (h *AuthHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	var req dto.ChangePasswordRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	if err := h.svc.ChangePassword(r.Context(), u.ID, req.OldPassword, req.NewPassword, req.ConfirmPassword); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Password updated successfully", nil)
}

// ForgotPassword godoc
// @Summary      Request password reset link
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.ForgotPasswordRequest  true  "Account email"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /auth/forgot-password [post]
func (h *AuthHandler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req dto.ForgotPasswordRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	resetLink, err := h.svc.ForgotPassword(r.Context(), req.ResolveEmail())
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "If an account matches this email, password reset instructions have been sent.", dto.ForgotPasswordResponse{
		ResetLinkPreview: resetLink,
	})
}

// ResetPassword godoc
// @Summary      Reset password using token code
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.ResetPasswordRequest  true  "Reset token and new password"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /auth/reset-password [post]
func (h *AuthHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var req dto.ResetPasswordRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	if err := h.svc.ResetPassword(r.Context(), req.Code, req.ResolveNewPassword(), req.ResolveConfirmPassword()); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Password reset successfully", nil)
}

// CreateUser godoc
// @Summary      Create team member or client user (Admin)
// @Tags         Auth
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.CreateUserRequest  true  "New user details"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /auth/create-user [post]
func (h *AuthHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateUserRequest
	if !respond.DecodeAndValidate(w, r, &req) {
		return
	}
	id, err := h.svc.CreateUser(r.Context(), req.ToDomainInput(respond.ClientIP(r)))
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "User created successfully", dto.IDResponse{ID: id})
}

// EditUser godoc
// @Summary      Update user or profile
// @Tags         Auth
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      dto.EditUserRequest  true  "Profile updates"
// @Success      200   {object}  respond.APIResponse
// @Failure      400   {object}  respond.APIResponse
// @Router       /auth/edit-user [post]
func (h *AuthHandler) EditUser(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	var req dto.EditUserRequest
	var fileReader io.Reader
	var fileName, contentType string

	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			respond.WriteError(w, http.StatusBadRequest, "Invalid multipart form")
			return
		}
		req.UpdateID, _ = strconv.Atoi(r.FormValue("update_id"))
		req.FirstName = r.FormValue("first_name")
		req.LastName = r.FormValue("last_name")
		req.Phone = r.FormValue("phone")
		req.Company = r.FormValue("company")
		req.Password = r.FormValue("password")
		req.PasswordConfirm = r.FormValue("password_confirm")
		req.OldProfilePic = r.FormValue("old_profile_pic")
		req.Groups, _ = strconv.Atoi(r.FormValue("groups"))
		if errs, msg := respond.ValidateStruct(&req); len(errs) > 0 {
			respond.WriteValidationErrors(w, errs, msg)
			return
		}
		if f, hdr, err := r.FormFile("profile"); err == nil {
			defer f.Close()
			fileReader = f
			fileName = hdr.Filename
			contentType = hdr.Header.Get("Content-Type")
		}
	} else {
		if !respond.DecodeAndValidate(w, r, &req) {
			return
		}
	}

	if err := h.svc.EditUser(r.Context(), u, req.ToDomainInput(), fileReader, fileName, contentType); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "Profile updated successfully", nil)
}

// ActivateUser godoc
// @Summary      Activate a user account
// @Tags         Auth
// @Security     BearerAuth
// @Produce      json
// @Param        id    path      int     false  "User ID"
// @Param        code  query     string  false  "Activation code"
// @Success      200   {object}  respond.APIResponse
// @Router       /auth/activate/{id} [get]
func (h *AuthHandler) ActivateUser(w http.ResponseWriter, r *http.Request) {
	if code := strings.TrimSpace(r.URL.Query().Get("code")); code != "" {
		if err := h.svc.ActivateByCode(r.Context(), code); err != nil {
			respond.WriteDomainError(w, err)
			return
		}
		respond.WriteSuccess(w, "Account activated successfully", nil)
		return
	}
	u := appmw.GetAuthUser(r.Context())
	if u == nil || !u.IsAdmin() {
		respond.WriteError(w, http.StatusForbidden, "Access Denied")
		return
	}
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.ActivateUser(r.Context(), id); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "User activated successfully", nil)
}

// DeactivateUser godoc
// @Summary      Deactivate a user account (Admin)
// @Tags         Auth
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "User ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /auth/deactivate/{id} [post]
func (h *AuthHandler) DeactivateUser(w http.ResponseWriter, r *http.Request) {
	u := appmw.GetAuthUser(r.Context())
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.DeactivateUser(r.Context(), u, id); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "User deactivated successfully", nil)
}

// DeleteUser godoc
// @Summary      Delete a user account (Admin)
// @Tags         Auth
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      int  true  "User ID"
// @Success      200  {object}  respond.APIResponse
// @Router       /auth/users/{id} [delete]
func (h *AuthHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.DeleteUser(r.Context(), id); err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WriteSuccess(w, "User deleted successfully", nil)
}
