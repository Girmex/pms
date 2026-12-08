package auth

import (
	"context"
	"io"
	"strconv"
	"strings"
	"time"

	"pms-backend/internal/domain"
	"pms-backend/internal/domain/auth"
	"pms-backend/internal/domain/users"
	"pms-backend/internal/ports"
	"pms-backend/internal/shared/utils"
)

type AuthService struct {
	users       ports.UserRepository
	leads       ports.LeadRepository
	settings    ports.SettingsRepository
	hasher      ports.PasswordHasher
	tokens      ports.TokenService
	email       ports.EmailService
	storage     ports.FileStorage
	frontendURL string
}

func NewAuthService(
	users ports.UserRepository,
	leads ports.LeadRepository,
	settings ports.SettingsRepository,
	hasher ports.PasswordHasher,
	tokens ports.TokenService,
	email ports.EmailService,
	storage ports.FileStorage,
	frontendURL string,
) *AuthService {
	return &AuthService{
		users:       users,
		leads:       leads,
		settings:    settings,
		hasher:      hasher,
		tokens:      tokens,
		email:       email,
		storage:     storage,
		frontendURL: frontendURL,
	}
}

func (s *AuthService) Login(ctx context.Context, identity, password, ip string, remember bool) (int, string, error) {
	identity = strings.TrimSpace(identity)
	if identity == "" || password == "" {
		return 0, "", domain.NewError(domain.ErrBadRequest, "Email and password are required")
	}
	attempts, _ := s.users.CountRecentLoginAttempts(ctx, identity, ip, time.Now().Unix()-600)
	if attempts >= 9 {
		return 0, "", domain.NewError(domain.ErrTooManyRequests, "Temporarily locked out due to too many login attempts. Try again in 10 minutes.")
	}
	rec, err := s.users.FindCredentialsByEmail(ctx, identity)
	if err != nil || !s.hasher.Verify(rec.PasswordHash, password) {
		_ = s.users.RecordLoginAttempt(ctx, identity, ip, time.Now().Unix())
		return 0, "", domain.NewError(domain.ErrUnauthorized, "Invalid email or password")
	}
	if rec.Active != 1 {
		return 0, "", domain.NewError(domain.ErrForbidden, "Account is inactive. Please verify your email or contact administrator.")
	}
	_ = s.users.ClearLoginAttempts(ctx, identity)
	_ = s.users.UpdateLastLogin(ctx, rec.ID, time.Now().Unix())

	ttl := 24 * time.Hour
	if remember {
		ttl = 30 * 24 * time.Hour
	}
	token, err := s.tokens.Sign(rec.ID, ttl)
	if err != nil {
		return 0, "", err
	}
	return rec.ID, token, nil
}

func (s *AuthService) LoginAsAdmin(ctx context.Context, targetUserID int) (string, error) {
	if targetUserID <= 0 {
		return "", domain.NewError(domain.ErrBadRequest, "Valid user ID is required")
	}
	active, err := s.users.GetUserActive(ctx, targetUserID)
	if err != nil {
		return "", domain.NewError(domain.ErrNotFound, "User not found")
	}
	if active != 1 {
		return "", domain.NewError(domain.ErrBadRequest, "Target user is inactive")
	}
	return s.tokens.Sign(targetUserID, 24*time.Hour)
}

func (s *AuthService) Me(ctx context.Context, user *auth.AuthUser) map[string]interface{} {
	perms := s.settings.GetPermissionsForGroup(ctx, user.GroupID)
	if user.IsAdmin() {
		perms = map[string]int{
			"project_view": 1, "project_create": 1, "project_edit": 1, "project_delete": 1,
			"task_view": 1, "task_create": 1, "task_edit": 1, "task_delete": 1,
			"user_view": 1, "client_view": 1, "setting_view": 1, "setting_update": 1,
			"todo_view": 1, "notes_view": 1, "chat_view": 1, "chat_delete": 1,
			"team_members_and_client_can_chat": 1, "task_status": 1, "project_budget": 1,
			"gantt_view": 1, "gantt_edit": 1, "calendar_view": 1,
			"meetings_view": 1, "meetings_create": 1, "meetings_edit": 1, "meetings_delete": 1,
			"lead_view": 1, "lead_view_all": 1, "lead_create": 1, "lead_edit": 1, "lead_delete": 1,
			"estimate_view": 1, "estimate_create": 1, "estimate_edit": 1, "estimate_delete": 1,
			"expense_view": 1, "expense_create": 1, "expense_edit": 1, "expense_delete": 1,
		}
	}
	return map[string]interface{}{
		"user":             user,
		"permissions":      perms,
		"company":          s.settings.GetMap(ctx, "company_"+strconv.Itoa(user.ID)),
		"general":          s.settings.GetMap(ctx, "general"),
		"maintenance_mode": s.settings.IsMaintenanceMode(ctx),
	}
}

