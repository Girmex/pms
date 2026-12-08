package users

type UserItem struct {
	ID            int    `json:"id"`
	Email         string `json:"email"`
	Active        int    `json:"active"`
	FirstName     string `json:"first_name"`
	LastName      string `json:"last_name"`
	FullName      string `json:"full_name"`
	ShortName     string `json:"short_name"`
	Phone         string `json:"phone"`
	Profile       string `json:"profile"`
	Company       string `json:"company"`
	GroupID       int    `json:"group_id"`
	Role          string `json:"role"`
	ProjectsCount int    `json:"projects_count"`
	TasksCount    int    `json:"tasks_count"`
}

type CreateUserInput struct {
	FirstName       string `json:"first_name"`
	LastName        string `json:"last_name"`
	Email           string `json:"email"`
	Phone           string `json:"phone"`
	Company         string `json:"company"`
	Password        string `json:"password"`
	PasswordConfirm string `json:"password_confirm"`
	Groups          int    `json:"groups"`
	DeleteLead      int    `json:"delete_lead"`
	IPAddress       string `json:"-"`
}

type EditUserInput struct {
	UpdateID        int
	FirstName       string
	LastName        string
	Phone           string
	Company         string
	Password        string
	PasswordConfirm string
	OldProfilePic   string
	NewProfilePic   string
	Groups          int
}