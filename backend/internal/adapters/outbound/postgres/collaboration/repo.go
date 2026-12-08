package collaboration

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"pms-backend/internal/adapters/outbound/postgres/common"
	"pms-backend/internal/domain"
	"pms-backend/internal/domain/collaboration"

	"github.com/jackc/pgx/v5/pgxpool"
)

type CollaborationRepo struct {
	pool *pgxpool.Pool
}

func NewCollaborationRepo(pool *pgxpool.Pool) *CollaborationRepo {
	return &CollaborationRepo{pool: pool}
}

func (r *CollaborationRepo) ListTodos(ctx context.Context, userID int, filter, today string) ([]collaboration.TodoItem, error) {
	list, _, err := r.ListTodosPaged(ctx, userID, filter, today, "", domain.PageQuery{All: true})
	return list, err
}

func (r *CollaborationRepo) ListTodosPaged(ctx context.Context, userID int, filter, today, search string, pq domain.PageQuery) ([]collaboration.TodoItem, int, error) {
	where := []string{"user_id = $1"}
	args := []interface{}{userID}
	idx := 2
	switch strings.ToLower(strings.TrimSpace(filter)) {
	case "today":
		where = append(where, fmt.Sprintf("due_date = $%d", idx))
		args = append(args, today)
		idx++
	case "upcoming":
		where = append(where, fmt.Sprintf("due_date > $%d AND done = 0", idx))
		args = append(args, today)
		idx++
	case "finished":
		where = append(where, "done = 1")
	case "unfinished", "pending":
		where = append(where, "done = 0")
	case "overdue":
		where = append(where, fmt.Sprintf("due_date < $%d AND done = 0", idx))
		args = append(args, today)
		idx++
	}
	if search != "" {
		where = append(where, fmt.Sprintf("todo ILIKE $%d", idx))
		args = append(args, "%"+search+"%")
		idx++
	}

	baseQuery := fmt.Sprintf(`
		SELECT id, todo, COALESCE(TO_CHAR(due_date, 'YYYY-MM-DD'), ''), done, created
		FROM todo WHERE %s
	`, strings.Join(where, " AND "))

	rows, total, err := common.QueryPaginated(ctx, r.pool, baseQuery, "ORDER BY id DESC", args, pq)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	todayDt, _ := time.Parse("2006-01-02", today)
	list := []collaboration.TodoItem{}
	for rows.Next() {
		var it collaboration.TodoItem
		if rows.Scan(&it.ID, &it.Todo, &it.DueDate, &it.Done, &it.Created) == nil {
			if it.DueDate != "" {
				if dueDt, err := time.Parse("2006-01-02", it.DueDate); err == nil {
					diff := int(dueDt.Sub(todayDt).Hours() / 24)
					it.DaysCount = diff
					if it.Done == 1 {
						it.DaysStatus = "Completed"
					} else if diff < 0 {
						it.DaysStatus = "Overdue"
					} else if diff == 0 {
						it.DaysStatus = "Today"
					} else {
						it.DaysStatus = "Left"
					}
				}
			}
			list = append(list, it)
		}
	}
	return list, total, nil
}

func (r *CollaborationRepo) CreateTodo(ctx context.Context, userID int, text, dueDate string) (int, error) {
	var id int
	err := r.pool.QueryRow(ctx, `
		INSERT INTO todo (user_id, todo, due_date, done) VALUES ($1, $2, $3, 0) RETURNING id
	`, userID, text, dueDate).Scan(&id)
	return id, err
}

func (r *CollaborationRepo) UpdateTodo(ctx context.Context, id, userID int, text, dueDate string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE todo SET todo = $1, due_date = $2 WHERE id = $3 AND user_id = $4
	`, text, dueDate, id, userID)
	return err
}

func (r *CollaborationRepo) UpdateTodoStatus(ctx context.Context, id, userID, status int) error {
	_, err := r.pool.Exec(ctx, `UPDATE todo SET done = $1 WHERE id = $2 AND user_id = $3`, status, id, userID)
	return err
}

func (r *CollaborationRepo) DeleteTodo(ctx context.Context, id, userID int) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM todo WHERE id = $1 AND user_id = $2`, id, userID)
	return err
}