func (s *AuthService) ChangePassword(ctx context.Context, userID int, oldPwd, newPwd, confirmPwd string) error {
	if oldPwd == "" || len(newPwd) < 8 || newPwd != confirmPwd {
		return domain.NewError(domain.ErrBadRequest, "Old password required, new password must be at least 8 characters and match confirmation")
	}
	currentHash, err := s.users.GetPasswordHash(ctx, userID)
	if err != nil {
		return domain.NewError(domain.ErrNotFound, "User not found")
	}
	if !s.hasher.Verify(currentHash, oldPwd) {
		return domain.NewError(domain.ErrBadRequest, "Current password is incorrect")
	}
	newHash, err := s.hasher.Hash(newPwd)
	if err != nil {
		return err
	}
	return s.users.UpdatePasswordHash(ctx, userID, newHash)
}

func (s *AuthService) ForgotPassword(ctx context.Context, email string) (string, error) {
	email = strings.TrimSpace(email)
	if email == "" {
		return "", domain.NewError(domain.ErrBadRequest, "Email is required")
	}
	selector := utils.RandomHex(10)
	validator := utils.RandomHex(20)
	if err := s.users.SetResetToken(ctx, email, selector, validator, time.Now().Unix()); err != nil {
		if err == domain.ErrNotFound {
			return "", domain.NewError(domain.ErrNotFound, "No account found with that email")
		}
		return "", err
	}
	resetLink := strings.TrimRight(s.frontendURL, "/") + "/portal/reset-password?code=" + selector + "." + validator
	_ = s.email.SendTemplate(ctx, email, "forgot_password", map[string]string{
		"{RESET_PASSWORD_LINK}": resetLink,
	})
	return resetLink, nil
}

func (s *AuthService) ResetPassword(ctx context.Context, code, newPwd, confirmPwd string) error {
	if len(newPwd) < 8 || newPwd != confirmPwd {
		return domain.NewError(domain.ErrBadRequest, "Password must be at least 8 characters and match confirmation")
	}
	parts := strings.SplitN(code, ".", 2)
	if len(parts) != 2 {
		return domain.NewError(domain.ErrBadRequest, "Invalid reset code")
	}
	hash, err := s.hasher.Hash(newPwd)
	if err != nil {
		return err
	}
	ok, err := s.users.ResetPasswordByToken(ctx, parts[0], parts[1], hash, time.Now().Unix()-1800)
	if err != nil {
		return err
	}
	if !ok {
		return domain.NewError(domain.ErrBadRequest, "Invalid or expired reset code")
	}
	return nil
}

func (s *AuthService) CreateUser(ctx context.Context, input users.CreateUserInput) (int, error) {
	input.FirstName = strings.TrimSpace(input.FirstName)
	input.LastName = strings.TrimSpace(input.LastName)
	input.Email = strings.TrimSpace(input.Email)
	if input.FirstName == "" || input.LastName == "" || input.Email == "" {
		return 0, domain.NewError(domain.ErrBadRequest, "First name, last name, and email are required")
	}
	if len(input.Password) < 8 || input.Password != input.PasswordConfirm {
		return 0, domain.NewError(domain.ErrBadRequest, "Password must be at least 8 characters and match confirmation")
	}
	if !s.settings.RoleExists(ctx, input.Groups) {
		input.Groups = 2
	}
	exists, _ := s.users.ExistsByEmail(ctx, input.Email)
	if exists {
		return 0, domain.NewError(domain.ErrConflict, "A user with this email already exists")
	}
	hash, err := s.hasher.Hash(input.Password)
	if err != nil {
		return 0, err
	}

	general := s.settings.GetMap(ctx, "general")
	emailAct, _ := general["email_activation"].(string)
	active := 1
	var actSel, actCode *string
	if emailAct == "1" {
		active = 0
		sel := utils.RandomHex(10)
		cod := utils.RandomHex(20)
		actSel = &sel
		actCode = &cod
	}

	newID, err := s.users.CreateUser(ctx, input, hash, active, actSel, actCode)
	if err != nil {
		return 0, err
	}
	if strings.TrimSpace(input.Company) != "" {
		_ = s.settings.SaveMap(ctx, "company_"+strconv.Itoa(newID), map[string]string{
			"company_name": input.Company, "address": "", "city": "", "state": "", "country": "", "zip_code": "",
		})
	}
	if emailAct == "1" && actSel != nil && actCode != nil {
		confirmLink := strings.TrimRight(s.frontendURL, "/") + "/portal/activate?id=" + strconv.Itoa(newID) + "&code=" + *actSel + "." + *actCode
		_ = s.email.SendTemplate(ctx, input.Email, "email_verification", map[string]string{
			"{EMAIL_CONFIRMATION_LINK}": confirmLink,
		})
	}
	_ = s.email.SendTemplate(ctx, input.Email, "new_user_registration", map[string]string{
		"{LOGIN_EMAIL}":    input.Email,
		"{LOGIN_PASSWORD}": input.Password,
	})
	if input.DeleteLead > 0 {
		_ = s.leads.LinkEstimatesToClient(ctx, input.DeleteLead, newID)
		_ = s.leads.DeleteLead(ctx, input.DeleteLead)
	}
	return newID, nil
}

