package auth

type AuthUser struct {
	ID           int    `json:"id"`
	Email        string `json:"email"`
	FirstName    string `json:"first_name"`
	LastName     string `json:"last_name"`
	Company      string `json:"company"`
	Phone        string `json:"phone"`
	Profile      string `json:"profile"`
	GroupID      int    `json:"group_id"`
	Role         string `json:"role"`
	IsAdminRole  bool   `json:"is_admin_role"`
	Active       int    `json:"active"`
	ProjectIDs   []int  `json:"project_ids,omitempty"`
}

func (u *AuthUser) IsAdmin() bool  { return u.GroupID == 1 || u.IsAdminRole }
func (u *AuthUser) IsMember() bool { return !u.IsAdmin() && u.GroupID != 3 }
func (u *AuthUser) IsClient() bool { return u.GroupID == 3 }

type UserRecord struct {
	AuthUser
	PasswordHash string
}

type PermissionModule struct {
	Key         string   `json:"key"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
}