func (r *CollaborationRepo) ListNotes(ctx context.Context, userID int) ([]collaboration.Note, error) {
	list, _, err := r.ListNotesPaged(ctx, userID, "", domain.PageQuery{All: true})
	return list, err
}

func (r *CollaborationRepo) ListNotesPaged(ctx context.Context, userID int, search string, pq domain.PageQuery) ([]collaboration.Note, int, error) {
	where := []string{"user_id = $1"}
	args := []interface{}{userID}
	if search != "" {
		where = append(where, "description ILIKE $2")
		args = append(args, "%"+search+"%")
	}
	baseQuery := fmt.Sprintf(`SELECT id, description, created FROM notes WHERE %s`, strings.Join(where, " AND "))
	rows, total, err := common.QueryPaginated(ctx, r.pool, baseQuery, "ORDER BY id DESC", args, pq)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := []collaboration.Note{}
	for rows.Next() {
		var n collaboration.Note
		if rows.Scan(&n.ID, &n.Description, &n.Created) == nil {
			list = append(list, n)
		}
	}
	return list, total, nil
}

func (r *CollaborationRepo) CreateNote(ctx context.Context, userID int, description string) (int, error) {
	var id int
	err := r.pool.QueryRow(ctx, `INSERT INTO notes (user_id, description) VALUES ($1, $2) RETURNING id`, userID, description).Scan(&id)
	return id, err
}

func (r *CollaborationRepo) UpdateNote(ctx context.Context, id, userID int, description string) error {
	_, err := r.pool.Exec(ctx, `UPDATE notes SET description = $1 WHERE id = $2 AND user_id = $3`, description, id, userID)
	return err
}

func (r *CollaborationRepo) DeleteNote(ctx context.Context, id, userID int) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM notes WHERE id = $1 AND user_id = $2`, id, userID)
	return err
}

func (r *CollaborationRepo) CreateNotification(ctx context.Context, notifType string, typeID, fromID, toID int, text string) {
	if toID <= 0 {
		return
	}
	_, _ = r.pool.Exec(ctx, `
		INSERT INTO notifications (notification, type, type_id, from_id, to_id, is_read)
		VALUES ($1, $2, $3, $4, $5, 0)
	`, text, notifType, typeID, fromID, toID)
}

func (r *CollaborationRepo) MarkNotificationsRead(ctx context.Context, userID int, notifType string, typeID int) {
	_, _ = r.pool.Exec(ctx, `
		UPDATE notifications SET is_read = 1
		WHERE to_id = $1 AND type = $2 AND type_id = $3 AND is_read = 0
	`, userID, notifType, typeID)
}

func (r *CollaborationRepo) MarkAllNotificationsRead(ctx context.Context, userID int) error {
	_, err := r.pool.Exec(ctx, `UPDATE notifications SET is_read = 1 WHERE to_id = $1 AND is_read = 0`, userID)
	return err
}

func (r *CollaborationRepo) ListNotifications(ctx context.Context, userID int, onlyUnread bool, limit int) ([]collaboration.Notification, error) {
	pq := domain.PageQuery{All: true}
	if limit > 0 {
		pq = domain.PageQuery{Page: 1, PerPage: limit}
	}
	readFilter := ""
	if onlyUnread {
		readFilter = "0"
	}
	list, _, err := r.ListNotificationsPaged(ctx, userID, readFilter, "", "", pq)
	return list, err
}

func (r *CollaborationRepo) ListNotificationsPaged(ctx context.Context, userID int, readFilter, notifType, search string, pq domain.PageQuery) ([]collaboration.Notification, int, error) {
	where := []string{"n.to_id = $1"}
	args := []interface{}{userID}
	idx := 2
	if readFilter == "0" || readFilter == "unread" {
		where = append(where, "n.is_read = 0")
	} else if readFilter == "1" || readFilter == "read" {
		where = append(where, "n.is_read = 1")
	}
	if notifType != "" {
		where = append(where, fmt.Sprintf("n.type ILIKE $%d", idx))
		args = append(args, "%"+notifType+"%")
		idx++
	}
	if s := strings.TrimSpace(search); s != "" {
		where = append(where, fmt.Sprintf("(n.notification ILIKE $%d OR n.type ILIKE $%d OR TRIM(COALESCE(u.first_name,'') || ' ' || COALESCE(u.last_name,'')) ILIKE $%d)", idx, idx, idx))
		args = append(args, "%"+s+"%")
		idx++
	}

	baseQuery := fmt.Sprintf(`
		SELECT n.id, n.notification, n.type, n.type_id, n.from_id,
		       TRIM(COALESCE(u.first_name,'') || ' ' || COALESCE(u.last_name,'')),
		       COALESCE(u.profile,''), n.is_read, n.created
		FROM notifications n
		LEFT JOIN users u ON u.id = n.from_id
		WHERE %s
	`, strings.Join(where, " AND "))

	rows, total, err := common.QueryPaginated(ctx, r.pool, baseQuery, "ORDER BY n.id DESC", args, pq)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := []collaboration.Notification{}
	for rows.Next() {
		var n collaboration.Notification
		if rows.Scan(&n.ID, &n.Notification, &n.Type, &n.TypeID, &n.FromID, &n.FromName, &n.Profile, &n.IsRead, &n.Created) == nil {
			list = append(list, n)
		}
	}
	return list, total, nil
}

func (r *CollaborationRepo) DeleteNotification(ctx context.Context, id, userID int) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM notifications WHERE id = $1 AND to_id = $2`, id, userID)
	return err
}

