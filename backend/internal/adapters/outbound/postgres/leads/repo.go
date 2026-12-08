package leads

import (
	"context"
	"fmt"
	"strings"

	"pms-backend/internal/adapters/outbound/postgres/common"
	"pms-backend/internal/domain"
	"pms-backend/internal/domain/auth"
	"pms-backend/internal/domain/leads"

	"github.com/jackc/pgx/v5/pgxpool"
)

type LeadRepo struct {
	pool *pgxpool.Pool
}

func NewLeadRepo(pool *pgxpool.Pool) *LeadRepo {
	return &LeadRepo{pool: pool}
}

func (r *LeadRepo) ListLeads(ctx context.Context, viewer *auth.AuthUser, canViewAll bool, assignedFilter int, statusFilter, search string) ([]leads.Lead, error) {
	list, _, err := r.ListLeadsPaged(ctx, viewer, canViewAll, assignedFilter, statusFilter, "", "", search, domain.PageQuery{All: true})
	return list, err
}

func (r *LeadRepo) ListLeadsPaged(ctx context.Context, viewer *auth.AuthUser, canViewAll bool, assignedFilter int, statusFilter, fromDate, toDate, search string, pq domain.PageQuery) ([]leads.Lead, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}
	idx := 1

	if !viewer.IsAdmin() && !canViewAll {
		where = append(where, fmt.Sprintf("(l.assigned = $%d OR l.created_by = $%d)", idx, idx))
		args = append(args, viewer.ID)
		idx++
	}
	if assignedFilter > 0 {
		where = append(where, fmt.Sprintf("l.assigned = $%d", idx))
		args = append(args, assignedFilter)
		idx++
	}
	if statusFilter != "" {
		where = append(where, fmt.Sprintf("l.status = $%d", idx))
		args = append(args, statusFilter)
		idx++
	}
	if fromDate != "" {
		where = append(where, fmt.Sprintf("DATE(l.created) >= $%d", idx))
		args = append(args, fromDate)
		idx++
	}
	if toDate != "" {
		where = append(where, fmt.Sprintf("DATE(l.created) <= $%d", idx))
		args = append(args, toDate)
		idx++
	}
	if s := strings.TrimSpace(search); s != "" {
		where = append(where, fmt.Sprintf("(l.company ILIKE $%d OR l.email ILIKE $%d OR l.source ILIKE $%d OR l.mobile ILIKE $%d OR l.value ILIKE $%d OR TRIM(COALESCE(u.first_name,'') || ' ' || COALESCE(u.last_name,'')) ILIKE $%d)", idx, idx, idx, idx, idx, idx))
		args = append(args, "%"+s+"%")
		idx++
	}

	baseQuery := fmt.Sprintf(`
		SELECT l.id, l.created_by, l.company, l.value, l.source, l.email, l.mobile,
		       COALESCE(l.assigned, 0), TRIM(COALESCE(u.first_name,'') || ' ' || COALESCE(u.last_name,'')),
		       l.status, l.created
		FROM leads l
		LEFT JOIN users u ON u.id = l.assigned
		WHERE %s
	`, strings.Join(where, " AND "))

	rows, total, err := common.QueryPaginated(ctx, r.pool, baseQuery, "ORDER BY l.id DESC", args, pq)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := []leads.Lead{}
	for rows.Next() {
		var l leads.Lead
		if rows.Scan(&l.ID, &l.CreatedBy, &l.Company, &l.Value, &l.Source, &l.Email, &l.Mobile, &l.Assigned, &l.AssignedName, &l.Status, &l.Created) == nil {
			list = append(list, l)
		}
	}
	return list, total, nil
}

func (r *LeadRepo) GetLeadOwnerAndAssigned(ctx context.Context, id int) (int, int, error) {
	var createdBy, assigned int
	err := r.pool.QueryRow(ctx, `SELECT COALESCE(created_by, 0), COALESCE(assigned, 0) FROM leads WHERE id = $1`, id).Scan(&createdBy, &assigned)
	return createdBy, assigned, err
}

func (r *LeadRepo) CreateLead(ctx context.Context, createdBy, assigned int, input leads.SaveLeadInput) (int, error) {
	var id int
	err := r.pool.QueryRow(ctx, `
		INSERT INTO leads (created_by, company, value, source, email, mobile, assigned, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id
	`, createdBy, input.Company, input.Value, input.Source, input.Email, input.Mobile, assigned, input.Status).Scan(&id)
	return id, err
}

func (r *LeadRepo) UpdateLead(ctx context.Context, assigned int, input leads.SaveLeadInput) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE leads SET company = $1, value = $2, source = $3, email = $4, mobile = $5, assigned = $6, status = $7
		WHERE id = $8
	`, input.Company, input.Value, input.Source, input.Email, input.Mobile, assigned, input.Status, input.UpdateID)
	return err
}

func (r *LeadRepo) LinkEstimatesToClient(ctx context.Context, leadID, clientUserID int) error {
	_, err := r.pool.Exec(ctx, `UPDATE invoices SET to_id = $1, lead_id = NULL WHERE lead_id = $2`, clientUserID, leadID)
	return err
}

func (r *LeadRepo) DeleteLead(ctx context.Context, id int) error {
	_, _ = r.pool.Exec(ctx, `DELETE FROM notifications WHERE type = 'new_lead' AND type_id = $1`, id)
	_, err := r.pool.Exec(ctx, `DELETE FROM leads WHERE id = $1`, id)
	return err
}