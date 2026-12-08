package tasks

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"pms-backend/internal/adapters/outbound/postgres/common"
	"pms-backend/internal/domain"
	"pms-backend/internal/domain/auth"
	"pms-backend/internal/domain/dashboard"
	"pms-backend/internal/domain/gantt_calendar"
	"pms-backend/internal/domain/tasks"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TaskRepo struct {
	pool *pgxpool.Pool
}

func NewTaskRepo(pool *pgxpool.Pool) *TaskRepo {
	return &TaskRepo{pool: pool}
}

func (r *TaskRepo) ListTasks(ctx context.Context, viewer *auth.AuthUser, f tasks.TaskFilter) ([]tasks.Task, error) {
	list, _, err := r.ListTasksPaged(ctx, viewer, f, domain.PageQuery{All: true})
	return list, err
}

func (r *TaskRepo) ListTasksPaged(ctx context.Context, viewer *auth.AuthUser, f tasks.TaskFilter, pq domain.PageQuery) ([]tasks.Task, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}
	idx := 1

	if !viewer.IsAdmin() {
		if viewer.IsClient() {
			where = append(where, fmt.Sprintf("p.client_id = $%d", idx))
			args = append(args, viewer.ID)
			idx++
		} else {
			where = append(where, fmt.Sprintf("EXISTS (SELECT 1 FROM task_users tu WHERE tu.task_id = t.id AND tu.user_id = $%d)", idx))
			args = append(args, viewer.ID)
			idx++
		}
	}
	if f.ProjectID > 0 {
		where = append(where, fmt.Sprintf("t.project_id = $%d", idx))
		args = append(args, f.ProjectID)
		idx++
	}
	if f.Status > 0 {
		where = append(where, fmt.Sprintf("t.status = $%d", idx))
		args = append(args, f.Status)
		idx++
	}
	if f.Priority > 0 {
		where = append(where, fmt.Sprintf("t.priority = $%d", idx))
		args = append(args, f.Priority)
		idx++
	}
	if f.User > 0 {
		where = append(where, fmt.Sprintf("EXISTS (SELECT 1 FROM task_users tu2 WHERE tu2.task_id = t.id AND tu2.user_id = $%d)", idx))
		args = append(args, f.User)
		idx++
	}
	if f.UpcomingDays > 0 {
		today := time.Now().Format("2006-01-02")
		future := time.Now().AddDate(0, 0, f.UpcomingDays).Format("2006-01-02")
		where = append(where, fmt.Sprintf("t.starting_date >= $%d AND t.starting_date <= $%d", idx, idx+1))
		args = append(args, today, future)
		idx += 2
	}
	if f.Search != "" {
		where = append(where, fmt.Sprintf("(t.title ILIKE $%d OR t.description ILIKE $%d OR p.title ILIKE $%d)", idx, idx, idx))
		args = append(args, "%"+f.Search+"%")
		idx++
	}

	orderClause := "t.id DESC"
	switch f.SortBy {
	case "old":
		orderClause = "t.id ASC"
	case "name":
		orderClause = "t.title ASC"
	case "start":
		orderClause = "t.starting_date ASC NULLS LAST"
	case "due":
		orderClause = "t.due_date ASC"
	case "created":
		orderClause = "t.created DESC"
	}

	baseQuery := fmt.Sprintf(`
		SELECT t.id, t.project_id, p.title, t.created_by, t.title, t.description,
		       COALESCE(TO_CHAR(t.starting_date, 'YYYY-MM-DD'), TO_CHAR(t.due_date, 'YYYY-MM-DD')),
		       TO_CHAR(t.due_date, 'YYYY-MM-DD'),
		       t.priority, pr.title, pr.class,
		       t.status, ts.title, ts.class, t.created,
		       (SELECT COUNT(*) FROM messages m WHERE m.type = 'task_comment' AND m.to_id = t.id),
		       (SELECT COUNT(*) FROM media_files mf WHERE mf.type = 'task' AND mf.type_id = t.id),
		       EXISTS (SELECT 1 FROM timesheet tm WHERE tm.task_id = t.id AND tm.user_id = %d AND tm.starting_time IS NOT NULL AND tm.ending_time IS NULL)
		FROM tasks t
		JOIN projects p ON p.id = t.project_id
		JOIN priorities pr ON pr.id = t.priority
		JOIN task_status ts ON ts.id = t.status
		WHERE %s
	`, viewer.ID, strings.Join(where, " AND "))

	rows, total, err := common.QueryPaginated(ctx, r.pool, baseQuery, "ORDER BY "+orderClause, args, pq)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	tasksList := []tasks.Task{}
	now := time.Now().Truncate(24 * time.Hour)
	for rows.Next() {
		var t tasks.Task
		if rows.Scan(
			&t.ID, &t.ProjectID, &t.ProjectTitle, &t.CreatedBy, &t.Title, &t.Description,
			&t.StartingDate, &t.DueDate, &t.Priority, &t.PriorityTitle, &t.PriorityClass,
			&t.Status, &t.StatusTitle, &t.StatusClass, &t.Created,
			&t.CommentsCount, &t.FilesCount, &t.TimerRunning,
		) == nil {
			if dueDt, err := time.Parse("2006-01-02", t.DueDate); err == nil {
				diff := int(dueDt.Sub(now).Hours() / 24)
				if diff < 0 {
					t.DaysLeft = -diff
					t.DaysStatus = "Overdue"
				} else {
					t.DaysLeft = diff
					t.DaysStatus = "Left"
				}
			}
			tasksList = append(tasksList, t)
		}
	}
	for i := range tasksList {
		users, _ := r.ListTaskUsers(ctx, tasksList[i].ID)
		tasksList[i].Users = users
		for _, usr := range users {
			tasksList[i].UserIDs = append(tasksList[i].UserIDs, usr.ID)
		}
	}
	return tasksList, total, nil
}

