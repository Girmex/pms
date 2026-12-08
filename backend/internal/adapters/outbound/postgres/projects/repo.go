package projects

import (
	"context"
	"fmt"
	"strings"
	"time"

	"pms-backend/internal/adapters/outbound/postgres/common"
	"pms-backend/internal/domain"
	"pms-backend/internal/domain/auth"
	"pms-backend/internal/domain/dashboard"
	"pms-backend/internal/domain/gantt_calendar"
	"pms-backend/internal/domain/projects"
	"pms-backend/internal/domain/tasks"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ProjectRepo struct {
	pool *pgxpool.Pool
}

func NewProjectRepo(pool *pgxpool.Pool) *ProjectRepo {
	return &ProjectRepo{pool: pool}
}

func (r *ProjectRepo) ListProjects(ctx context.Context, viewer *auth.AuthUser, f projects.ProjectFilter) ([]projects.Project, error) {
	list, _, err := r.ListProjectsPaged(ctx, viewer, f, domain.PageQuery{All: true})
	return list, err
}

func (r *ProjectRepo) ListProjectsPaged(ctx context.Context, viewer *auth.AuthUser, f projects.ProjectFilter, pq domain.PageQuery) ([]projects.Project, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}
	idx := 1

	if !viewer.IsAdmin() {
		if viewer.IsClient() {
			where = append(where, fmt.Sprintf("p.client_id = $%d", idx))
			args = append(args, viewer.ID)
			idx++
		} else {
			where = append(where, fmt.Sprintf("EXISTS (SELECT 1 FROM project_users pu WHERE pu.project_id = p.id AND pu.user_id = $%d)", idx))
			args = append(args, viewer.ID)
			idx++
		}
	}
	if f.Status > 0 {
		where = append(where, fmt.Sprintf("p.status = $%d", idx))
		args = append(args, f.Status)
		idx++
	}
	if f.Client > 0 {
		where = append(where, fmt.Sprintf("p.client_id = $%d", idx))
		args = append(args, f.Client)
		idx++
	}
	if f.User > 0 {
		where = append(where, fmt.Sprintf("EXISTS (SELECT 1 FROM project_users pu2 WHERE pu2.project_id = p.id AND pu2.user_id = $%d)", idx))
		args = append(args, f.User)
		idx++
	}
	if s := strings.TrimSpace(f.Search); s != "" {
		where = append(where, fmt.Sprintf("(p.title ILIKE $%d OR p.description ILIKE $%d OR TRIM(COALESCE(c.first_name,'') || ' ' || COALESCE(c.last_name,'')) ILIKE $%d)", idx, idx, idx))
		args = append(args, "%"+s+"%")
		idx++
	}

	orderClause := "p.id DESC"
	switch f.SortBy {
	case "old":
		orderClause = "p.id ASC"
	case "name":
		orderClause = "p.title ASC"
	}

	baseQuery := fmt.Sprintf(`
		SELECT p.id, p.client_id, p.created_by, p.title, COALESCE(p.description, ''),
		       COALESCE(TO_CHAR(p.starting_date, 'YYYY-MM-DD'), ''), COALESCE(TO_CHAR(p.ending_date, 'YYYY-MM-DD'), ''),
		       p.status, ps.title, ps.class, COALESCE(p.budget, 0), COALESCE(TO_CHAR(p.created, 'YYYY-MM-DD HH24:MI:SS'), ''),
		       TRIM(COALESCE(c.first_name,'') || ' ' || COALESCE(c.last_name,'')),
		       (SELECT COUNT(*) FROM tasks t WHERE t.project_id = p.id),
		       (SELECT COUNT(*) FROM tasks t WHERE t.project_id = p.id AND t.status = 4)
		FROM projects p
		JOIN project_status ps ON ps.id = p.status
		LEFT JOIN users c ON c.id = p.client_id
		WHERE %s
	`, strings.Join(where, " AND "))

	rows, total, err := common.QueryPaginated(ctx, r.pool, baseQuery, "ORDER BY "+orderClause, args, pq)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	projectsList := []projects.Project{}
	now := time.Now().Truncate(24 * time.Hour)
	for rows.Next() {
		var p projects.Project
		if rows.Scan(
			&p.ID, &p.ClientID, &p.CreatedBy, &p.Title, &p.Description,
			&p.StartingDate, &p.EndingDate, &p.Status, &p.StatusTitle, &p.StatusClass,
			&p.Budget, &p.Created, &p.ClientName, &p.TotalTasks, &p.CompletedTasks,
		) == nil {
			if endDt, err := time.Parse("2006-01-02", p.EndingDate); err == nil {
				diff := int(endDt.Sub(now).Hours() / 24)
				if diff < 0 {
					p.DaysLeft = -diff
					p.DaysStatus = "Overdue"
				} else {
					p.DaysLeft = diff
					p.DaysStatus = "Left"
				}
			}
			projectsList = append(projectsList, p)
		}
	}

	for i := range projectsList {
		users, _ := r.ListProjectUsers(ctx, projectsList[i].ID)
		projectsList[i].Users = users
		for _, usr := range users {
			projectsList[i].UserIDs = append(projectsList[i].UserIDs, usr.ID)
		}
	}
	return projectsList, total, nil
}

