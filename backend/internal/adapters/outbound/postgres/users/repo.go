package users

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	pgauth "pms-backend/internal/adapters/outbound/postgres/auth"
	"pms-backend/internal/adapters/outbound/postgres/common"
	"pms-backend/internal/domain"
	"pms-backend/internal/domain/users"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepo struct {
	*pgauth.AuthRepo
	pool *pgxpool.Pool
}

func NewUserRepo(pool *pgxpool.Pool) *UserRepo {
	return &UserRepo{
		AuthRepo: pgauth.NewAuthRepo(pool),
		pool:     pool,
	}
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

func (r *UserRepo) UpdateUserProfile(ctx context.Context, input users.EditUserInput, updateGroup bool) error {
	pic := input.OldProfilePic
	if input.NewProfilePic != "" {
		pic = input.NewProfilePic
	}
	_, err := r.pool.Exec(ctx, `
		UPDATE users SET first_name = $1, last_name = $2, phone = $3, company = $4, profile = $5 WHERE id = $6
	`, input.FirstName, input.LastName, input.Phone, input.Company, pic, input.UpdateID)
	if err != nil {
		return err
	}
	if updateGroup && input.Groups > 0 {
		var exists int
		if r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM groups WHERE id = $1`, input.Groups).Scan(&exists) == nil && exists > 0 {
			_, _ = r.pool.Exec(ctx, `DELETE FROM users_groups WHERE user_id = $1`, input.UpdateID)
			_, _ = r.pool.Exec(ctx, `INSERT INTO users_groups (user_id, group_id) VALUES ($1, $2)`, input.UpdateID, input.Groups)
		}
	}
	return nil
}

func (r *UserRepo) ListTeamUsers(ctx context.Context) ([]users.UserItem, error) {
	list, _, err := r.ListTeamUsersPaged(ctx, "", 0, "", domain.PageQuery{All: true})
	return list, err
}

func (r *UserRepo) ListTeamUsersPaged(ctx context.Context, search string, groupID int, active string, pq domain.PageQuery) ([]users.UserItem, int, error) {
	where := []string{"ug.group_id != 3"}
	args := []interface{}{}
	idx := 1
	if groupID > 0 {
		where = append(where, fmt.Sprintf("ug.group_id = $%d", idx))
		args = append(args, groupID)
		idx++
	}
	if active == "1" || active == "0" {
		where = append(where, fmt.Sprintf("u.active = %s", active))
	}
	if s := strings.TrimSpace(search); s != "" {
		where = append(where, fmt.Sprintf("(TRIM(COALESCE(u.first_name,'') || ' ' || COALESCE(u.last_name,'')) ILIKE $%d OR u.email ILIKE $%d OR COALESCE(u.phone,'') ILIKE $%d OR COALESCE(g.description,'') ILIKE $%d)", idx, idx, idx, idx))
		args = append(args, "%"+s+"%")
		idx++
	}
	baseQuery := fmt.Sprintf(`
		SELECT u.id, u.email, u.active, COALESCE(u.first_name,''), COALESCE(u.last_name,''),
		       COALESCE(u.phone,''), COALESCE(u.profile,''), COALESCE(u.company,''),
		       ug.group_id, COALESCE(NULLIF(TRIM(g.description),''), COALESCE(g.name,'')),
		       (SELECT COUNT(*) FROM project_users pu WHERE pu.user_id = u.id),
		       (SELECT COUNT(*) FROM task_users tu WHERE tu.user_id = u.id)
		FROM users u
		JOIN users_groups ug ON ug.user_id = u.id
		LEFT JOIN groups g ON g.id = ug.group_id
		WHERE %s
	`, strings.Join(where, " AND "))

	rows, total, err := common.QueryPaginated(ctx, r.pool, baseQuery, "ORDER BY u.id ASC", args, pq)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := []users.UserItem{}
	for rows.Next() {
		var u users.UserItem
		var roleDesc string
		if rows.Scan(&u.ID, &u.Email, &u.Active, &u.FirstName, &u.LastName, &u.Phone, &u.Profile, &u.Company, &u.GroupID, &roleDesc, &u.ProjectsCount, &u.TasksCount) == nil {
			u.FullName = strings.TrimSpace(u.FirstName + " " + u.LastName)
			u.ShortName = makeShortName(u.FirstName, u.LastName)
			if roleDesc != "" {
				u.Role = roleDesc
			} else {
				u.Role = roleForGroup(u.GroupID)
			}
			list = append(list, u)
		}
	}
	return list, total, nil
}

func (r *UserRepo) ListClients(ctx context.Context) ([]users.UserItem, error) {
	list, _, err := r.ListClientsPaged(ctx, "", "", domain.PageQuery{All: true})
	return list, err
}

func (r *UserRepo) ListClientsPaged(ctx context.Context, search, active string, pq domain.PageQuery) ([]users.UserItem, int, error) {
	where := []string{"ug.group_id = 3"}
	args := []interface{}{}
	idx := 1
	if active == "1" || active == "0" {
		where = append(where, fmt.Sprintf("u.active = %s", active))
	}
	if s := strings.TrimSpace(search); s != "" {
		where = append(where, fmt.Sprintf("(TRIM(COALESCE(u.first_name,'') || ' ' || COALESCE(u.last_name,'')) ILIKE $%d OR u.email ILIKE $%d OR COALESCE(u.company,'') ILIKE $%d OR COALESCE(u.phone,'') ILIKE $%d)", idx, idx, idx, idx))
		args = append(args, "%"+s+"%")
		idx++
	}
	baseQuery := fmt.Sprintf(`
		SELECT u.id, u.email, u.active, COALESCE(u.first_name,''), COALESCE(u.last_name,''),
		       COALESCE(u.phone,''), COALESCE(u.profile,''), COALESCE(u.company,''),
		       ug.group_id,
		       (SELECT COUNT(*) FROM projects p WHERE p.client_id = u.id)
		FROM users u
		JOIN users_groups ug ON ug.user_id = u.id
		WHERE %s
	`, strings.Join(where, " AND "))

	rows, total, err := common.QueryPaginated(ctx, r.pool, baseQuery, "ORDER BY u.id ASC", args, pq)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := []users.UserItem{}
	for rows.Next() {
		var u users.UserItem
		if rows.Scan(&u.ID, &u.Email, &u.Active, &u.FirstName, &u.LastName, &u.Phone, &u.Profile, &u.Company, &u.GroupID, &u.ProjectsCount) == nil {
			u.FullName = strings.TrimSpace(u.FirstName + " " + u.LastName)
			u.ShortName = makeShortName(u.FirstName, u.LastName)
			u.Role = "Client"
			if cn := r.getCompanyName(ctx, u.ID); cn != "" {
				u.Company = cn
			}
			list = append(list, u)
		}
	}
	return list, total, nil
}

func (r *UserRepo) ListAllSystemUsers(ctx context.Context) ([]users.UserItem, error) {
	list, _, err := r.ListAllSystemUsersPaged(ctx, "", 0, "", domain.PageQuery{All: true})
	return list, err
}

func (r *UserRepo) ListAllSystemUsersPaged(ctx context.Context, search string, groupID int, active string, pq domain.PageQuery) ([]users.UserItem, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}
	idx := 1
	if groupID > 0 {
		where = append(where, fmt.Sprintf("ug.group_id = $%d", idx))
		args = append(args, groupID)
		idx++
	}
	if active == "1" || active == "0" {
		where = append(where, fmt.Sprintf("u.active = %s", active))
	}
	if s := strings.TrimSpace(search); s != "" {
		where = append(where, fmt.Sprintf("(TRIM(COALESCE(u.first_name,'') || ' ' || COALESCE(u.last_name,'')) ILIKE $%d OR u.email ILIKE $%d)", idx, idx))
		args = append(args, "%"+s+"%")
		idx++
	}
	baseQuery := fmt.Sprintf(`
		SELECT u.id, u.email, u.active, COALESCE(u.first_name,''), COALESCE(u.last_name,''),
		       COALESCE(u.phone,''), COALESCE(u.profile,''), COALESCE(u.company,''),
		       ug.group_id, COALESCE(NULLIF(TRIM(g.description),''), COALESCE(g.name,''))
		FROM users u
		JOIN users_groups ug ON ug.user_id = u.id
		LEFT JOIN groups g ON g.id = ug.group_id
		WHERE %s
	`, strings.Join(where, " AND "))

	rows, total, err := common.QueryPaginated(ctx, r.pool, baseQuery, "ORDER BY u.id ASC", args, pq)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := []users.UserItem{}
	for rows.Next() {
		var u users.UserItem
		var roleDesc string
		if rows.Scan(&u.ID, &u.Email, &u.Active, &u.FirstName, &u.LastName, &u.Phone, &u.Profile, &u.Company, &u.GroupID, &roleDesc) == nil {
			u.FullName = strings.TrimSpace(u.FirstName + " " + u.LastName)
			u.ShortName = makeShortName(u.FirstName, u.LastName)
			if roleDesc != "" {
				u.Role = roleDesc
			} else {
				u.Role = roleForGroup(u.GroupID)
			}
			list = append(list, u)
		}
	}
	return list, total, nil
}

func (r *UserRepo) GetUserByID(ctx context.Context, id int) (*users.UserItem, error) {
	var u users.UserItem
	var roleDesc string
	err := r.pool.QueryRow(ctx, `
		SELECT u.id, u.email, u.active, COALESCE(u.first_name,''), COALESCE(u.last_name,''),
		       COALESCE(u.phone,''), COALESCE(u.profile,''), COALESCE(u.company,''),
		       ug.group_id, COALESCE(NULLIF(TRIM(g.description),''), COALESCE(g.name,''))
		FROM users u
		JOIN users_groups ug ON ug.user_id = u.id
		LEFT JOIN groups g ON g.id = ug.group_id
		WHERE u.id = $1 LIMIT 1
	`, id).Scan(&u.ID, &u.Email, &u.Active, &u.FirstName, &u.LastName, &u.Phone, &u.Profile, &u.Company, &u.GroupID, &roleDesc)
	if err != nil {
		return nil, err
	}
	u.FullName = strings.TrimSpace(u.FirstName + " " + u.LastName)
	u.ShortName = makeShortName(u.FirstName, u.LastName)
	if roleDesc != "" {
		u.Role = roleDesc
	} else {
		u.Role = roleForGroup(u.GroupID)
	}
	u.ProjectsCount, u.TasksCount, _ = r.GetProfileCounts(ctx, id, u.GroupID == 3)
	if cn := r.getCompanyName(ctx, id); cn != "" {
		u.Company = cn
	}
	return &u, nil
}

func (r *UserRepo) GetProfileCounts(ctx context.Context, userID int, isClient bool) (int, int, error) {
	var pc, tc int
	if isClient {
		_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM projects WHERE client_id = $1`, userID).Scan(&pc)
	} else {
		_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM project_users WHERE user_id = $1`, userID).Scan(&pc)
	}
	_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM task_users WHERE user_id = $1`, userID).Scan(&tc)
	return pc, tc, nil
}

func (r *UserRepo) GetEmailsByGroup(ctx context.Context, groupID int) ([]string, error) {
	rows, err := r.pool.Query(ctx, `SELECT u.email FROM users u JOIN users_groups ug ON ug.user_id = u.id WHERE ug.group_id = $1 AND u.active = 1`, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var em string
		if rows.Scan(&em) == nil {
			out = append(out, em)
		}
	}
	return out, nil
}

func (r *UserRepo) GetAllActiveEmails(ctx context.Context) ([]string, error) {
	rows, err := r.pool.Query(ctx, `SELECT email FROM users WHERE active = 1`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var em string
		if rows.Scan(&em) == nil {
			out = append(out, em)
		}
	}
	return out, nil
}

func (r *UserRepo) getCompanyName(ctx context.Context, userID int) string {
	var raw *string
	if err := r.pool.QueryRow(ctx, `SELECT value FROM settings WHERE type = $1`, fmt.Sprintf("company_%d", userID)).Scan(&raw); err != nil || raw == nil {
		return ""
	}
	m := map[string]interface{}{}
	_ = json.Unmarshal([]byte(*raw), &m)
	cn, _ := m["company_name"].(string)
	return cn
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