func (r *TaskRepo) GetTaskByID(ctx context.Context, id, viewerID int) (*tasks.Task, error) {
	var t tasks.Task
	err := r.pool.QueryRow(ctx, `
		SELECT t.id, t.project_id, p.title, t.created_by, t.title, t.description,
		       COALESCE(TO_CHAR(t.starting_date, 'YYYY-MM-DD'), TO_CHAR(t.due_date, 'YYYY-MM-DD')),
		       TO_CHAR(t.due_date, 'YYYY-MM-DD'),
		       t.priority, pr.title, pr.class,
		       t.status, ts.title, ts.class, t.created,
		       (SELECT COUNT(*) FROM messages m WHERE m.type = 'task_comment' AND m.to_id = t.id),
		       (SELECT COUNT(*) FROM media_files mf WHERE mf.type = 'task' AND mf.type_id = t.id),
		       EXISTS (SELECT 1 FROM timesheet tm WHERE tm.task_id = t.id AND tm.user_id = $2 AND tm.starting_time IS NOT NULL AND tm.ending_time IS NULL)
		FROM tasks t
		JOIN projects p ON p.id = t.project_id
		JOIN priorities pr ON pr.id = t.priority
		JOIN task_status ts ON ts.id = t.status
		WHERE t.id = $1
	`, id, viewerID).Scan(
		&t.ID, &t.ProjectID, &t.ProjectTitle, &t.CreatedBy, &t.Title, &t.Description,
		&t.StartingDate, &t.DueDate, &t.Priority, &t.PriorityTitle, &t.PriorityClass,
		&t.Status, &t.StatusTitle, &t.StatusClass, &t.Created,
		&t.CommentsCount, &t.FilesCount, &t.TimerRunning,
	)
	if err != nil {
		return nil, err
	}
	t.Users, _ = r.ListTaskUsers(ctx, t.ID)
	for _, usr := range t.Users {
		t.UserIDs = append(t.UserIDs, usr.ID)
	}
	return &t, nil
}