func (r *ProjectRepo) GetProjectByID(ctx context.Context, id int) (*projects.Project, error) {
	var p projects.Project
	err := r.pool.QueryRow(ctx, `
		SELECT p.id, p.client_id, p.created_by, p.title, COALESCE(p.description, ''),
		       COALESCE(TO_CHAR(p.starting_date, 'YYYY-MM-DD'), ''), COALESCE(TO_CHAR(p.ending_date, 'YYYY-MM-DD'), ''),
		       p.status, ps.title, ps.class, COALESCE(p.budget, 0), COALESCE(TO_CHAR(p.created, 'YYYY-MM-DD HH24:MI:SS'), ''),
		       TRIM(COALESCE(c.first_name,'') || ' ' || COALESCE(c.last_name,'')),
		       (SELECT COUNT(*) FROM tasks t WHERE t.project_id = p.id),
		       (SELECT COUNT(*) FROM tasks t WHERE t.project_id = p.id AND t.status = 4)
		FROM projects p
		JOIN project_status ps ON ps.id = p.status
		LEFT JOIN users c ON c.id = p.client_id
		WHERE p.id = $1
	`, id).Scan(
		&p.ID, &p.ClientID, &p.CreatedBy, &p.Title, &p.Description,
		&p.StartingDate, &p.EndingDate, &p.Status, &p.StatusTitle, &p.StatusClass,
		&p.Budget, &p.Created, &p.ClientName, &p.TotalTasks, &p.CompletedTasks,
	)
	if err != nil {
		return nil, err
	}
	p.Users, _ = r.ListProjectUsers(ctx, p.ID)
	for _, usr := range p.Users {
		p.UserIDs = append(p.UserIDs, usr.ID)
	}
	if endDt, err := time.Parse("2006-01-02", p.EndingDate); err == nil {
		diff := int(endDt.Sub(time.Now().Truncate(24 * time.Hour)).Hours() / 24)
		if diff < 0 {
			p.DaysLeft = -diff
			p.DaysStatus = "Overdue"
		} else {
			p.DaysLeft = diff
			p.DaysStatus = "Left"
		}
	}
	return &p, nil
}

