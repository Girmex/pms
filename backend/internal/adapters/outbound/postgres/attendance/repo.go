package attendance

import (
	"context"
	"fmt"
	"strings"
	"time"

	"pms-backend/internal/adapters/outbound/postgres/common"
	"pms-backend/internal/domain"
	"pms-backend/internal/domain/attendance"
	"pms-backend/internal/domain/auth"

	"github.com/jackc/pgx/v5/pgxpool"
)

type AttendanceRepo struct {
	pool *pgxpool.Pool
}

func NewAttendanceRepo(pool *pgxpool.Pool) *AttendanceRepo {
	return &AttendanceRepo{pool: pool}
}

func (r *AttendanceRepo) FindOpenAttendanceID(ctx context.Context, userID int) (int, error) {
	var id int
	err := r.pool.QueryRow(ctx, `SELECT id FROM attendance WHERE user_id = $1 AND check_out IS NULL ORDER BY id DESC LIMIT 1`, userID).Scan(&id)
	return id, err
}

func (r *AttendanceRepo) CloseAttendance(ctx context.Context, id int) error {
	_, err := r.pool.Exec(ctx, `UPDATE attendance SET check_out = NOW() WHERE id = $1`, id)
	return err
}

func (r *AttendanceRepo) OpenAttendance(ctx context.Context, userID int) (int, error) {
	var id int
	err := r.pool.QueryRow(ctx, `INSERT INTO attendance (user_id, note, check_in) VALUES ($1, '', NOW()) RETURNING id`, userID).Scan(&id)
	return id, err
}

func (r *AttendanceRepo) ListAttendance(ctx context.Context, viewer *auth.AuthUser, userFilter int, fromDate, toDate, search string) ([]attendance.AttendanceRecord, error) {
	list, _, err := r.ListAttendancePaged(ctx, viewer, userFilter, fromDate, toDate, search, domain.PageQuery{All: true})
	return list, err
}

func (r *AttendanceRepo) ListAttendancePaged(ctx context.Context, viewer *auth.AuthUser, userFilter int, fromDate, toDate, search string, pq domain.PageQuery) ([]attendance.AttendanceRecord, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}
	idx := 1

	if !viewer.IsAdmin() {
		where = append(where, fmt.Sprintf("a.user_id = $%d", idx))
		args = append(args, viewer.ID)
		idx++
	} else if userFilter > 0 {
		where = append(where, fmt.Sprintf("a.user_id = $%d", idx))
		args = append(args, userFilter)
		idx++
	}
	if fromDate != "" {
		where = append(where, fmt.Sprintf("DATE(a.created) >= $%d", idx))
		args = append(args, fromDate)
		idx++
	}
	if toDate != "" {
		where = append(where, fmt.Sprintf("DATE(a.created) <= $%d", idx))
		args = append(args, toDate)
		idx++
	}
	if s := strings.TrimSpace(search); s != "" {
		where = append(where, fmt.Sprintf("(a.note ILIKE $%d OR TRIM(COALESCE(u.first_name,'') || ' ' || COALESCE(u.last_name,'')) ILIKE $%d)", idx, idx))
		args = append(args, "%"+s+"%")
		idx++
	}

	baseQuery := fmt.Sprintf(`
		SELECT a.id, a.user_id, TRIM(COALESCE(u.first_name,'') || ' ' || COALESCE(u.last_name,'')),
		       a.note, a.check_in, a.check_out, a.created
		FROM attendance a
		JOIN users u ON u.id = a.user_id
		WHERE %s
	`, strings.Join(where, " AND "))

	rows, total, err := common.QueryPaginated(ctx, r.pool, baseQuery, "ORDER BY a.id DESC", args, pq)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := []attendance.AttendanceRecord{}
	for rows.Next() {
		var rec attendance.AttendanceRecord
		if rows.Scan(&rec.ID, &rec.UserID, &rec.UserName, &rec.Note, &rec.CheckIn, &rec.CheckOut, &rec.Created) == nil {
			rec.TotalTime = "Running"
			if rec.CheckOut != nil {
				rec.TotalTime = formatDurationHuman(rec.CheckOut.Sub(rec.CheckIn))
			}
			list = append(list, rec)
		}
	}
	return list, total, nil
}

func (r *AttendanceRepo) CreateAttendance(ctx context.Context, userID int, note string, checkIn time.Time, checkOut *time.Time) (int, error) {
	var id int
	err := r.pool.QueryRow(ctx, `
		INSERT INTO attendance (user_id, note, check_in, check_out) VALUES ($1, $2, $3, $4) RETURNING id
	`, userID, note, checkIn, checkOut).Scan(&id)
	return id, err
}

func (r *AttendanceRepo) GetOwnerID(ctx context.Context, id int) (int, error) {
	var owner int
	err := r.pool.QueryRow(ctx, `SELECT user_id FROM attendance WHERE id = $1`, id).Scan(&owner)
	return owner, err
}

func (r *AttendanceRepo) UpdateAttendance(ctx context.Context, id, userID int, note string, checkIn, checkOut *time.Time) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE attendance SET user_id = $1, note = $2, check_in = COALESCE($3, check_in), check_out = $4 WHERE id = $5
	`, userID, note, checkIn, checkOut, id)
	return err
}

func (r *AttendanceRepo) DeleteAttendance(ctx context.Context, id, userID int, isAdmin bool) error {
	if isAdmin {
		_, err := r.pool.Exec(ctx, `DELETE FROM attendance WHERE id = $1`, id)
		return err
	}
	_, err := r.pool.Exec(ctx, `DELETE FROM attendance WHERE id = $1 AND user_id = $2`, id, userID)
	return err
}

func (r *AttendanceRepo) GetRunningForUser(ctx context.Context, userID int) (map[string]interface{}, error) {
	var attID int
	var checkIn time.Time
	err := r.pool.QueryRow(ctx, `SELECT id, check_in FROM attendance WHERE user_id = $1 AND check_out IS NULL ORDER BY id DESC LIMIT 1`, userID).Scan(&attID, &checkIn)
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"id": attID, "check_in": checkIn}, nil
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