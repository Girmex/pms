package postgres

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"pms-backend/internal/ports"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Connect(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("pgxpool.New: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("db ping: %w", err)
	}
	return pool, nil
}

func RunMigrationsAndSeed(ctx context.Context, pool *pgxpool.Pool, migrationsDir string, hasher ports.PasswordHasher) error {
	sqlPath := filepath.Join(migrationsDir, "001_init.sql")
	sqlBytes, err := os.ReadFile(sqlPath)
	if err != nil {
		return fmt.Errorf("read migration %s: %w", sqlPath, err)
	}
	if _, err := pool.Exec(ctx, string(sqlBytes)); err != nil {
		return fmt.Errorf("exec migration: %w", err)
	}

	var count int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM users").Scan(&count); err != nil {
		return fmt.Errorf("count users: %w", err)
	}

	if count == 0 {
		hash, err := hasher.Hash("Admin@123")
		if err != nil {
			return fmt.Errorf("hash default admin password: %w", err)
		}
		var userID int
		err = pool.QueryRow(ctx, `
			INSERT INTO users (ip_address, username, password, email, active, first_name, last_name, company, phone)
			VALUES ('127.0.0.1', 'admin@example.com', $1, 'admin@example.com', 1, 'Admin', 'Main', 'TimWork PMS', '')
			RETURNING id
		`, hash).Scan(&userID)
		if err != nil {
			return fmt.Errorf("seed admin user: %w", err)
		}
		if _, err := pool.Exec(ctx, `
			INSERT INTO users_groups (user_id, group_id) VALUES ($1, 1)
			ON CONFLICT DO NOTHING
		`, userID); err != nil {
			return fmt.Errorf("seed admin group: %w", err)
		}
	}

	// One-time seed of default Project Manager & Site Lead custom roles + starter permissions
	var seededRoles int
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM settings WHERE type = 'roles_v3_seeded'`).Scan(&seededRoles)
	if seededRoles == 0 {
		var pmID int
		if err := pool.QueryRow(ctx, `
			INSERT INTO groups (name, description, is_admin, is_system)
			VALUES ('project_manager', 'Project Manager', FALSE, FALSE)
			ON CONFLICT (name) DO UPDATE SET description = EXCLUDED.description
			RETURNING id
		`).Scan(&pmID); err == nil && pmID > 0 {
			pmPerms := `{"project_view":1,"project_create":1,"project_edit":1,"project_budget":1,"task_view":1,"task_create":1,"task_edit":1,"task_status":1,"user_view":1,"client_view":1,"todo_view":1,"notes_view":1,"chat_view":1,"team_members_and_client_can_chat":1,"gantt_view":1,"gantt_edit":1,"calendar_view":1,"meetings_view":1,"meetings_create":1,"meetings_edit":1,"lead_view":1,"lead_view_all":1,"lead_create":1,"lead_edit":1,"estimate_view":1,"estimate_create":1,"estimate_edit":1,"expense_view":1,"expense_create":1,"expense_edit":1}`
			_, _ = pool.Exec(ctx, `
				INSERT INTO settings (type, value) VALUES ($1, $2)
				ON CONFLICT (type) DO NOTHING
			`, fmt.Sprintf("role_permissions_%d", pmID), pmPerms)
		}

		var leadID int
		if err := pool.QueryRow(ctx, `
			INSERT INTO groups (name, description, is_admin, is_system)
			VALUES ('site_lead', 'Site Lead', FALSE, FALSE)
			ON CONFLICT (name) DO UPDATE SET description = EXCLUDED.description
			RETURNING id
		`).Scan(&leadID); err == nil && leadID > 0 {
			leadPerms := `{"project_view":1,"project_edit":1,"task_view":1,"task_create":1,"task_edit":1,"task_status":1,"todo_view":1,"notes_view":1,"chat_view":1,"team_members_and_client_can_chat":1,"gantt_view":1,"calendar_view":1,"meetings_view":1,"meetings_create":1,"lead_view":1,"lead_create":1,"lead_edit":1,"expense_view":1,"expense_create":1}`
			_, _ = pool.Exec(ctx, `
				INSERT INTO settings (type, value) VALUES ($1, $2)
				ON CONFLICT (type) DO NOTHING
			`, fmt.Sprintf("role_permissions_%d", leadID), leadPerms)
		}

		var devID int
		if err := pool.QueryRow(ctx, `
			INSERT INTO groups (name, description, is_admin, is_system)
			VALUES ('developer', 'Developer', FALSE, FALSE)
			ON CONFLICT (name) DO UPDATE SET description = EXCLUDED.description
			RETURNING id
		`).Scan(&devID); err == nil && devID > 0 {
			devPerms := `{"project_view":1,"task_view":1,"task_create":1,"task_edit":1,"task_status":1,"todo_view":1,"notes_view":1,"chat_view":1,"team_members_and_client_can_chat":1,"gantt_view":1,"calendar_view":1,"meetings_view":1,"expense_view":1,"expense_create":1}`
			_, _ = pool.Exec(ctx, `
				INSERT INTO settings (type, value) VALUES ($1, $2)
				ON CONFLICT (type) DO NOTHING
			`, fmt.Sprintf("role_permissions_%d", devID), devPerms)
		}

		var designerID int
		if err := pool.QueryRow(ctx, `
			INSERT INTO groups (name, description, is_admin, is_system)
			VALUES ('designer', 'Designer', FALSE, FALSE)
			ON CONFLICT (name) DO UPDATE SET description = EXCLUDED.description
			RETURNING id
		`).Scan(&designerID); err == nil && designerID > 0 {
			designerPerms := `{"project_view":1,"task_view":1,"task_create":1,"task_edit":1,"task_status":1,"todo_view":1,"notes_view":1,"chat_view":1,"team_members_and_client_can_chat":1,"gantt_view":1,"calendar_view":1,"meetings_view":1}`
			_, _ = pool.Exec(ctx, `
				INSERT INTO settings (type, value) VALUES ($1, $2)
				ON CONFLICT (type) DO NOTHING
			`, fmt.Sprintf("role_permissions_%d", designerID), designerPerms)
		}

		var salesID int
		if err := pool.QueryRow(ctx, `
			INSERT INTO groups (name, description, is_admin, is_system)
			VALUES ('sales', 'Sales', FALSE, FALSE)
			ON CONFLICT (name) DO UPDATE SET description = EXCLUDED.description
			RETURNING id
		`).Scan(&salesID); err == nil && salesID > 0 {
			salesPerms := `{"project_view":1,"client_view":1,"lead_view":1,"lead_view_all":1,"lead_create":1,"lead_edit":1,"lead_delete":1,"estimate_view":1,"estimate_create":1,"estimate_edit":1,"meetings_view":1,"meetings_create":1,"todo_view":1,"notes_view":1,"chat_view":1,"team_members_and_client_can_chat":1}`
			_, _ = pool.Exec(ctx, `
				INSERT INTO settings (type, value) VALUES ($1, $2)
				ON CONFLICT (type) DO NOTHING
			`, fmt.Sprintf("role_permissions_%d", salesID), salesPerms)
		}

		_, _ = pool.Exec(ctx, `
			INSERT INTO settings (type, value) VALUES ('roles_v3_seeded', '{"seeded":true}')
			ON CONFLICT (type) DO NOTHING
		`)
	}
	return nil
}

func makeShortName(first, last string) string {
	s := ""
	if len(first) > 0 {
		s += strings.ToUpper(string([]rune(first)[0]))
	}
	if len(last) > 0 {
		s += strings.ToUpper(string([]rune(last)[0]))
	}
	return s
}

func parseCSVInts(s string) []int {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	var out []int
	seen := map[int]bool{}
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if id, err := strconv.Atoi(p); err == nil && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}

func joinInts(ids []int) string {
	if len(ids) == 0 {
		return ""
	}
	strs := make([]string, 0, len(ids))
	seen := map[int]bool{}
	for _, id := range ids {
		if id <= 0 || seen[id] {
			continue
		}
		seen[id] = true
		strs = append(strs, strconv.Itoa(id))
	}
	return strings.Join(strs, ",")
}

func nullIntIfZero(v int) *int {
	if v <= 0 {
		return nil
	}
	return &v
}

func formatDurationHuman(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	totalSec := int(d.Seconds())
	h := totalSec / 3600
	m := (totalSec % 3600) / 60
	s := totalSec % 60
	return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
}