func (r *TaskRepo) IsUserInTask(ctx context.Context, taskID, userID int) (bool, error) {
	var c int
	err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM task_users WHERE task_id = $1 AND user_id = $2`, taskID, userID).Scan(&c)
	return c > 0, err
}

func (r *TaskRepo) GetTaskProjectID(ctx context.Context, taskID int) (int, error) {
	var pid int
	err := r.pool.QueryRow(ctx, `SELECT project_id FROM tasks WHERE id = $1`, taskID).Scan(&pid)
	return pid, err
}

func (r *TaskRepo) ListTaskUsers(ctx context.Context, taskID int) ([]tasks.UserItem, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT u.id, u.email, u.active, COALESCE(u.first_name,''), COALESCE(u.last_name,''),
		       COALESCE(u.phone,''), COALESCE(u.profile,''), COALESCE(u.company,''), COALESCE(ug.group_id, 2)
		FROM task_users tu
		JOIN users u ON u.id = tu.user_id
		LEFT JOIN users_groups ug ON ug.user_id = u.id
		WHERE tu.task_id = $1
		ORDER BY u.id ASC
	`, taskID)
	if err != nil {
		return []tasks.UserItem{}, err
	}
	defer rows.Close()
	users := []tasks.UserItem{}
	for rows.Next() {
		var usr tasks.UserItem
		if rows.Scan(&usr.ID, &usr.Email, &usr.Active, &usr.FirstName, &usr.LastName, &usr.Phone, &usr.Profile, &usr.Company, &usr.GroupID) == nil {
			usr.FullName = strings.TrimSpace(usr.FirstName + " " + usr.LastName)
			usr.ShortName = makeShortName(usr.FirstName, usr.LastName)
			users = append(users, usr)
		}
	}
	return users, nil
}

func (r *TaskRepo) ListTaskStatuses(ctx context.Context) ([]tasks.StatusOption, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, title, class FROM task_status ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []tasks.StatusOption{}
	for rows.Next() {
		var s tasks.StatusOption
		if rows.Scan(&s.ID, &s.Title, &s.Class) == nil {
			out = append(out, s)
		}
	}
	return out, nil
}

func (r *TaskRepo) ListPriorities(ctx context.Context) ([]tasks.StatusOption, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, title, class FROM priorities ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []tasks.StatusOption{}
	for rows.Next() {
		var s tasks.StatusOption
		if rows.Scan(&s.ID, &s.Title, &s.Class) == nil {
			out = append(out, s)
		}
	}
	return out, nil
}

