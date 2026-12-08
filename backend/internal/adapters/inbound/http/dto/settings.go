package dto

import (
	"strings"
	"time"

	"pms-backend/internal/domain"
)

type SaveEmailTemplateRequest struct {
	Name    string `json:"name" validate:"required"`
	Subject string `json:"subject" validate:"required"`
	Message string `json:"message" validate:"required"`
}

type EmailTemplateResponse struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Subject   string `json:"subject"`
	Message   string `json:"message"`
	Variables string `json:"variables"`
}

func FromEmailTemplate(t *domain.EmailTemplate) *EmailTemplateResponse {
	if t == nil {
		return nil
	}
	return &EmailTemplateResponse{
		ID: t.ID, Name: t.Name, Subject: t.Subject, Message: t.Message, Variables: t.Variables,
	}
}

type SavePermissionsRequest struct {
	Permissions        map[string]int `json:"permissions"`
	ClientsPermissions map[string]int `json:"clients_permissions"`
}

type CreateRoleRequest struct {
	Name         string         `json:"name"`
	Description  string         `json:"description"`
	IsAdmin      bool           `json:"is_admin"`
	Permissions  map[string]int `json:"permissions"`
	InheritsFrom int            `json:"inherits_from"`
	CloneFromID  int            `json:"clone_from_id"`
}

func (r CreateRoleRequest) ResolveName() string {
	if n := strings.TrimSpace(r.Name); n != "" {
		return n
	}
	return strings.TrimSpace(r.Description)
}

func (r CreateRoleRequest) ResolveInheritsFrom() int {
	if r.InheritsFrom > 0 {
		return r.InheritsFrom
	}
	return r.CloneFromID
}

type UpdateRoleRequest struct {
	Name         string         `json:"name"`
	Description  string         `json:"description" validate:"required"`
	IsAdmin      bool           `json:"is_admin"`
	Permissions  map[string]int `json:"permissions"`
	InheritsFrom int            `json:"inherits_from"`
}

type RoleGroupResponse struct {
	ID           int            `json:"id"`
	Name         string         `json:"name"`
	Description  string         `json:"description"`
	IsAdmin      bool           `json:"is_admin"`
	IsSystem     bool           `json:"is_system"`
	UserCount    int            `json:"user_count"`
	Permissions  map[string]int `json:"permissions"`
	InheritsFrom *int           `json:"inherits_from,omitempty"`
}

func FromRoleGroup(rg *domain.RoleGroup) *RoleGroupResponse {
	if rg == nil {
		return nil
	}
	return &RoleGroupResponse{
		ID: rg.ID, Name: rg.Name, Description: rg.Description, IsAdmin: rg.IsAdmin,
		IsSystem: rg.IsSystem, UserCount: rg.UserCount, Permissions: rg.Permissions,
		InheritsFrom: rg.InheritsFrom,
	}
}

func FromRoleGroups(src []domain.RoleGroup) []RoleGroupResponse {
	out := make([]RoleGroupResponse, len(src))
	for i := range src {
		rg := src[i]
		out[i] = *FromRoleGroup(&rg)
	}
	return out
}

type PermissionModuleResponse struct {
	Key         string   `json:"key"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
}

func FromPermissionModules(src []domain.PermissionModule) []PermissionModuleResponse {
	out := make([]PermissionModuleResponse, len(src))
	for i, m := range src {
		out[i] = PermissionModuleResponse{
			Key: m.Key, Name: m.Name, Description: m.Description, Permissions: m.Permissions,
		}
	}
	return out
}

type PermissionAuditLogResponse struct {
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

func FromPermissionAuditLogs(src []domain.PermissionAuditLog) []PermissionAuditLogResponse {
	out := make([]PermissionAuditLogResponse, len(src))
	for i, l := range src {
		out[i] = PermissionAuditLogResponse{
			ID: l.ID, ActorID: l.ActorID, ActorName: l.ActorName, Action: l.Action,
			TargetType: l.TargetType, TargetID: l.TargetID,
			OldPerms: l.OldPerms, NewPerms: l.NewPerms, Created: l.Created,
		}
	}
	return out
}

type SaveCustomCodeRequest struct {
	HeaderCode string `json:"header_code"`
	FooterCode string `json:"footer_code"`
}

type SaveMaintenanceModeRequest struct {
	MaintenanceMode int `json:"maintenance_mode" validate:"gte=0,lte=1"`
}