func (r *CollaborationRepo) DeleteNotificationsByType(ctx context.Context, types []string, typeID int) {
	if len(types) == 0 {
		return
	}
	_, _ = r.pool.Exec(ctx, `DELETE FROM notifications WHERE type = ANY($1) AND type_id = $2`, types, typeID)
}

func (r *CollaborationRepo) ListBroadcasts(ctx context.Context, fromDate, toDate, search string) ([]collaboration.Broadcast, error) {
	list, _, err := r.ListBroadcastsPaged(ctx, fromDate, toDate, search, domain.PageQuery{All: true})
	return list, err
}

func (r *CollaborationRepo) ListBroadcastsPaged(ctx context.Context, fromDate, toDate, search string, pq domain.PageQuery) ([]collaboration.Broadcast, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}
	idx := 1
	if fromDate != "" {
		where = append(where, fmt.Sprintf("DATE(b.created) >= $%d", idx))
		args = append(args, fromDate)
		idx++
	}
	if toDate != "" {
		where = append(where, fmt.Sprintf("DATE(b.created) <= $%d", idx))
		args = append(args, toDate)
		idx++
	}
	if search != "" {
		where = append(where, fmt.Sprintf("(b.subject ILIKE $%d OR b.msg ILIKE $%d)", idx, idx))
		args = append(args, "%"+search+"%")
		idx++
	}

	baseQuery := fmt.Sprintf(`
		SELECT b.id, b.from_id, TRIM(COALESCE(u.first_name,'') || ' ' || COALESCE(u.last_name,'')),
		       b.to_whom, b.subject, b.msg, b.created
		FROM broadcast b
		JOIN users u ON u.id = b.from_id
		WHERE %s
	`, strings.Join(where, " AND "))

	rows, total, err := common.QueryPaginated(ctx, r.pool, baseQuery, "ORDER BY b.id DESC", args, pq)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := []collaboration.Broadcast{}
	for rows.Next() {
		var b collaboration.Broadcast
		var toRaw string
		if rows.Scan(&b.ID, &b.FromID, &b.FromUser, &toRaw, &b.Subject, &b.Msg, &b.Created) == nil {
			_ = json.Unmarshal([]byte(toRaw), &b.ToWhom)
			list = append(list, b)
		}
	}
	return list, total, nil
}

func (r *CollaborationRepo) CreateBroadcast(ctx context.Context, fromID int, toWhomJSON, subject, msg string) (int, error) {
	var id int
	err := r.pool.QueryRow(ctx, `
		INSERT INTO broadcast (from_id, to_whom, subject, msg) VALUES ($1, $2, $3, $4) RETURNING id
	`, fromID, toWhomJSON, subject, msg).Scan(&id)
	return id, err
}

func (r *CollaborationRepo) DeleteBroadcast(ctx context.Context, id int) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM broadcast WHERE id = $1`, id)
	return err
}
