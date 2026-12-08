package expenses

import (
	"context"
	"fmt"
	"strings"

	"pms-backend/internal/adapters/outbound/postgres/common"
	"pms-backend/internal/domain"
	"pms-backend/internal/domain/auth"
	"pms-backend/internal/domain/expenses"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ExpenseRepo struct {
	pool *pgxpool.Pool
}

func NewExpenseRepo(pool *pgxpool.Pool) *ExpenseRepo {
	return &ExpenseRepo{pool: pool}
}

func nullIntIfZero(v int) *int {
	if v <= 0 {
		return nil
	}
	return &v
}

func expenseStatusLabel(st int) string {
	switch st {
	case 1:
		return "Approved"
	case 2:
		return "Rejected"
	default:
		return "Pending"
	}
}

func (r *ExpenseRepo) ListExpenses(ctx context.Context, viewer *auth.AuthUser, teamID, clientID, projectID int, fromDate, toDate, search string) ([]expenses.Expense, error) {
	list, _, err := r.ListExpensesPaged(ctx, viewer, teamID, clientID, projectID, "", fromDate, toDate, search, domain.PageQuery{All: true})
	return list, err
}

func (r *ExpenseRepo) ListExpensesPaged(ctx context.Context, viewer *auth.AuthUser, teamID, clientID, projectID int, category, fromDate, toDate, search string, pq domain.PageQuery) ([]expenses.Expense, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}
	idx := 1

	if viewer != nil && !viewer.IsAdmin() {
		where = append(where, fmt.Sprintf("e.team_member_id = $%d", idx))
		args = append(args, viewer.ID)
		idx++
	} else if teamID > 0 {
		where = append(where, fmt.Sprintf("e.team_member_id = $%d", idx))
		args = append(args, teamID)
		idx++
	}
	if clientID > 0 {
		where = append(where, fmt.Sprintf("e.client_id = $%d", idx))
		args = append(args, clientID)
		idx++
	}
	if projectID > 0 {
		where = append(where, fmt.Sprintf("e.project_id = $%d", idx))
		args = append(args, projectID)
		idx++
	}
	if category != "" {
		where = append(where, fmt.Sprintf("LOWER(COALESCE(e.category, 'Material')) = LOWER($%d)", idx))
		args = append(args, category)
		idx++
	}
	if fromDate != "" {
		where = append(where, fmt.Sprintf("e.date >= $%d", idx))
		args = append(args, fromDate)
		idx++
	}
	if toDate != "" {
		where = append(where, fmt.Sprintf("e.date <= $%d", idx))
		args = append(args, toDate)
		idx++
	}
	if s := strings.TrimSpace(search); s != "" {
		where = append(where, fmt.Sprintf("(e.description ILIKE $%d OR e.category ILIKE $%d OR COALESCE(p.title,'') ILIKE $%d OR TRIM(COALESCE(tm.first_name,'') || ' ' || COALESCE(tm.last_name,'')) ILIKE $%d OR TRIM(COALESCE(cl.first_name,'') || ' ' || COALESCE(cl.last_name,'')) ILIKE $%d)", idx, idx, idx, idx, idx))
		args = append(args, "%"+s+"%")
		idx++
	}

	baseQuery := fmt.Sprintf(`
		SELECT e.id, e.description, TO_CHAR(e.date, 'YYYY-MM-DD'), COALESCE(e.amount, 0),
		       COALESCE(e.category, 'Material'), COALESCE(e.status, 1),
		       e.team_member_id, TRIM(COALESCE(tm.first_name,'') || ' ' || COALESCE(tm.last_name,'')),
		       e.client_id, TRIM(COALESCE(cl.first_name,'') || ' ' || COALESCE(cl.last_name,'')),
		       e.project_id, COALESCE(p.title, ''), COALESCE(e.receipt, ''), e.created
		FROM expenses e
		LEFT JOIN users tm ON tm.id = e.team_member_id
		LEFT JOIN users cl ON cl.id = e.client_id
		LEFT JOIN projects p ON p.id = e.project_id
		WHERE %s
	`, strings.Join(where, " AND "))

	rows, total, err := common.QueryPaginated(ctx, r.pool, baseQuery, "ORDER BY e.id DESC", args, pq)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := []expenses.Expense{}
	for rows.Next() {
		var e expenses.Expense
		if rows.Scan(&e.ID, &e.Description, &e.Date, &e.Amount, &e.Category, &e.Status,
			&e.TeamMemberID, &e.TeamMemberName, &e.ClientID, &e.ClientName,
			&e.ProjectID, &e.ProjectTitle, &e.Receipt, &e.Created) == nil {
			e.StatusLabel = expenseStatusLabel(e.Status)
			list = append(list, e)
		}
	}
	return list, total, nil
}

func (r *ExpenseRepo) CreateExpense(ctx context.Context, input expenses.SaveExpenseInput) (int, error) {
	cat := strings.TrimSpace(input.Category)
	if cat == "" {
		cat = "Material"
	}
	var id int
	err := r.pool.QueryRow(ctx, `
		INSERT INTO expenses (description, date, amount, category, status, team_member_id, client_id, project_id, receipt)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id
	`, input.Description, input.Date, input.Amount, cat, input.Status,
		nullIntIfZero(input.TeamMemberID), nullIntIfZero(input.ClientID), nullIntIfZero(input.ProjectID), input.Receipt).Scan(&id)
	return id, err
}

func (r *ExpenseRepo) GetExpenseOwnerAndStatus(ctx context.Context, id int) (int, int, error) {
	var ownerID, status int
	err := r.pool.QueryRow(ctx, `
		SELECT COALESCE(team_member_id, 0), COALESCE(status, 0) FROM expenses WHERE id = $1
	`, id).Scan(&ownerID, &status)
	if err != nil {
		return 0, 0, domain.ErrNotFound
	}
	return ownerID, status, nil
}

func (r *ExpenseRepo) UpdateExpense(ctx context.Context, input expenses.SaveExpenseInput) error {
	cat := strings.TrimSpace(input.Category)
	if cat == "" {
		cat = "Material"
	}
	_, err := r.pool.Exec(ctx, `
		UPDATE expenses SET description = $1, date = $2, amount = $3, category = $4, status = $5,
		       team_member_id = $6, client_id = $7, project_id = $8, receipt = $9
		WHERE id = $10
	`, input.Description, input.Date, input.Amount, cat, input.Status,
		nullIntIfZero(input.TeamMemberID), nullIntIfZero(input.ClientID), nullIntIfZero(input.ProjectID), input.Receipt, input.UpdateID)
	return err
}

func (r *ExpenseRepo) UpdateExpenseStatus(ctx context.Context, id, status int) (int, error) {
	var tid int
	if err := r.pool.QueryRow(ctx, `SELECT COALESCE(team_member_id, 0) FROM expenses WHERE id = $1`, id).Scan(&tid); err != nil {
		return 0, domain.ErrNotFound
	}
	_, err := r.pool.Exec(ctx, `UPDATE expenses SET status = $1 WHERE id = $2`, status, id)
	return tid, err
}

func (r *ExpenseRepo) DeleteExpense(ctx context.Context, id int) (string, error) {
	var rec string
	_ = r.pool.QueryRow(ctx, `SELECT COALESCE(receipt, '') FROM expenses WHERE id = $1`, id).Scan(&rec)
	_, err := r.pool.Exec(ctx, `DELETE FROM expenses WHERE id = $1`, id)
	return rec, err
}
