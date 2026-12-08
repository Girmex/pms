package settings

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"pms-backend/internal/adapters/outbound/postgres/common"
	"pms-backend/internal/domain"
	"pms-backend/internal/domain/settings"

	"github.com/jackc/pgx/v5/pgxpool"
)

var roleSlugSanitizer = regexp.MustCompile(`[^a-z0-9_]+`)

type SettingsRepo struct {
	pool *pgxpool.Pool
}

func NewSettingsRepo(pool *pgxpool.Pool) *SettingsRepo {
	return &SettingsRepo{pool: pool}
}

func (r *SettingsRepo) GetRaw(ctx context.Context, settingType string) string {
	var val *string
	if err := r.pool.QueryRow(ctx, `SELECT value FROM settings WHERE type = $1`, settingType).Scan(&val); err != nil || val == nil {
		return ""
	}
	return *val
}

func (r *SettingsRepo) GetMap(ctx context.Context, settingType string) map[string]interface{} {
	raw := r.GetRaw(ctx, settingType)
	m := map[string]interface{}{}
	if raw != "" {
		_ = json.Unmarshal([]byte(raw), &m)
	}
	return m
}

func (r *SettingsRepo) SaveMap(ctx context.Context, settingType string, data interface{}) error {
	bytes, err := json.Marshal(data)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx, `
		INSERT INTO settings (type, value) VALUES ($1, $2)
		ON CONFLICT (type) DO UPDATE SET value = EXCLUDED.value
	`, settingType, string(bytes))
	return err
}

func (r *SettingsRepo) GetPermissionsForGroup(ctx context.Context, groupID int) map[string]int {
	perms := map[string]int{}
	var settingKey string
	switch groupID {
	case 2:
		settingKey = "permissions"
	case 3:
		settingKey = "clients_permissions"
	default:
		settingKey = fmt.Sprintf("role_permissions_%d", groupID)
	}
	raw := r.GetRaw(ctx, settingKey)
	if raw != "" {
		_ = json.Unmarshal([]byte(raw), &perms)
	}
	return perms
}

func (r *SettingsRepo) GetRoleInheritance(ctx context.Context, groupID int) *int {
	var parent *int
	_ = r.pool.QueryRow(ctx, `SELECT inherits_from FROM groups WHERE id = $1`, groupID).Scan(&parent)
	return parent
}

func (r *SettingsRepo) GetEffectivePermissions(ctx context.Context, groupID int) map[string]int {
	if r.IsAdminGroup(ctx, groupID) {
		all := map[string]int{}
		for _, mod := range r.GetPermissionModules(ctx) {
			for _, p := range mod.Permissions {
				all[p] = 1
			}
		}
		return all
	}

	chain := []int{}
	seen := map[int]bool{}
	cur := groupID
	for cur > 0 && !seen[cur] && len(chain) < 6 {
		seen[cur] = true
		chain = append(chain, cur)
		p := r.GetRoleInheritance(ctx, cur)
		if p == nil || *p <= 0 {
			break
		}
		cur = *p
	}

	merged := map[string]int{}
	for i := len(chain) - 1; i >= 0; i-- {
		for k, v := range r.GetPermissionsForGroup(ctx, chain[i]) {
			merged[k] = v
		}
	}
	return merged
}

func (r *SettingsRepo) SaveGroupPermissions(ctx context.Context, groupID int, perms map[string]int) error {
	if perms == nil {
		perms = map[string]int{}
	}
	var settingKey string
	switch groupID {
	case 2:
		settingKey = "permissions"
	case 3:
		settingKey = "clients_permissions"
	default:
		settingKey = fmt.Sprintf("role_permissions_%d", groupID)
	}
	return r.SaveMap(ctx, settingKey, perms)
}

func (r *SettingsRepo) HasPermission(ctx context.Context, groupID int, key string) bool {
	if r.IsAdminGroup(ctx, groupID) {
		return true
	}
	return r.GetEffectivePermissions(ctx, groupID)[key] == 1
}

