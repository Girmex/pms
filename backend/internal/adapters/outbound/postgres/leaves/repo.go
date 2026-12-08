package leaves

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"pms-backend/internal/adapters/outbound/postgres/common"
	"pms-backend/internal/domain"
	"pms-backend/internal/domain/auth"
	"pms-backend/internal/domain/leaves"

	"github.com/jackc/pgx/v5/pgxpool"
)

type LeaveRepo struct {
	pool *pgxpool.Pool
}

func NewLeaveRepo(pool *pgxpool.Pool) *LeaveRepo {
	return &LeaveRepo{pool: pool}
}

func (r *LeaveRepo) ListLeaves(ctx context.Context, viewer *auth.AuthUser, userFilter int, search string) ([]leaves.LeaveRequest, error) {
	list, _, err := r.ListLeavesPaged(ctx, viewer, userFilter, "", "", "", search, domain.PageQuery{All: true})
	return list, err
}

func (r *LeaveRepo) ListLeavesPaged(ctx context.Context, viewer *auth.AuthUser, userFilter int, statusFilter, fromDate, toDate, search string, pq domain.PageQuery) ([]leaves.LeaveRequest, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}
	idx := 1

	if !viewer.IsAdmin() {
		where = append(where, fmt.Sprintf("l.user_id = $%d", idx))
		args = append(args, viewer.ID)
		idx++
	} else if userFilter > 0 {
		where = append(where, fmt.Sprintf("l.user_id = $%d", idx))
		args = append(args, userFilter)
		idx++
	}
	if statusFilter != "" && statusFilter != "none" {
		if st, err := strconv.Atoi(statusFilter); err == nil {
			where = append(where, fmt.Sprintf("l.status = $%d", idx))
			args = append(args, st)
			idx++
		}
	}
	if fromDate != "" {
		where = append(where, fmt.Sprintf("l.starting_date >= $%d", idx))
		args = append(args, fromDate)
		idx++
	}
	if toDate != "" {
		where = append(where, fmt.Sprintf("l.ending_date <= $%d", idx))
		args = append(args, toDate)
		idx++
	}
	if s := strings.TrimSpace(search); s != "" {
		where = append(where, fmt.Sprintf("(l.leave_reason ILIKE $%d OR TRIM(COALESCE(u.first_name,'') || ' ' || COALESCE(u.last_name,'')) ILIKE $%d)", idx, idx))
		args = append(args, "%"+s+"%")
		idx++
	}

	baseQuery := fmt.Sprintf(`
		SELECT l.id, l.leave_reason, l.user_id, TRIM(COALESCE(u.first_name,'') || ' ' || COALESCE(u.last_name,'')),
		       l.leave_days, TO_CHAR(l.starting_date, 'YYYY-MM-DD'), TO_CHAR(l.ending_date, 'YYYY-MM-DD'),
		       l.status, l.created
		FROM leaves l
		JOIN users u ON u.id = l.user_id
		WHERE %s
	`, strings.Join(where, " AND "))

	rows, total, err := common.QueryPaginated(ctx, r.pool, baseQuery, "ORDER BY l.id DESC", args, pq)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := []leaves.LeaveRequest{}
	for rows.Next() {
		var l leaves.LeaveRequest
		if rows.Scan(&l.ID, &l.LeaveReason, &l.UserID, &l.UserName, &l.LeaveDays, &l.StartingDate, &l.EndingDate, &l.Status, &l.Created) == nil {
			l.StatusLabel = "Pending"
			if l.Status == 1 {
				l.StatusLabel = "Approved"
			} else if l.Status == 2 {
				l.StatusLabel = "Rejected"
			}
			list = append(list, l)
		}
	}
	return list, total, nil
}

func (r *LeaveRepo) CreateLeave(ctx context.Context, userID, days int, start, end, reason string) (int, error) {
	var id int
	err := r.pool.QueryRow(ctx, `
		INSERT INTO leaves (leave_reason, user_id, leave_days, starting_date, ending_date, status)
		VALUES ($1, $2, $3, $4, $5, 0) RETURNING id
	`, reason, userID, days, start, end).Scan(&id)
	return id, err
}

func (r *LeaveRepo) GetOwnerAndStatus(ctx context.Context, id int) (int, int, error) {
	var owner, status int
	err := r.pool.QueryRow(ctx, `SELECT user_id, status FROM leaves WHERE id = $1`, id).Scan(&owner, &status)
	return owner, status, err
}

func (r *LeaveRepo) UpdateLeave(ctx context.Context, id, userID, days int, start, end, reason string, status int) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE leaves SET leave_reason = $1, user_id = $2, leave_days = $3, starting_date = $4, ending_date = $5, status = $6
		WHERE id = $7
	`, reason, userID, days, start, end, status, id)
	return err
}

func (r *LeaveRepo) DeleteLeave(ctx context.Context, id, userID int, isAdmin bool) error {
	if isAdmin {
		_, err := r.pool.Exec(ctx, `DELETE FROM leaves WHERE id = $1`, id)
		return err
	}
	_, err := r.pool.Exec(ctx, `DELETE FROM leaves WHERE id = $1 AND user_id = $2 AND status = 0`, id, userID)
	return err
}