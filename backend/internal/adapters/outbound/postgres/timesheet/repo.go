package timesheet

import (
	"context"
	"fmt"
	"strings"
	"time"

	"pms-backend/internal/adapters/outbound/postgres/common"
	"pms-backend/internal/domain"
	"pms-backend/internal/domain/auth"
	"pms-backend/internal/domain/timesheet"

	"github.com/jackc/pgx/v5/pgxpool"
)

type TimesheetRepo struct {
	pool *pgxpool.Pool
}

func NewTimesheetRepo(pool *pgxpool.Pool) *TimesheetRepo {
	return &TimesheetRepo{pool: pool}
}

func (r *TimesheetRepo) ListTimesheets(ctx context.Context, viewer *auth.AuthUser, userFilter, projectFilter, taskFilter int, search string) ([]timesheet.TimesheetEntry, error) {
	list, _, err := r.ListTimesheetsPaged(ctx, viewer, userFilter, projectFilter, taskFilter, "", "", search, domain.PageQuery{All: true})
	return list, err
}

func (r *TimesheetRepo) ListTimesheetsPaged(ctx context.Context, viewer *auth.AuthUser, userFilter, projectFilter, taskFilter int, fromDate, toDate, search string, pq domain.PageQuery) ([]timesheet.TimesheetEntry, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}
	idx := 1

	if !viewer.IsAdmin() {
		where = append(where, fmt.Sprintf("tm.user_id = $%d", idx))
		args = append(args, viewer.ID)
		idx++
	} else if userFilter > 0 {
		where = append(where, fmt.Sprintf("tm.user_id = $%d", idx))
		args = append(args, userFilter)
		idx++
	}
	if projectFilter > 0 {
		where = append(where, fmt.Sprintf("tm.project_id = $%d", idx))
		args = append(args, projectFilter)
		idx++
	}
	if taskFilter > 0 {
		where = append(where, fmt.Sprintf("tm.task_id = $%d", idx))
		args = append(args, taskFilter)
		idx++
	}
	if fromDate != "" {
		where = append(where, fmt.Sprintf("DATE(COALESCE(tm.starting_time, tm.created)) >= $%d", idx))
		args = append(args, fromDate)
		idx++
	}
	if toDate != "" {
		where = append(where, fmt.Sprintf("DATE(COALESCE(tm.starting_time, tm.created)) <= $%d", idx))
		args = append(args, toDate)
		idx++
	}
	if s := strings.TrimSpace(search); s != "" {
		where = append(where, fmt.Sprintf("(tm.note ILIKE $%d OR p.title ILIKE $%d OR t.title ILIKE $%d OR TRIM(COALESCE(u.first_name,'') || ' ' || COALESCE(u.last_name,'')) ILIKE $%d)", idx, idx, idx, idx))
		args = append(args, "%"+s+"%")
		idx++
	}

	baseQuery := fmt.Sprintf(`
		SELECT tm.id, tm.project_id, p.title, tm.task_id, t.title, tm.user_id,
		       TRIM(COALESCE(u.first_name,'') || ' ' || COALESCE(u.last_name,'')),
		       tm.note, tm.starting_time, tm.ending_time, tm.created
		FROM timesheet tm
		JOIN projects p ON p.id = tm.project_id
		JOIN tasks t ON t.id = tm.task_id
		JOIN users u ON u.id = tm.user_id
		WHERE %s
	`, strings.Join(where, " AND "))

	rows, total, err := common.QueryPaginated(ctx, r.pool, baseQuery, "ORDER BY tm.id DESC", args, pq)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := []timesheet.TimesheetEntry{}
	for rows.Next() {
		var e timesheet.TimesheetEntry
		if rows.Scan(&e.ID, &e.ProjectID, &e.ProjectTitle, &e.TaskID, &e.TaskTitle, &e.UserID, &e.UserName, &e.Note, &e.StartingTime, &e.EndingTime, &e.Created) == nil {
			if e.StartingTime != nil && e.EndingTime != nil {
				e.TotalTime = formatDurationHuman(e.EndingTime.Sub(*e.StartingTime))
			} else if e.StartingTime != nil {
				e.TotalTime = "Running"
				e.IsRunning = true
			}
			list = append(list, e)
		}
	}
	return list, total, nil
}

func (r *TimesheetRepo) HasRunningTimer(ctx context.Context, taskID, userID int) (int, error) {
	var id int
	err := r.pool.QueryRow(ctx, `SELECT id FROM timesheet WHERE task_id = $1 AND user_id = $2 AND starting_time IS NOT NULL AND ending_time IS NULL`, taskID, userID).Scan(&id)
	return id, err
}

func (r *TimesheetRepo) CreateTimesheet(ctx context.Context, projectID, taskID, userID int, note string, startTime time.Time, endTime *time.Time) (int, error) {
	var id int
	err := r.pool.QueryRow(ctx, `
		INSERT INTO timesheet (project_id, task_id, user_id, note, starting_time, ending_time)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id
	`, projectID, taskID, userID, note, startTime, endTime).Scan(&id)
	return id, err
}

func (r *TimesheetRepo) GetOwnerID(ctx context.Context, id int) (int, error) {
	var owner int
	err := r.pool.QueryRow(ctx, `SELECT user_id FROM timesheet WHERE id = $1`, id).Scan(&owner)
	return owner, err
}

func (r *TimesheetRepo) UpdateTimesheet(ctx context.Context, id, projectID, taskID, userID int, note string, startTime, endTime *time.Time) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE timesheet SET project_id = $1, task_id = $2, user_id = $3, note = $4, starting_time = COALESCE($5, starting_time), ending_time = $6 WHERE id = $7
	`, projectID, taskID, userID, note, startTime, endTime, id)
	return err
}

func (r *TimesheetRepo) StopTimer(ctx context.Context, id, taskID, userID int, isAdmin bool, note string) error {
	if isAdmin {
		_, err := r.pool.Exec(ctx, `UPDATE timesheet SET ending_time = NOW(), note = $1 WHERE id = $2 AND task_id = $3`, note, id, taskID)
		return err
	}
	_, err := r.pool.Exec(ctx, `UPDATE timesheet SET ending_time = NOW(), note = $1 WHERE id = $2 AND task_id = $3 AND user_id = $4`, note, id, taskID, userID)
	return err
}

func (r *TimesheetRepo) DeleteTimesheet(ctx context.Context, id, userID int, isAdmin bool) error {
	if isAdmin {
		_, err := r.pool.Exec(ctx, `DELETE FROM timesheet WHERE id = $1`, id)
		return err
	}
	_, err := r.pool.Exec(ctx, `DELETE FROM timesheet WHERE id = $1 AND user_id = $2`, id, userID)
	return err
}

func (r *TimesheetRepo) GetActiveTimerForUser(ctx context.Context, userID int) (map[string]interface{}, error) {
	var timerID, taskID, projectID int
	var note string
	var startTime time.Time
	err := r.pool.QueryRow(ctx, `SELECT id, task_id, project_id, note, starting_time FROM timesheet WHERE user_id = $1 AND starting_time IS NOT NULL AND ending_time IS NULL ORDER BY id DESC LIMIT 1`, userID).Scan(&timerID, &taskID, &projectID, &note, &startTime)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"id": timerID, "task_id": taskID, "project_id": projectID, "note": note, "start_time": startTime}, nil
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