func (r *ProjectRepo) IsUserInProject(ctx context.Context, projectID, userID int) (bool, error) {
	var c int
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM project_users WHERE project_id = $1 AND user_id = $2`, projectID, userID).Scan(&c)
	return c > 0, err
}

func (r *ProjectRepo) ListProjectUsers(ctx context.Context, projectID int) ([]projects.UserItem, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT u.id, u.email, u.active, COALESCE(u.first_name,''), COALESCE(u.last_name,''),
		       COALESCE(u.phone,''), COALESCE(u.profile,''), COALESCE(u.company,''), COALESCE(ug.group_id, 2)
		FROM project_users pu
		JOIN users u ON u.id = pu.user_id
		LEFT JOIN users_groups ug ON ug.user_id = u.id
		WHERE pu.project_id = $1
		ORDER BY u.id ASC
	`, projectID)
	if err != nil {
		return []projects.UserItem{}, err
	}
	defer rows.Close()
	users := []projects.UserItem{}
	for rows.Next() {
		var usr projects.UserItem
		if rows.Scan(&usr.ID, &usr.Email, &usr.Active, &usr.FirstName, &usr.LastName, &usr.Phone, &usr.Profile, &usr.Company, &usr.GroupID) == nil {
			usr.FullName = strings.TrimSpace(usr.FirstName + " " + usr.LastName)
			usr.ShortName = makeShortName(usr.FirstName, usr.LastName)
			users = append(users, usr)
		}
	}
	return users, nil
}

func (r *ProjectRepo) ListProjectStatuses(ctx context.Context) ([]projects.StatusOption, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, title, class FROM project_status ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []projects.StatusOption{}
	for rows.Next() {
		var s projects.StatusOption
		if rows.Scan(&s.ID, &s.Title, &s.Class) == nil {
			out = append(out, s)
		}
	}
	return out, nil
}

