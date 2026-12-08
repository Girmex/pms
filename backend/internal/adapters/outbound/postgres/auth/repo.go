package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"pms-backend/internal/domain"
	"pms-backend/internal/domain/auth"
	"pms-backend/internal/domain/users"

	"github.com/jackc/pgx/v5/pgxpool"
)

type AuthRepo struct {
	pool *pgxpool.Pool
}

func NewAuthRepo(pool *pgxpool.Pool) *AuthRepo {
	return &AuthRepo{pool: pool}
}

func roleForGroup(gid int) string {
	switch gid {
	case 1:
		return "Admin"
	case 3:
		return "Client"
	default:
		return "Team Member"
	}
}

func (r *AuthRepo) GetAuthUserByID(ctx context.Context, id int) (*auth.AuthUser, error) {
	var u auth.AuthUser
	var fn, ln, comp, phone, profile, roleDesc *string
	var grpID *int
	var isAdm *bool
	err := r.pool.QueryRow(ctx, `
		SELECT u.id, u.email, u.first_name, u.last_name, u.company, u.phone, u.profile, u.active,
		       g.id, COALESCE(NULLIF(TRIM(g.description),''), g.name), COALESCE(g.is_admin, FALSE)
		FROM users u
		LEFT JOIN users_groups ug ON ug.user_id = u.id
		LEFT JOIN groups g ON g.id = ug.group_id
		WHERE u.id = $1
		ORDER BY g.id ASC
		LIMIT 1
	`, id).Scan(&u.ID, &u.Email, &fn, &ln, &comp, &phone, &profile, &u.Active, &grpID, &roleDesc, &isAdm)
	if err != nil {
		return nil, err
	}
	if fn != nil {
		u.FirstName = *fn
	}
	if ln != nil {
		u.LastName = *ln
	}
	if comp != nil {
		u.Company = *comp
	}
	if phone != nil {
		u.Phone = *phone
	}
	if profile != nil {
		u.Profile = *profile
	}
	if grpID != nil {
		u.GroupID = *grpID
	} else {
		u.GroupID = 2
	}
	if isAdm != nil {
		u.IsAdminRole = *isAdm || u.GroupID == 1
	} else {
		u.IsAdminRole = u.GroupID == 1
	}
	if roleDesc != nil && strings.TrimSpace(*roleDesc) != "" {
		u.Role = *roleDesc
	} else {
		u.Role = roleForGroup(u.GroupID)
	}
	return &u, nil
}

func (r *AuthRepo) FindCredentialsByEmail(ctx context.Context, email string) (*auth.UserRecord, error) {
	var rec auth.UserRecord
	err := r.pool.QueryRow(ctx, `
		SELECT id, password, active FROM users WHERE LOWER(email) = LOWER($1) LIMIT 1
	`, email).Scan(&rec.ID, &rec.PasswordHash, &rec.Active)
	if err != nil {
		return nil, err
	}
	return &rec, nil
}

func (r *AuthRepo) CountRecentLoginAttempts(ctx context.Context, identity, ip string, sinceUnix int64) (int, error) {
	var attempts int
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM login_attempts WHERE login = $1 AND ip_address = $2 AND time > $3
	`, identity, ip, sinceUnix).Scan(&attempts)
	return attempts, err
}

func (r *AuthRepo) RecordLoginAttempt(ctx context.Context, identity, ip string, atUnix int64) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO login_attempts (ip_address, login, time) VALUES ($1, $2, $3)`, ip, identity, atUnix)
	return err
}

func (r *AuthRepo) ClearLoginAttempts(ctx context.Context, identity string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM login_attempts WHERE login = $1`, identity)
	return err
}

func (r *AuthRepo) UpdateLastLogin(ctx context.Context, userID int, atUnix int64) error {
	_, err := r.pool.Exec(ctx, `UPDATE users SET last_login = $1 WHERE id = $2`, atUnix, userID)
	return err
}

func (r *AuthRepo) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	var exists int
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE LOWER(email) = LOWER($1)`, email).Scan(&exists)
	return exists > 0, err
}

func (r *AuthRepo) CreateUser(ctx context.Context, input users.CreateUserInput, passwordHash string, active int, actSelector, actCode *string) (int, error) {
	var newID int
	err := r.pool.QueryRow(ctx, `
		INSERT INTO users (ip_address, username, password, email, activation_selector, activation_code, active, first_name, last_name, company, phone)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id
	`, input.IPAddress, input.Email, passwordHash, input.Email, actSelector, actCode, active, input.FirstName, input.LastName, input.Company, input.Phone).Scan(&newID)
	if err != nil {
		return 0, err
	}
	_, err = r.pool.Exec(ctx, `INSERT INTO users_groups (user_id, group_id) VALUES ($1, $2)`, newID, input.Groups)
	return newID, err
}