func (r *TaskRepo) CreateTask(ctx context.Context, createdBy int, input tasks.SaveTaskInput, assignedUsers []int) (int, error) {
	var taskID int
	err := r.pool.QueryRow(ctx, `
		INSERT INTO tasks (project_id, created_by, title, description, starting_date, due_date, priority, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id
	`, input.ProjectID, createdBy, input.Title, input.Description, input.StartingDate, input.DueDate, input.Priority, input.Status).Scan(&taskID)
	if err != nil {
		return 0, err
	}
	for _, uid := range assignedUsers {
		_, _ = r.pool.Exec(ctx, `INSERT INTO task_users (user_id, task_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, uid, taskID)
	}
	return taskID, nil
}

func (r *TaskRepo) UpdateTask(ctx context.Context, input tasks.SaveTaskInput, assignedUsers []int) (int, int, error) {
	var oldStatus, projID int
	if err := r.pool.QueryRow(ctx, `SELECT status, project_id FROM tasks WHERE id = $1`, input.UpdateID).Scan(&oldStatus, &projID); err != nil {
		return 0, 0, domain.ErrNotFound
	}
	if input.ProjectID > 0 {
		projID = input.ProjectID
	}
	_, err := r.pool.Exec(ctx, `
		UPDATE tasks SET project_id = $1, title = $2, description = $3, starting_date = $4, due_date = $5, priority = $6, status = $7
		WHERE id = $8
	`, projID, input.Title, input.Description, input.StartingDate, input.DueDate, input.Priority, input.Status, input.UpdateID)
	if err != nil {
		return 0, 0, err
	}
	_, _ = r.pool.Exec(ctx, `DELETE FROM task_users WHERE task_id = $1`, input.UpdateID)
	for _, uid := range assignedUsers {
		_, _ = r.pool.Exec(ctx, `INSERT INTO task_users (user_id, task_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, uid, input.UpdateID)
	}
	return oldStatus, projID, nil
}

func (r *TaskRepo) UpdateTaskStatus(ctx context.Context, taskID, newStatus int) (int, int, error) {
	var oldStatus, projID int
	if err := r.pool.QueryRow(ctx, `SELECT status, project_id FROM tasks WHERE id = $1`, taskID).Scan(&oldStatus, &projID); err != nil {
		return 0, 0, domain.ErrNotFound
	}
	_, err := r.pool.Exec(ctx, `UPDATE tasks SET status = $1 WHERE id = $2`, newStatus, taskID)
	return oldStatus, projID, err
}

func (r *TaskRepo) DeleteTaskCascade(ctx context.Context, taskID int) ([]string, error) {
	var files []string
	rows, err := r.pool.Query(ctx, `SELECT file_name FROM media_files WHERE type = 'task' AND type_id = $1`, taskID)
	if err == nil {
		for rows.Next() {
			var fn string
			if rows.Scan(&fn) == nil {
				files = append(files, fn)
			}
		}
		rows.Close()
	}
	_, _ = r.pool.Exec(ctx, `DELETE FROM media_files WHERE type = 'task' AND type_id = $1`, taskID)
	_, _ = r.pool.Exec(ctx, `DELETE FROM messages WHERE type = 'task_comment' AND to_id = $1`, taskID)
	_, _ = r.pool.Exec(ctx, `DELETE FROM notifications WHERE type IN ('new_task','task_status','task_file','task_comment') AND type_id = $1`, taskID)
	_, err = r.pool.Exec(ctx, `DELETE FROM tasks WHERE id = $1`, taskID)
	return files, err
}

func (r *TaskRepo) ListTasksForGantt(ctx context.Context, projectIDs []int) ([]gantt_calendar.GanttItem, error) {
	if len(projectIDs) == 0 {
		return nil, nil
	}
	rows, err := r.pool.Query(ctx, `
		SELECT t.id, t.project_id, t.title,
		       COALESCE(TO_CHAR(t.starting_date, 'YYYY-MM-DD'), TO_CHAR(t.due_date, 'YYYY-MM-DD')),
		       TO_CHAR(t.due_date, 'YYYY-MM-DD'), t.status
		FROM tasks t
		WHERE t.project_id = ANY($1)
		ORDER BY t.starting_date ASC NULLS LAST, t.id ASC
	`, projectIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []gantt_calendar.GanttItem
	for rows.Next() {
		var tid, pid, st int
		var title, start, end string
		if rows.Scan(&tid, &pid, &title, &start, &end, &st) == nil {
			prog := 0
			if st == 2 {
				prog = 50
			} else if st == 3 {
				prog = 80
			} else if st == 4 {
				prog = 100
			}
			items = append(items, gantt_calendar.GanttItem{
				ID:           strconv.Itoa(tid),
				RawID:        tid,
				ProjectID:    pid,
				Name:         title,
				Start:        start,
				End:          end,
				Progress:     prog,
				IsProject:    false,
				Dependencies: fmt.Sprintf("p_%d", pid),
				Status:       st,
			})
		}
	}
	return items, nil
}

func (r *TaskRepo) ListTasksForCalendar(ctx context.Context, projectIDs []int) ([]gantt_calendar.CalendarEvent, error) {
	if len(projectIDs) == 0 {
		return nil, nil
	}
	rows, err := r.pool.Query(ctx, `
		SELECT t.id, t.project_id, t.title,
		       COALESCE(TO_CHAR(t.starting_date, 'YYYY-MM-DD'), TO_CHAR(t.due_date, 'YYYY-MM-DD')),
		       TO_CHAR(t.due_date, 'YYYY-MM-DD'), ts.class
		FROM tasks t
		JOIN task_status ts ON ts.id = t.status
		WHERE t.project_id = ANY($1)
	`, projectIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []gantt_calendar.CalendarEvent
	for rows.Next() {
		var ev gantt_calendar.CalendarEvent
		if rows.Scan(&ev.ID, &ev.ProjectID, &ev.Title, &ev.Start, &ev.End, &ev.Class) == nil {
			ev.IsProject = false
			events = append(events, ev)
		}
	}
	return events, nil
}

func (r *TaskRepo) UpdateTaskDates(ctx context.Context, taskID int, start, due string) error {
	_, err := r.pool.Exec(ctx, `UPDATE tasks SET starting_date = $1, due_date = $2 WHERE id = $3`, start, due, taskID)
	return err
}

func (r *TaskRepo) GetTaskStatusStats(ctx context.Context, viewer *auth.AuthUser) ([]dashboard.StatusStat, int, int, error) {
	var pending, completed int
	if viewer.IsAdmin() {
		_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM tasks WHERE status IN (1, 2, 3)`).Scan(&pending)
		_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM tasks WHERE status = 4`).Scan(&completed)
	} else if viewer.IsClient() {
		_ = r.pool.QueryRow(ctx, `SELECT COUNT(t.id) FROM tasks t JOIN projects p ON t.project_id = p.id WHERE t.status IN (1, 2, 3) AND p.client_id = $1`, viewer.ID).Scan(&pending)
		_ = r.pool.QueryRow(ctx, `SELECT COUNT(t.id) FROM tasks t JOIN projects p ON t.project_id = p.id WHERE t.status = 4 AND p.client_id = $1`, viewer.ID).Scan(&completed)
	} else {
		_ = r.pool.QueryRow(ctx, `SELECT COUNT(t.id) FROM tasks t JOIN task_users tu ON t.id = tu.task_id WHERE t.status IN (1, 2, 3) AND tu.user_id = $1`, viewer.ID).Scan(&pending)
		_ = r.pool.QueryRow(ctx, `SELECT COUNT(t.id) FROM tasks t JOIN task_users tu ON t.id = tu.task_id WHERE t.status = 4 AND tu.user_id = $1`, viewer.ID).Scan(&completed)
	}

	stats := []dashboard.StatusStat{}
	rows, err := r.pool.Query(ctx, `SELECT id, title, class FROM task_status ORDER BY id ASC`)
	if err != nil {
		return stats, pending, completed, err
	}
	defer rows.Close()
	for rows.Next() {
		var s dashboard.StatusStat
		if rows.Scan(&s.ID, &s.Title, &s.Class) == nil {
			if viewer.IsAdmin() {
				_ = r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM tasks WHERE status = $1`, s.ID).Scan(&s.Count)
			} else if viewer.IsClient() {
				_ = r.pool.QueryRow(ctx, `SELECT COUNT(t.id) FROM tasks t JOIN projects p ON t.project_id = p.id WHERE t.status = $1 AND p.client_id = $2`, s.ID, viewer.ID).Scan(&s.Count)
			} else {
				_ = r.pool.QueryRow(ctx, `SELECT COUNT(t.id) FROM tasks t JOIN task_users tu ON t.id = tu.task_id WHERE t.status = $1 AND tu.user_id = $2`, s.ID, viewer.ID).Scan(&s.Count)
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