package settings

import "time"

type RoleGroup struct {
	ID           int            `json:"id"`
	Name         string         `json:"name"`
	Description  string         `json:"description"`
	IsAdmin      bool           `json:"is_admin"`
	IsSystem     bool           `json:"is_system"`
	UserCount    int            `json:"user_count"`
	Permissions  map[string]int `json:"permissions"`
	InheritsFrom *int           `json:"inherits_from,omitempty"`
}

type PermissionModule struct {
	Key         string   `json:"key"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
}

type PermissionAuditLog struct {
	ID         int       `json:"id"`
	ActorID    int       `json:"actor_id"`
	ActorName  string    `json:"actor_name"`
	Action     string    `json:"action"`
	TargetType string    `json:"target_type"`
	TargetID   int       `json:"target_id"`
	OldPerms   string    `json:"old_permissions"`
	NewPerms   string    `json:"new_permissions"`
	Created    time.Time `json:"created"`
}

type FormatOption struct {
	ID          int    `json:"id"`
	Format      string `json:"format"`
	JSFormat    string `json:"js_format"`
	Description string `json:"description"`
}

type EmailTemplate struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Subject   string `json:"subject"`
	Message   string `json:"message"`
	Variables string `json:"variables"`
}