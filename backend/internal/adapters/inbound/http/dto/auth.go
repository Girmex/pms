package dto

import (
	"strings"

	"pms-backend/internal/domain"
)

type LoginRequest struct {
	Identity string `json:"identity" validate:"required_without=Email"`
	Email    string `json:"email" validate:"required_without=Identity,omitempty,email"`
	Password string `json:"password" validate:"required"`
	Remember bool   `json:"remember"`
}

func (r LoginRequest) ResolveIdentity() string {
	if id := strings.TrimSpace(r.Identity); id != "" {
		return id
	}
	return strings.TrimSpace(r.Email)
}

type LoginResponse struct {
	UserID int    `json:"user_id"`
	Token  string `json:"token"`
}

type LoginAsAdminRequest struct {
	UserID int `json:"user_id" validate:"required_without=ID,omitempty,gt=0"`
	ID     int `json:"id" validate:"required_without=UserID,omitempty,gt=0"`
}

func (r LoginAsAdminRequest) ResolveUserID() int {
	if r.UserID > 0 {
		return r.UserID
	}
	return r.ID
}

type ChangePasswordRequest struct {
	OldPassword     string `json:"old_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=8"`
	ConfirmPassword string `json:"confirm_password" validate:"required,eqfield=NewPassword"`
}

type ForgotPasswordRequest struct {
	Identity string `json:"identity" validate:"required_without=Email"`
	Email    string `json:"email" validate:"required_without=Identity,omitempty,email"`
}

func (r ForgotPasswordRequest) ResolveEmail() string {
	if id := strings.TrimSpace(r.Identity); id != "" {
		return id
	}
	return strings.TrimSpace(r.Email)
}

type ForgotPasswordResponse struct {
	ResetLinkPreview string `json:"reset_link_preview,omitempty"`
}

type ResetPasswordRequest struct {
	Code            string `json:"code" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required_without=Password,omitempty,min=8"`
	Password        string `json:"password" validate:"required_without=NewPassword,omitempty,min=8"`
	ConfirmPassword string `json:"confirm_password"`
	PasswordConfirm string `json:"password_confirm"`
}

func (r ResetPasswordRequest) ResolveNewPassword() string {
	if r.NewPassword != "" {
		return r.NewPassword
	}
	return r.Password
}

func (r ResetPasswordRequest) ResolveConfirmPassword() string {
	if r.ConfirmPassword != "" {
		return r.ConfirmPassword
	}
	return r.PasswordConfirm
}

type CreateUserRequest struct {
	FirstName       string `json:"first_name" validate:"required"`
	LastName        string `json:"last_name" validate:"required"`
	Email           string `json:"email" validate:"required,email"`
	Phone           string `json:"phone"`
	Company         string `json:"company"`
	Password        string `json:"password" validate:"required,min=8"`
	PasswordConfirm string `json:"password_confirm" validate:"required,eqfield=Password"`
	Groups          int    `json:"groups"`
	DeleteLead      int    `json:"delete_lead"`
}

func (r CreateUserRequest) ToDomainInput(ip string) domain.CreateUserInput {
	return domain.CreateUserInput{
		FirstName:       r.FirstName,
		LastName:        r.LastName,
		Email:           r.Email,
		Phone:           r.Phone,
		Company:         r.Company,
		Password:        r.Password,
		PasswordConfirm: r.PasswordConfirm,
		Groups:          r.Groups,
		DeleteLead:      r.DeleteLead,
		IPAddress:       ip,
	}
}

type EditUserRequest struct {
	UpdateID        int    `json:"update_id"`
	FirstName       string `json:"first_name"`
	LastName        string `json:"last_name"`
	Phone           string `json:"phone"`
	Company         string `json:"company"`
	Password        string `json:"password" validate:"omitempty,min=8"`
	PasswordConfirm string `json:"password_confirm" validate:"omitempty,eqfield=Password"`
	OldProfilePic   string `json:"old_profile_pic"`
	Groups          int    `json:"groups"`
}

func (r EditUserRequest) ToDomainInput() domain.EditUserInput {
	return domain.EditUserInput{
		UpdateID:        r.UpdateID,
		FirstName:       r.FirstName,
		LastName:        r.LastName,
		Phone:           r.Phone,
		Company:         r.Company,
		Password:        r.Password,
		PasswordConfirm: r.PasswordConfirm,
		OldProfilePic:   r.OldProfilePic,
		Groups:          r.Groups,
	}
}

type AuthUserDTO struct {
	ID          int    `json:"id"`
	Email       string `json:"email"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Company     string `json:"company"`
	Phone       string `json:"phone"`
	Profile     string `json:"profile"`
	GroupID     int    `json:"group_id"`
	Role        string `json:"role"`
	IsAdminRole bool   `json:"is_admin_role"`
	Active      int    `json:"active"`
	ProjectIDs  []int  `json:"project_ids,omitempty"`
}

func FromAuthUser(u *domain.AuthUser) *AuthUserDTO {
	if u == nil {
		return nil
	}
	return &AuthUserDTO{
		ID:          u.ID,
		Email:       u.Email,
		FirstName:   u.FirstName,
		LastName:    u.LastName,
		Company:     u.Company,
		Phone:       u.Phone,
		Profile:     u.Profile,
		GroupID:     u.GroupID,
		Role:        u.Role,
		IsAdminRole: u.IsAdminRole,
		Active:      u.Active,
		ProjectIDs:  u.ProjectIDs,
	}
}
