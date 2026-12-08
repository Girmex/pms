package users

import (
	"context"
	"strconv"

	"pms-backend/internal/domain"
	"pms-backend/internal/domain/auth"
	"pms-backend/internal/domain/users"
	"pms-backend/internal/ports"
)

type UserService struct {
	users    ports.UserRepository
	settings ports.SettingsRepository
}

func NewUserService(users ports.UserRepository, settings ports.SettingsRepository) *UserService {
	return &UserService{users: users, settings: settings}
}

func (s *UserService) hasAnyPermission(ctx context.Context, user *auth.AuthUser, keys ...string) bool {
	if user == nil {
		return false
	}
	if user.IsAdmin() {
		return true
	}
	for _, k := range keys {
		if s.settings.HasPermission(ctx, user.GroupID, k) {
			return true
		}
	}
	return false
}

func (s *UserService) GetTeamList(ctx context.Context, user *auth.AuthUser) ([]users.UserItem, error) {
	list, _, err := s.GetTeamListPaged(ctx, user, "", 0, "", domain.PageQuery{All: true})
	return list, err
}

func (s *UserService) GetTeamListPaged(ctx context.Context, user *auth.AuthUser, search string, groupID int, active string, pq domain.PageQuery) ([]users.UserItem, int, error) {
	if !user.IsAdmin() && user.IsClient() && !s.hasAnyPermission(ctx, user, "user_view", "chat_view", "meetings_view") {
		return nil, 0, domain.NewError(domain.ErrForbidden, "Access Denied")
	}
	return s.users.ListTeamUsersPaged(ctx, search, groupID, active, pq)
}

func (s *UserService) GetClientList(ctx context.Context, user *auth.AuthUser) ([]users.UserItem, error) {
	list, _, err := s.GetClientListPaged(ctx, user, "", "", domain.PageQuery{All: true})
	return list, err
}

func (s *UserService) GetClientListPaged(ctx context.Context, user *auth.AuthUser, search, active string, pq domain.PageQuery) ([]users.UserItem, int, error) {
	if !user.IsAdmin() {
		if user.IsClient() && !s.settings.HasPermission(ctx, user.GroupID, "client_view") {
			return nil, 0, domain.NewError(domain.ErrForbidden, "Access Denied")
		}
		if !user.IsClient() && !s.hasAnyPermission(ctx, user, "client_view", "project_view", "project_create", "project_edit", "meetings_create", "meetings_edit", "gantt_view", "calendar_view", "estimate_create", "estimate_edit", "expense_create", "expense_edit") {
			return nil, 0, domain.NewError(domain.ErrForbidden, "Access Denied")
		}
	}
	return s.users.ListClientsPaged(ctx, search, active, pq)
}

func (s *UserService) GetAllSystemUsers(ctx context.Context, user *auth.AuthUser) ([]users.UserItem, error) {
	list, _, err := s.GetAllSystemUsersPaged(ctx, user, "", 0, "", domain.PageQuery{All: true})
	return list, err
}

func (s *UserService) GetAllSystemUsersPaged(ctx context.Context, user *auth.AuthUser, search string, groupID int, active string, pq domain.PageQuery) ([]users.UserItem, int, error) {
	if !user.IsAdmin() && (user.IsClient() || !s.hasAnyPermission(ctx, user, "user_view", "client_view", "meetings_create", "meetings_edit")) {
		return nil, 0, domain.NewError(domain.ErrForbidden, "Access Denied")
	}
	return s.users.ListAllSystemUsersPaged(ctx, search, groupID, active, pq)
}

func (s *UserService) GetUserByID(ctx context.Context, user *auth.AuthUser, id int) (*users.UserItem, error) {
	if id <= 0 {
		return nil, domain.NewError(domain.ErrBadRequest, "Invalid user ID")
	}
	if !user.IsAdmin() && user.ID != id && !s.hasAnyPermission(ctx, user, "user_view", "client_view") {
		return nil, domain.NewError(domain.ErrForbidden, "Access Denied")
	}
	u, err := s.users.GetUserByID(ctx, id)
	if err != nil {
		return nil, domain.NewError(domain.ErrNotFound, "User not found")
	}
	return u, nil
}

func (s *UserService) GetProfile(ctx context.Context, user *auth.AuthUser) (map[string]interface{}, error) {
	pc, tc, err := s.users.GetProfileCounts(ctx, user.ID, user.IsClient())
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"user":           user,
		"projects_count": pc,
		"tasks_count":    tc,
		"short_name":     makeShortName(user.FirstName, user.LastName),
	}, nil
}

func (s *UserService) GetCompanyDetails(ctx context.Context, userID int) map[string]interface{} {
	return s.settings.GetMap(ctx, "company_"+strconv.Itoa(userID))
}

func makeShortName(first, last string) string {
	if len(first) == 0 && len(last) == 0 {
		return ""
	}
	if len(first) == 0 {
		return string(last[0])
	}
	if len(last) == 0 {
		return string(first[0])
	}
	return string(first[0]) + string(last[0])
}