func (r *AuthRepo) GetPasswordHash(ctx context.Context, userID int) (string, error) {
	var h string
	err := r.pool.QueryRow(ctx, `SELECT password FROM users WHERE id = $1`, userID).Scan(&h)
	return h, err
}

func (r *AuthRepo) UpdatePasswordHash(ctx context.Context, userID int, passwordHash string) error {
	_, err := r.pool.Exec(ctx, `UPDATE users SET password = $1 WHERE id = $2`, passwordHash, userID)
	return err
}

func (r *AuthRepo) SetResetToken(ctx context.Context, email, selector, validator string, atUnix int64) error {
	res, err := r.pool.Exec(ctx, `
		UPDATE users SET forgotten_password_selector = $1, forgotten_password_code = $2, forgotten_password_time = $3
		WHERE LOWER(email) = LOWER($4)
	`, selector, validator, atUnix, email)
	if err != nil {
		return err
	}
	if res.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *AuthRepo) ResetPasswordByToken(ctx context.Context, selector, validator, passwordHash string, minTimeUnix int64) (bool, error) {
	var userID int
	var tokenTime int64
	var storedVal string
	err := r.pool.QueryRow(ctx, `
		SELECT id, forgotten_password_code, COALESCE(forgotten_password_time, 0)
		FROM users WHERE forgotten_password_selector = $1
	`, selector).Scan(&userID, &storedVal, &tokenTime)
	if err != nil || storedVal != validator || tokenTime < minTimeUnix {
		return false, nil
	}
	_, err = r.pool.Exec(ctx, `
		UPDATE users SET password = $1, active = 1,
		forgotten_password_selector = NULL, forgotten_password_code = NULL, forgotten_password_time = NULL
		WHERE id = $2
	`, passwordHash, userID)
	return err == nil, err
}

func (r *AuthRepo) ActivateByCode(ctx context.Context, selector, validator string) (bool, error) {
	res, err := r.pool.Exec(ctx, `
		UPDATE users SET active = 1, activation_selector = NULL, activation_code = NULL
		WHERE activation_selector = $1 AND activation_code = $2
	`, selector, validator)
	if err != nil {
		return false, err
	}
	return res.RowsAffected() > 0, nil
}

func (r *AuthRepo) SetActiveStatus(ctx context.Context, userID, active int) error {
	_, err := r.pool.Exec(ctx, `UPDATE users SET active = $1 WHERE id = $2`, active, userID)
	return err
}

func (r *AuthRepo) GetUserActive(ctx context.Context, userID int) (int, error) {
	var active int
	err := r.pool.QueryRow(ctx, `SELECT active FROM users WHERE id = $1`, userID).Scan(&active)
	return active, err
}

func (r *AuthRepo) DeleteUserCascade(ctx context.Context, userID int) ([]struct{ Type, FileName string }, error) {
	var files []struct{ Type, FileName string }
	rows, err := r.pool.Query(ctx, `SELECT type, file_name FROM media_files WHERE user_id = $1`, userID)
	if err == nil {
		for rows.Next() {
			var ft, fn string
			if rows.Scan(&ft, &fn) == nil {
				files = append(files, struct{ Type, FileName string }{ft, fn})
			}
		}
		rows.Close()
	}
	_, _ = r.pool.Exec(ctx, `DELETE FROM media_files WHERE user_id = $1`, userID)
	_, _ = r.pool.Exec(ctx, `DELETE FROM notifications WHERE type = 'new_user' AND type_id = $1`, userID)
	_, err = r.pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, userID)
	return files, err
}

func (r *AuthRepo) GetAdminIDs(ctx context.Context) ([]int, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT DISTINCT ug.user_id
		FROM users_groups ug
		LEFT JOIN groups g ON g.id = ug.group_id
		WHERE ug.group_id = 1 OR COALESCE(g.is_admin, FALSE) = TRUE
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []int
	for rows.Next() {
		var id int
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

func (r *AuthRepo) GetUserEmail(ctx context.Context, userID int) (string, error) {
	var em string
	err := r.pool.QueryRow(ctx, `SELECT email FROM users WHERE id = $1`, userID).Scan(&em)
	return em, err
}

func (r *AuthRepo) getCompanyName(ctx context.Context, userID int) string {
	var raw *string
	if err := r.pool.QueryRow(ctx, `SELECT value FROM settings WHERE type = $1`, fmt.Sprintf("company_%d", userID)).Scan(&raw); err != nil || raw == nil {
		return ""
	}
	m := map[string]interface{}{}
	_ = json.Unmarshal([]byte(*raw), &m)
	cn, _ := m["company_name"].(string)
	return cn
}