func (s *AuthService) EditUser(ctx context.Context, actor *auth.AuthUser, input users.EditUserInput, fileReader io.Reader, fileName, contentType string) error {
	if input.UpdateID <= 0 {
		input.UpdateID = actor.ID
	}
	if !actor.IsAdmin() && actor.ID != input.UpdateID {
		return domain.NewError(domain.ErrForbidden, "Access Denied")
	}
	input.FirstName = strings.TrimSpace(input.FirstName)
	input.LastName = strings.TrimSpace(input.LastName)
	if input.FirstName == "" || input.LastName == "" {
		return domain.NewError(domain.ErrBadRequest, "First name and last name are required")
	}
	if input.Password != "" {
		if len(input.Password) < 8 || input.Password != input.PasswordConfirm {
			return domain.NewError(domain.ErrBadRequest, "Password must be at least 8 characters and match confirmation")
		}
		hash, err := s.hasher.Hash(input.Password)
		if err != nil {
			return err
		}
		if err := s.users.UpdatePasswordHash(ctx, input.UpdateID, hash); err != nil {
			return err
		}
	}
	if fileReader != nil && fileName != "" {
		saved, err := s.storage.Save("profiles", fileName, contentType, fileReader, []string{"jpg", "jpeg", "png", "webp"})
		if err != nil {
			return err
		}
		if input.OldProfilePic != "" {
			s.storage.Delete("profiles", input.OldProfilePic)
		}
		input.NewProfilePic = saved.FileName
	}
	if err := s.users.UpdateUserProfile(ctx, input, actor.IsAdmin()); err != nil {
		return err
	}
	if strings.TrimSpace(input.Company) != "" {
		comp := s.settings.GetMap(ctx, "company_"+strconv.Itoa(input.UpdateID))
		comp["company_name"] = strings.TrimSpace(input.Company)
		_ = s.settings.SaveMap(ctx, "company_"+strconv.Itoa(input.UpdateID), comp)
	}
	return nil
}

func (s *AuthService) ActivateByCode(ctx context.Context, code string) error {
	parts := strings.SplitN(code, ".", 2)
	if len(parts) != 2 {
		return domain.NewError(domain.ErrBadRequest, "Invalid activation code")
	}
	ok, err := s.users.ActivateByCode(ctx, parts[0], parts[1])
	if err != nil {
		return err
	}
	if !ok {
		return domain.NewError(domain.ErrBadRequest, "Invalid activation code")
	}
	return nil
}

func (s *AuthService) ActivateUser(ctx context.Context, id int) error {
	if id <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Valid user ID is required")
	}
	return s.users.SetActiveStatus(ctx, id, 1)
}

func (s *AuthService) DeactivateUser(ctx context.Context, actor *auth.AuthUser, id int) error {
	if id <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Valid user ID is required")
	}
	if id == actor.ID {
		return domain.NewError(domain.ErrBadRequest, "You cannot deactivate your own account")
	}
	return s.users.SetActiveStatus(ctx, id, 0)
}

func (s *AuthService) DeleteUser(ctx context.Context, id int) error {
	if id <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Valid user ID is required")
	}
	files, err := s.users.DeleteUserCascade(ctx, id)
	for _, f := range files {
		sub := "projects"
		if f.Type == "task" {
			sub = "tasks"
		}
		s.storage.Delete(sub, f.FileName)
	}
	return err
}