func (r *ProjectRepo) CreateProject(ctx context.Context, createdBy int, input projects.SaveProjectInput, assignedUsers []int) (int, error) {
	var clientPtr *int
	if input.ClientID != nil && *input.ClientID > 0 {
		clientPtr = input.ClientID
	}
	var projID int
	err := r.pool.QueryRow(ctx, `
		INSERT INTO projects (client_id, created_by, title, description, starting_date, ending_date, status, budget)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id
	`, clientPtr, createdBy, input.Title, input.Description, input.StartingDate, input.EndingDate, input.Status, input.Budget).Scan(&projID)
	if err != nil {
		return 0, err
	}
	for _, uid := range assignedUsers {
		_, _ = r.pool.Exec(ctx, `INSERT INTO project_users (user_id, project_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, uid, projID)
	}
	return projID, nil
}

func (r *ProjectRepo) UpdateProject(ctx context.Context, input projects.SaveProjectInput, assignedUsers []int) (int, error) {
	var oldStatus int
	if err := r.pool.QueryRow(ctx, `SELECT status FROM projects WHERE id = $1`, input.UpdateID).Scan(&oldStatus); err != nil {
		return 0, domain.ErrNotFound
	}
	var clientPtr *int
	if input.ClientID != nil && *input.ClientID > 0 {
		clientPtr = input.ClientID
	}
	_, err := r.pool.Exec(ctx, `
		UPDATE projects SET client_id = $1, title = $2, description = $3, starting_date = $4, ending_date = $5, status = $6, budget = $7
		WHERE id = $8
	`, clientPtr, input.Title, input.Description, input.StartingDate, input.EndingDate, input.Status, input.Budget, input.UpdateID)
	if err != nil {
		return 0, err
	}
	_, _ = r.pool.Exec(ctx, `DELETE FROM project_users WHERE project_id = $1`, input.UpdateID)
	for _, uid := range assignedUsers {
		_, _ = r.pool.Exec(ctx, `INSERT INTO project_users (user_id, project_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, uid, input.UpdateID)
	}
	return oldStatus, nil
}

func (r *ProjectRepo) DeleteProjectCascade(ctx context.Context, projectID int) ([]struct{ Type, FileName string }, error) {
	var files []struct{ Type, FileName string }
	rows, err := r.pool.Query(ctx, `
		SELECT type, file_name FROM media_files
		WHERE (type = 'project' AND type_id = $1)
		   OR (type = 'task' AND type_id IN (SELECT id FROM tasks WHERE project_id = $1))
	`, projectID)
	if err == nil {
		for rows.Next() {
			var ft, fn string
			if rows.Scan(&ft, &fn) == nil {
				files = append(files, struct{ Type, FileName string }{ft, fn})
			}
		}
		rows.Close()
	}
	_, _ = r.pool.Exec(ctx, `DELETE FROM media_files WHERE type = 'project' AND type_id = $1`, projectID)
	_, _ = r.pool.Exec(ctx, `DELETE FROM media_files WHERE type = 'task' AND type_id IN (SELECT id FROM tasks WHERE project_id = $1)`, projectID)
	_, _ = r.pool.Exec(ctx, `DELETE FROM messages WHERE type = 'project_comment' AND to_id = $1`, projectID)
	_, _ = r.pool.Exec(ctx, `DELETE FROM messages WHERE type = 'task_comment' AND to_id IN (SELECT id FROM tasks WHERE project_id = $1)`, projectID)
	_, _ = r.pool.Exec(ctx, `DELETE FROM notifications WHERE type IN ('new_project','project_status','project_file','project_comment') AND type_id = $1`, projectID)
	_, _ = r.pool.Exec(ctx, `DELETE FROM notifications WHERE type IN ('new_task','task_status','task_file','task_comment') AND type_id IN (SELECT id FROM tasks WHERE project_id = $1)`, projectID)
	_, err = r.pool.Exec(ctx, `DELETE FROM projects WHERE id = $1`, projectID)
	return files, err
}

func (r *ProjectRepo) GetProjectClientID(ctx context.Context, projectID int) (*int, error) {
	var cid *int
	err := r.pool.QueryRow(ctx, `SELECT client_id FROM projects WHERE id = $1`, projectID).Scan(&cid)
	return cid, err
}

func (r *ProjectRepo) ListComments(ctx context.Context, commentType string, targetID, currentUserID int, isAdmin bool) ([]tasks.Comment, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT m.id, m.from_id, m.to_id, m.message, m.created,
		       TRIM(COALESCE(u.first_name,'') || ' ' || COALESCE(u.last_name,'')),
		       COALESCE(u.first_name,''), COALESCE(u.last_name,''), COALESCE(u.profile,'')
		FROM messages m
		JOIN users u ON u.id = m.from_id
		WHERE m.type = $1 AND m.to_id = $2
		ORDER BY m.id DESC
	`, commentType, targetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := []tasks.Comment{}
	for rows.Next() {
		var c tasks.Comment
		var fn, ln string
		if rows.Scan(&c.ID, &c.FromID, &c.ToID, &c.Message, &c.Created, &c.FullName, &fn, &ln, &c.Profile) == nil {
			c.ShortName = makeShortName(fn, ln)
			c.CanDelete = isAdmin || c.FromID == currentUserID
			list = append(list, c)
		}
	}
	return list, nil
}

func (r *ProjectRepo) CreateComment(ctx context.Context, commentType string, fromID, targetID int, message string) (int, error) {
	var id int
	err := r.pool.QueryRow(ctx, `
		INSERT INTO messages (type, from_id, to_id, message) VALUES ($1, $2, $3, $4) RETURNING id
	`, commentType, fromID, targetID, message).Scan(&id)
	return id, err
}

func (r *ProjectRepo) DeleteComment(ctx context.Context, commentID, userID int, isAdmin bool) error {
	if isAdmin {
		_, err := r.pool.Exec(ctx, `DELETE FROM messages WHERE id = $1 AND type IN ('task_comment','project_comment')`, commentID)
		return err
	}
	_, err := r.pool.Exec(ctx, `DELETE FROM messages WHERE id = $1 AND from_id = $2 AND type IN ('task_comment','project_comment')`, commentID, userID)
	return err
}

func (r *ProjectRepo) ListMediaFiles(ctx context.Context, fileType string, targetID int) ([]tasks.MediaFile, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT mf.id, mf.user_id, mf.file_name, mf.file_type, mf.file_size, mf.created,
		       TRIM(COALESCE(u.first_name,'') || ' ' || COALESCE(u.last_name,''))
		FROM media_files mf
		JOIN users u ON u.id = mf.user_id
		WHERE mf.type = $1 AND mf.type_id = $2
		ORDER BY mf.id DESC
	`, fileType, targetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []tasks.MediaFile{}
	for rows.Next() {
		var f tasks.MediaFile
		if rows.Scan(&f.ID, &f.UserID, &f.FileName, &f.FileType, &f.FileSize, &f.Created, &f.Uploader) == nil {
			out = append(out, f)
		}
	}
	return out, nil
}

func (r *ProjectRepo) CreateMediaFile(ctx context.Context, fileType string, targetID, userID int, file domain.UploadedFile) (int, error) {
	var fid int
	err := r.pool.QueryRow(ctx, `
		INSERT INTO media_files (type, type_id, user_id, file_name, file_type, file_size)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id
	`, fileType, targetID, userID, file.FileName, file.ContentType, fmt.Sprintf("%d", file.Size)).Scan(&fid)
	return fid, err
}

func (r *ProjectRepo) DeleteMediaFile(ctx context.Context, fileID int, fileType string) (string, error) {
	var fname string
	_ = r.pool.QueryRow(ctx, `SELECT file_name FROM media_files WHERE id = $1 AND type = $2`, fileID, fileType).Scan(&fname)
	_, err := r.pool.Exec(ctx, `DELETE FROM media_files WHERE id = $1 AND type = $2`, fileID, fileType)
	return fname, err
}

func (r *ProjectRepo) buildTimelineFilter(viewer *auth.AuthUser, projectID, status, userFilter, clientFilter int) (string, []interface{}) {
	where := []string{"1=1"}
	args := []interface{}{}
	idx := 1
	if !viewer.IsAdmin() {
		if viewer.IsClient() {
			where = append(where, fmt.Sprintf("p.client_id = $%d", idx))
			args = append(args, viewer.ID)
			idx++
		} else {
			where = append(where, fmt.Sprintf("EXISTS (SELECT 1 FROM project_users pu WHERE pu.project_id = p.id AND pu.user_id = $%d)", idx))
			args = append(args, viewer.ID)
			idx++
		}
	}
	if projectID > 0 {
		where = append(where, fmt.Sprintf("p.id = $%d", idx))
		args = append(args, projectID)
		idx++
	}
	if status > 0 {
		where = append(where, fmt.Sprintf("p.status = $%d", idx))
		args = append(args, status)
		idx++
	}
	if clientFilter > 0 {
		where = append(where, fmt.Sprintf("p.client_id = $%d", idx))
		args = append(args, clientFilter)
		idx++
	}
	if userFilter > 0 {
		where = append(where, fmt.Sprintf("EXISTS (SELECT 1 FROM project_users pu2 WHERE pu2.project_id = p.id AND pu2.user_id = $%d)", idx))
		args = append(args, userFilter)
		idx++
	}
	return strings.Join(where, " AND "), args
}

func (r *ProjectRepo) ListProjectsForGantt(ctx context.Context, viewer *auth.AuthUser, projectID, status, userFilter, clientFilter int) ([]gantt_calendar.GanttItem, error) {
	whereClause, args := r.buildTimelineFilter(viewer, projectID, status, userFilter, clientFilter)
	rows, err := r.pool.Query(ctx, fmt.Sprintf(`
		SELECT p.id, p.title, TO_CHAR(p.starting_date, 'YYYY-MM-DD'), TO_CHAR(p.ending_date, 'YYYY-MM-DD'), p.status
		FROM projects p WHERE %s ORDER BY p.starting_date ASC
	`, whereClause), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []gantt_calendar.GanttItem
	for rows.Next() {
		var id, st int
		var title, start, end string
		if rows.Scan(&id, &title, &start, &end, &st) == nil {
			prog := 0
			if st == 2 {
				prog = 50
			} else if st == 3 {
				prog = 100
			}
			items = append(items, gantt_calendar.GanttItem{
				ID:        fmt.Sprintf("p_%d", id),
				RawID:     id,
				Name:      title,
				Start:     start,
				End:       end,
				Progress:  prog,
				IsProject: true,
				Status:    st,
			})
		}
	}
	return items, nil
}

func (r *ProjectRepo) ListProjectsForCalendar(ctx context.Context, viewer *auth.AuthUser, projectID, status, userFilter, clientFilter int) ([]gantt_calendar.CalendarEvent, error) {
	whereClause, args := r.buildTimelineFilter(viewer, projectID, status, userFilter, clientFilter)
	rows, err := r.pool.Query(ctx, fmt.Sprintf(`
		SELECT p.id, p.title, TO_CHAR(p.starting_date, 'YYYY-MM-DD'), TO_CHAR(p.ending_date, 'YYYY-MM-DD'), ps.class
		FROM projects p JOIN project_status ps ON ps.id = p.status WHERE %s
	`, whereClause), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []gantt_calendar.CalendarEvent
	for rows.Next() {
		var ev gantt_calendar.CalendarEvent
		if rows.Scan(&ev.ID, &ev.Title, &ev.Start, &ev.End, &ev.Class) == nil {
			ev.IsProject = true
			events = append(events, ev)
		}
	}
	return events, nil
}

func (r *ProjectRepo) UpdateProjectDates(ctx context.Context, projectID int, start, end string) error {
	_, err := r.pool.Exec(ctx, `UPDATE projects SET starting_date = $1, ending_date = $2 WHERE id = $3`, start, end, projectID)
	return err
}

func (r *ProjectRepo) GetProjectStatusStats(ctx context.Context, viewer *auth.AuthUser) ([]dashboard.StatusStat, int, int, error) {
	var pending, completed int
	if viewer.IsAdmin() {
		_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM projects WHERE status IN (1, 2)`).Scan(&pending)
		_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM projects WHERE status = 3`).Scan(&completed)
	} else if viewer.IsClient() {
		_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM projects WHERE status IN (1, 2) AND client_id = $1`, viewer.ID).Scan(&pending)
		_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM projects WHERE status = 3 AND client_id = $1`, viewer.ID).Scan(&completed)
	} else {
		_ = r.pool.QueryRow(ctx, `SELECT COUNT(p.id) FROM projects p JOIN project_users pu ON p.id = pu.project_id WHERE p.status IN (1, 2) AND pu.user_id = $1`, viewer.ID).Scan(&pending)
		_ = r.pool.QueryRow(ctx, `SELECT COUNT(p.id) FROM projects p JOIN project_users pu ON p.id = pu.project_id WHERE p.status = 3 AND pu.user_id = $1`, viewer.ID).Scan(&completed)
	}

	stats := []dashboard.StatusStat{}
	rows, err := r.pool.Query(ctx, `SELECT id, title, class FROM project_status ORDER BY id ASC`)
	if err != nil {
		return stats, pending, completed, err
	}
	defer rows.Close()
	for rows.Next() {
		var s dashboard.StatusStat
		if rows.Scan(&s.ID, &s.Title, &s.Class) == nil {
			if viewer.IsAdmin() {
				_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM projects WHERE status = $1`, s.ID).Scan(&s.Count)
			} else if viewer.IsClient() {
				_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM projects WHERE status = $1 AND client_id = $2`, s.ID, viewer.ID).Scan(&s.Count)
			} else {
				_ = r.pool.QueryRow(ctx, `SELECT COUNT(p.id) FROM projects p JOIN project_users pu ON p.id = pu.project_id WHERE p.status = $1 AND pu.user_id = $2`, s.ID, viewer.ID).Scan(&s.Count)
			}
			stats = append(stats, s)
		}
	}
	return stats, pending, completed, nil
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