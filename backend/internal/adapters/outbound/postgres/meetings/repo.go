package meetings

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"pms-backend/internal/adapters/outbound/postgres/common"
	"pms-backend/internal/domain"
	"pms-backend/internal/domain/auth"
	"pms-backend/internal/domain/meetings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type MeetingRepo struct {
	pool *pgxpool.Pool
}

func NewMeetingRepo(pool *pgxpool.Pool) *MeetingRepo {
	return &MeetingRepo{pool: pool}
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

func meetingStatusLabel(st int) string {
	switch st {
	case 1:
		return "Running"
	case 2:
		return "Ended"
	default:
		return "Scheduled"
	}
}

func (r *MeetingRepo) ListMeetings(ctx context.Context, viewer *auth.AuthUser, search string) ([]meetings.Meeting, error) {
	list, _, err := r.ListMeetingsPaged(ctx, viewer, "", "", "", search, domain.PageQuery{All: true})
	return list, err
}

func (r *MeetingRepo) ListMeetingsPaged(ctx context.Context, viewer *auth.AuthUser, statusFilter, fromDate, toDate, search string, pq domain.PageQuery) ([]meetings.Meeting, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}
	idx := 1

	if viewer != nil && !viewer.IsAdmin() {
		where = append(where, fmt.Sprintf("(m.created_by = $%d OR ',' || m.users || ',' LIKE $%d)", idx, idx+1))
		args = append(args, viewer.ID, fmt.Sprintf("%%,%d,%%", viewer.ID))
		idx += 2
	}
	if statusFilter != "" && statusFilter != "none" {
		if st, err := strconv.Atoi(statusFilter); err == nil {
			where = append(where, fmt.Sprintf("m.status = $%d", idx))
			args = append(args, st)
			idx++
		}
	}
	if fromDate != "" {
		where = append(where, fmt.Sprintf("DATE(m.starting_date_and_time) >= $%d", idx))
		args = append(args, fromDate)
		idx++
	}
	if toDate != "" {
		where = append(where, fmt.Sprintf("DATE(m.starting_date_and_time) <= $%d", idx))
		args = append(args, toDate)
		idx++
	}
	if s := strings.TrimSpace(search); s != "" {
		where = append(where, fmt.Sprintf("(m.title ILIKE $%d OR TRIM(COALESCE(u.first_name,'') || ' ' || COALESCE(u.last_name,'')) ILIKE $%d)", idx, idx))
		args = append(args, "%"+s+"%")
		idx++
	}

	baseQuery := fmt.Sprintf(`
		SELECT m.id, m.created_by, TRIM(COALESCE(u.first_name,'') || ' ' || COALESCE(u.last_name,'')),
		       m.title, m.duration, m.users, m.status, m.starting_date_and_time, m.created
		FROM meetings m
		JOIN users u ON u.id = m.created_by
		WHERE %s
	`, strings.Join(where, " AND "))

	rows, total, err := common.QueryPaginated(ctx, r.pool, baseQuery, "ORDER BY m.id DESC", args, pq)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := []meetings.Meeting{}
	for rows.Next() {
		var m meetings.Meeting
		var usersCSV string
		if rows.Scan(&m.ID, &m.CreatedBy, &m.CreatedUser, &m.Title, &m.Duration, &usersCSV, &m.Status, &m.StartingDateAndTime, &m.Created) == nil {
			m.Users = parseCSVInts(usersCSV)
			m.StatusLabel = meetingStatusLabel(m.Status)
			m.RoomName = fmt.Sprintf("timwork-%d-%s", m.ID, strings.ReplaceAll(strings.ToLower(m.Title), " ", "-"))
			list = append(list, m)
		}
	}
	return list, total, nil
}

func (r *MeetingRepo) GetMeetingByID(ctx context.Context, id int) (*meetings.Meeting, error) {
	var m meetings.Meeting
	var usersCSV string
	err := r.pool.QueryRow(ctx, `
		SELECT m.id, m.created_by, TRIM(COALESCE(u.first_name,'') || ' ' || COALESCE(u.last_name,'')),
		       m.title, m.duration, m.users, m.status, m.starting_date_and_time, m.created
		FROM meetings m
		JOIN users u ON u.id = m.created_by
		WHERE m.id = $1
	`, id).Scan(&m.ID, &m.CreatedBy, &m.CreatedUser, &m.Title, &m.Duration, &usersCSV, &m.Status, &m.StartingDateAndTime, &m.Created)
	if err != nil {
		return nil, err
	}
	m.Users = parseCSVInts(usersCSV)
	m.StatusLabel = meetingStatusLabel(m.Status)
	m.RoomName = fmt.Sprintf("timwork-%d-%s", m.ID, strings.ReplaceAll(strings.ToLower(m.Title), " ", "-"))
	return &m, nil
}

func (r *MeetingRepo) UpdateMeetingStatus(ctx context.Context, id, status int) error {
	_, err := r.pool.Exec(ctx, `UPDATE meetings SET status = $1 WHERE id = $2`, status, id)
	return err
}

func (r *MeetingRepo) CreateMeeting(ctx context.Context, createdBy int, title string, start time.Time, duration int, usersCSV string) (int, error) {
	var id int
	err := r.pool.QueryRow(ctx, `
		INSERT INTO meetings (created_by, title, starting_date_and_time, duration, users, status)
		VALUES ($1, $2, $3, $4, $5, 0) RETURNING id
	`, createdBy, title, start, duration, usersCSV).Scan(&id)
	return id, err
}

func (r *MeetingRepo) UpdateMeeting(ctx context.Context, id int, title string, start time.Time, duration int, usersCSV string, status int) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE meetings SET title = $1, starting_date_and_time = $2, duration = $3, users = $4, status = $5
		WHERE id = $6
	`, title, start, duration, usersCSV, status, id)
	return err
}

func (r *MeetingRepo) DeleteMeeting(ctx context.Context, id int) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM meetings WHERE id = $1`, id)
	return err
}