func (r *SettingsRepo) HasPermissionWithProject(ctx context.Context, groupID int, key string, projectID *int) bool {
	return r.HasPermission(ctx, groupID, key)
}

func (r *SettingsRepo) IsAdminGroup(ctx context.Context, groupID int) bool {
	if groupID == 1 {
		return true
	}
	var isAdm bool
	_ = r.pool.QueryRow(ctx, `SELECT COALESCE(is_admin, FALSE) FROM groups WHERE id = $1`, groupID).Scan(&isAdm)
	return isAdm
}

func (r *SettingsRepo) RoleExists(ctx context.Context, groupID int) bool {
	var cnt int
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM groups WHERE id = $1`, groupID).Scan(&cnt)
	return cnt > 0
}

func (r *SettingsRepo) ListRoles(ctx context.Context) ([]settings.RoleGroup, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT g.id, g.name, COALESCE(NULLIF(TRIM(g.description),''), g.name),
		       COALESCE(g.is_admin, FALSE), COALESCE(g.is_system, FALSE), g.inherits_from,
		       (SELECT COUNT(*) FROM users_groups ug WHERE ug.group_id = g.id)
		FROM groups g
		ORDER BY g.id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []settings.RoleGroup{}
	for rows.Next() {
		var rg settings.RoleGroup
		if rows.Scan(&rg.ID, &rg.Name, &rg.Description, &rg.IsAdmin, &rg.IsSystem, &rg.InheritsFrom, &rg.UserCount) == nil {
			rg.Permissions = r.GetPermissionsForGroup(ctx, rg.ID)
			list = append(list, rg)
		}
	}
	return list, nil
}

func (r *SettingsRepo) GetRoleByID(ctx context.Context, id int) (*settings.RoleGroup, error) {
	var rg settings.RoleGroup
	err := r.pool.QueryRow(ctx, `
		SELECT g.id, g.name, COALESCE(NULLIF(TRIM(g.description),''), g.name),
		       COALESCE(g.is_admin, FALSE), COALESCE(g.is_system, FALSE), g.inherits_from,
		       (SELECT COUNT(*) FROM users_groups ug WHERE ug.group_id = g.id)
		FROM groups g WHERE g.id = $1
	`, id).Scan(&rg.ID, &rg.Name, &rg.Description, &rg.IsAdmin, &rg.IsSystem, &rg.InheritsFrom, &rg.UserCount)
	if err != nil {
		return nil, domain.ErrNotFound
	}
	rg.Permissions = r.GetPermissionsForGroup(ctx, rg.ID)
	return &rg, nil
}

func (r *SettingsRepo) CreateRole(ctx context.Context, name, description string, isAdmin bool, perms map[string]int, inheritsFrom int) (int, error) {
	slug := roleSlugSanitizer.ReplaceAllString(strings.ToLower(strings.ReplaceAll(strings.TrimSpace(name), " ", "_")), "")
	if slug == "" {
		slug = "custom_role"
	}
	desc := strings.TrimSpace(description)
	if desc == "" {
		desc = strings.TrimSpace(name)
	}
	var parentPtr *int
	if inheritsFrom > 0 {
		parentPtr = &inheritsFrom
	}
	var id int
	err := r.pool.QueryRow(ctx, `
		INSERT INTO groups (name, description, is_admin, is_system, inherits_from)
		VALUES ($1, $2, $3, FALSE, $4) RETURNING id
	`, slug, desc, isAdmin, parentPtr).Scan(&id)
	if err != nil {
		return 0, err
	}
	if err := r.SaveGroupPermissions(ctx, id, perms); err != nil {
		return id, err
	}
	return id, nil
}

func (r *SettingsRepo) UpdateRole(ctx context.Context, id int, description string, isAdmin bool, perms map[string]int, inheritsFrom int) error {
	var parentPtr *int
	if inheritsFrom > 0 && inheritsFrom != id {
		parentPtr = &inheritsFrom
	}
	desc := strings.TrimSpace(description)
	if desc != "" {
		if _, err := r.pool.Exec(ctx, `
			UPDATE groups SET description = $1, is_admin = $2, inherits_from = $3 WHERE id = $4
		`, desc, isAdmin, parentPtr, id); err != nil {
			return err
		}
	} else {
		if _, err := r.pool.Exec(ctx, `
			UPDATE groups SET is_admin = $1, inherits_from = $2 WHERE id = $3
		`, isAdmin, parentPtr, id); err != nil {
			return err
		}
	}
	if perms != nil {
		return r.SaveGroupPermissions(ctx, id, perms)
	}
	return nil
}

func (r *SettingsRepo) DeleteRole(ctx context.Context, id int) error {
	_, _ = r.pool.Exec(ctx, `DELETE FROM settings WHERE type = $1`, fmt.Sprintf("role_permissions_%d", id))
	_, err := r.pool.Exec(ctx, `DELETE FROM groups WHERE id = $1 AND COALESCE(is_system, FALSE) = FALSE`, id)
	return err
}

func (r *SettingsRepo) LogPermissionChange(ctx context.Context, actorID int, actorName, action, targetType string, targetID int, oldPerms, newPerms map[string]int) error {
	if actorID <= 0 {
		_ = r.pool.QueryRow(ctx, `SELECT id FROM users ORDER BY id ASC LIMIT 1`).Scan(&actorID)
	}
	if actorID <= 0 {
		return nil
	}
	oldBytes, _ := json.Marshal(oldPerms)
	newBytes, _ := json.Marshal(newPerms)
	if len(oldBytes) == 0 {
		oldBytes = []byte("{}")
	}
	if len(newBytes) == 0 {
		newBytes = []byte("{}")
	}
	_, err := r.pool.Exec(ctx, `
		INSERT INTO permission_audit_log (actor_id, actor_name, action, target_type, target_id, old_permissions, new_permissions)
		VALUES ($1, $2, $3, $4, $5, $6::jsonb, $7::jsonb)
	`, actorID, actorName, action, targetType, targetID, string(oldBytes), string(newBytes))
	return err
}

func (r *SettingsRepo) GetPermissionAuditLogs(ctx context.Context, limit, offset int) ([]settings.PermissionAuditLog, error) {
	if limit <= 0 {
		limit = 50
	}
	page := (offset / limit) + 1
	list, _, err := r.GetPermissionAuditLogsPaged(ctx, "", "", domain.PageQuery{Page: page, PerPage: limit})
	return list, err
}

func (r *SettingsRepo) GetPermissionAuditLogsPaged(ctx context.Context, action, search string, pq domain.PageQuery) ([]settings.PermissionAuditLog, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}
	idx := 1
	if action != "" {
		where = append(where, fmt.Sprintf("action = $%d", idx))
		args = append(args, action)
		idx++
	}
	if search != "" {
		where = append(where, fmt.Sprintf("(actor_name ILIKE $%d OR action ILIKE $%d OR target_type ILIKE $%d)", idx, idx, idx))
		args = append(args, "%"+search+"%")
		idx++
	}
	baseQuery := fmt.Sprintf(`
		SELECT id, actor_id, actor_name, action, target_type, target_id,
		       old_permissions::text, new_permissions::text, created
		FROM permission_audit_log
		WHERE %s
	`, strings.Join(where, " AND "))

	rows, total, err := common.QueryPaginated(ctx, r.pool, baseQuery, "ORDER BY id DESC", args, pq)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := []settings.PermissionAuditLog{}
	for rows.Next() {
		var l settings.PermissionAuditLog
		if rows.Scan(&l.ID, &l.ActorID, &l.ActorName, &l.Action, &l.TargetType, &l.TargetID, &l.OldPerms, &l.NewPerms, &l.Created) == nil {
			list = append(list, l)
		}
	}
	return list, total, nil
}

func (r *SettingsRepo) GetPermissionModules(ctx context.Context) []settings.PermissionModule {
	return []settings.PermissionModule{
		{Key: "projects", Name: "Projects", Description: "Project workspace access and budget visibility", Permissions: []string{"project_view", "project_create", "project_edit", "project_delete", "project_budget"}},
		{Key: "tasks", Name: "Tasks", Description: "Task tracking and board status transitions", Permissions: []string{"task_view", "task_create", "task_edit", "task_delete", "task_status"}},
		{Key: "users", Name: "Users & Clients", Description: "Directory access for team members and clients", Permissions: []string{"user_view", "client_view"}},
		{Key: "leads", Name: "Leads & CRM", Description: "Sales pipeline and full-visibility lead access", Permissions: []string{"lead_view", "lead_view_all", "lead_create", "lead_edit", "lead_delete"}},
		{Key: "finance", Name: "Estimates & Expenses", Description: "Estimates, BOQ quotes, and expense claims", Permissions: []string{"estimate_view", "estimate_create", "estimate_edit", "estimate_delete", "expense_view", "expense_create", "expense_edit", "expense_delete"}},
		{Key: "scheduling", Name: "Timeline & Meetings", Description: "Gantt, Calendar, and Video Meetings", Permissions: []string{"gantt_view", "gantt_edit", "calendar_view", "meetings_view", "meetings_create", "meetings_edit", "meetings_delete"}},
		{Key: "collaboration", Name: "Collaboration", Description: "ToDo, Notes, and Internal Chat", Permissions: []string{"todo_view", "notes_view", "chat_view", "chat_delete", "team_members_and_client_can_chat"}},
		{Key: "settings", Name: "Settings", Description: "Portal and Website configuration access", Permissions: []string{"setting_view", "setting_update"}},
	}
}

func (r *SettingsRepo) IsMaintenanceMode(ctx context.Context) bool {
	m := r.GetMap(ctx, "maintenance_mode")
	if v, ok := m["maintenance_mode"]; ok {
		switch t := v.(type) {
		case float64:
			return t == 1
		case int:
			return t == 1
		case bool:
			return t
		}
	}
	return false
}

func (r *SettingsRepo) ListDateFormats(ctx context.Context) ([]settings.FormatOption, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, format, js_format, description FROM date_formats ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []settings.FormatOption{}
	for rows.Next() {
		var f settings.FormatOption
		if rows.Scan(&f.ID, &f.Format, &f.JSFormat, &f.Description) == nil {
			list = append(list, f)
		}
	}
	return list, nil
}

func (r *SettingsRepo) ListTimeFormats(ctx context.Context) ([]settings.FormatOption, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, format, js_format, description FROM time_formats ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []settings.FormatOption{}
	for rows.Next() {
		var f settings.FormatOption
		if rows.Scan(&f.ID, &f.Format, &f.JSFormat, &f.Description) == nil {
			list = append(list, f)
		}
	}
	return list, nil
}

func (r *SettingsRepo) ListEmailTemplates(ctx context.Context) ([]settings.EmailTemplate, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, name, subject, message, variables FROM email_templates ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []settings.EmailTemplate{}
	for rows.Next() {
		var t settings.EmailTemplate
		if rows.Scan(&t.ID, &t.Name, &t.Subject, &t.Message, &t.Variables) == nil {
			list = append(list, t)
		}
	}
	return list, nil
}

func (r *SettingsRepo) GetEmailTemplateByName(ctx context.Context, name string) (*settings.EmailTemplate, error) {
	var t settings.EmailTemplate
	err := r.pool.QueryRow(ctx, `SELECT id, name, subject, message, variables FROM email_templates WHERE name = $1`, name).Scan(&t.ID, &t.Name, &t.Subject, &t.Message, &t.Variables)
	if err != nil {
		return nil, domain.ErrNotFound
	}
	return &t, nil
}

func (r *SettingsRepo) UpdateEmailTemplate(ctx context.Context, name, subject, message string) error {
	_, err := r.pool.Exec(ctx, `UPDATE email_templates SET subject = $1, message = $2 WHERE name = $3`, subject, message, name)
	return err
}
