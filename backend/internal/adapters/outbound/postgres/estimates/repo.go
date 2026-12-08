package estimates

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	"pms-backend/internal/adapters/outbound/postgres/common"
	"pms-backend/internal/domain"
	"pms-backend/internal/domain/auth"
	"pms-backend/internal/domain/estimates"
	"pms-backend/internal/domain/invoices"
	"pms-backend/internal/domain/products_taxes"
	"pms-backend/internal/ports"

	"github.com/jackc/pgx/v5/pgxpool"
)

type EstimateRepo struct {
	pool       *pgxpool.Pool
	productTax ports.ProductTaxRepository
	settings   ports.SettingsRepository
}

func NewEstimateRepo(pool *pgxpool.Pool, productTax ports.ProductTaxRepository, settings ports.SettingsRepository) *EstimateRepo {
	return &EstimateRepo{pool: pool, productTax: productTax, settings: settings}
}

func parseBOQLineItems(raw []byte) ([]estimates.BOQLineItem, float64) {
	items := []estimates.BOQLineItem{}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &items)
	}
	costSum := 0.0
	for i := range items {
		items[i].LineCost = math.Round(items[i].Quantity*items[i].UnitCost*100) / 100
		items[i].LineTotal = math.Round(items[i].Quantity*items[i].UnitPrice*100) / 100
		costSum += items[i].LineCost
	}
	return items, math.Round(costSum*100) / 100
}

func computeDocumentFinancials(amount, overheadPct, retentionPct float64, taxIDs []int, taxMap map[int]products_taxes.Tax) (overheadAmt float64, taxes []estimates.DocumentTaxLine, totalTax float64, finalTotal float64, retentionAmt float64, payableTotal float64) {
	overheadAmt = math.Round(amount*overheadPct) / 100
	taxableBase := amount + overheadAmt
	taxes = []estimates.DocumentTaxLine{}
	for _, tid := range taxIDs {
		if t, ok := taxMap[tid]; ok {
			amt := taxableBase * t.Tax / 100.0
			totalTax += amt
			taxes = append(taxes, estimates.DocumentTaxLine{ID: t.ID, Title: t.Title, Tax: t.Tax, TaxAmount: amt})
		}
	}
	finalTotal = math.Round(taxableBase + totalTax)
	retentionAmt = math.Round(finalTotal * retentionPct / 100.0)
	payableTotal = finalTotal - retentionAmt
	if payableTotal < 0 {
		payableTotal = 0
	}
	return
}

func (r *EstimateRepo) ListEstimates(ctx context.Context, viewer *auth.AuthUser, toID int, statusStr, search string) ([]estimates.Estimate, error) {
	list, _, err := r.ListEstimatesPaged(ctx, viewer, toID, 0, 0, statusStr, search, "", "", domain.PageQuery{All: true})
	return list, err
}

func (r *EstimateRepo) ListEstimatesPaged(ctx context.Context, viewer *auth.AuthUser, toID, leadID, projectID int, statusStr, search, fromDate, toDate string, pq domain.PageQuery) ([]estimates.Estimate, int, error) {
	where := []string{"i.type = 'estimate'"}
	args := []interface{}{}
	idx := 1

	if viewer.IsClient() {
		where = append(where, fmt.Sprintf("i.to_id = $%d AND i.status != 0", idx))
		args = append(args, viewer.ID)
		idx++
	} else {
		if toID > 0 {
			where = append(where, fmt.Sprintf("i.to_id = $%d", idx))
			args = append(args, toID)
			idx++
		}
		if leadID > 0 {
			where = append(where, fmt.Sprintf("i.lead_id = $%d", idx))
			args = append(args, leadID)
			idx++
		}
	}
	if projectID > 0 {
		where = append(where, fmt.Sprintf("i.project_id = $%d", idx))
		args = append(args, projectID)
		idx++
	}
	if statusStr != "" && statusStr != "none" {
		if st, err := strconv.Atoi(statusStr); err == nil {
			where = append(where, fmt.Sprintf("i.status = $%d", idx))
			args = append(args, st)
			idx++
		}
	}
	if fromDate != "" {
		where = append(where, fmt.Sprintf("i.invoice_date >= $%d", idx))
		args = append(args, fromDate)
		idx++
	}
	if toDate != "" {
		where = append(where, fmt.Sprintf("i.invoice_date <= $%d", idx))
		args = append(args, toDate)
		idx++
	}
	if s := strings.TrimSpace(search); s != "" {
		where = append(where, fmt.Sprintf("(TRIM(COALESCE(u.first_name,'') || ' ' || COALESCE(u.last_name,'')) ILIKE $%d OR COALESCE(l.company,'') ILIKE $%d OR i.note ILIKE $%d OR i.title ILIKE $%d OR COALESCE(p.title,'') ILIKE $%d OR ('EST-' || LPAD(i.id::text, 6, '0')) ILIKE $%d)", idx, idx, idx, idx, idx, idx))
		args = append(args, "%"+s+"%")
		idx++
	}

	baseQuery := fmt.Sprintf(`
		SELECT i.id, i.created_by, i.from_id, COALESCE(i.to_id, 0), i.lead_id, i.project_id, COALESCE(p.title, ''), COALESCE(i.title, ''),
		       i.products_id, i.line_items, i.overhead_pct, i.amount, i.note, i.status, i.tax,
		       TO_CHAR(i.invoice_date, 'YYYY-MM-DD'), TO_CHAR(i.due_date, 'YYYY-MM-DD'), i.created,
		       COALESCE(NULLIF(TRIM(COALESCE(u.first_name,'') || ' ' || COALESCE(u.last_name,'')), ''), COALESCE(l.company, ''), ''),
		       COALESCE(l.company, ''), COALESCE(l.email, ''), COALESCE(l.mobile, ''),
		       COALESCE(i.share_token, ''), COALESCE(i.lead_note, '')
		FROM invoices i
		LEFT JOIN users u ON u.id = i.to_id
		LEFT JOIN leads l ON l.id = i.lead_id
		LEFT JOIN projects p ON p.id = i.project_id
		WHERE %s
	`, strings.Join(where, " AND "))

	rows, total, err := common.QueryPaginated(ctx, r.pool, baseQuery, "ORDER BY i.id DESC", args, pq)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	taxMap, _ := r.productTax.GetTaxMap(ctx)
	list := []estimates.Estimate{}
	for rows.Next() {
		var e estimates.Estimate
		var productsCSV, taxCSV string
		var lineRaw []byte
		if rows.Scan(
			&e.ID, &e.CreatedBy, &e.FromID, &e.ToID, &e.LeadID, &e.ProjectID, &e.ProjectTitle, &e.Title,
			&productsCSV, &lineRaw, &e.OverheadPct, &e.Amount, &e.Note, &e.Status, &taxCSV,
			&e.EstimateDate, &e.DueDate, &e.Created,
			&e.ToUser, &e.LeadCompany, &e.LeadEmail, &e.LeadMobile, &e.ShareToken, &e.LeadNote,
		) == nil {
			e.EstimateID = fmt.Sprintf("EST-%06d", e.ID)
			e.ProductsID = parseCSVInts(productsCSV)
			e.TaxIDs = parseCSVInts(taxCSV)
			e.LineItems, e.InternalCost = parseBOQLineItems(lineRaw)
			ohAmt, _, _, finalTot, _, _ := computeDocumentFinancials(e.Amount, e.OverheadPct, 0, e.TaxIDs, taxMap)
			e.OverheadAmount = ohAmt
			e.FinalTotal = finalTot
			quotedPreTax := e.Amount + ohAmt
			e.EstimatedProfit = math.Round((quotedPreTax-e.InternalCost)*100) / 100
			if quotedPreTax > 0 {
				e.MarginPct = math.Round((e.EstimatedProfit/quotedPreTax)*10000) / 100
			}
			e.StatusLabel = "Draft"
			switch e.Status {
			case 1:
				if viewer.IsClient() {
					e.StatusLabel = "Received"
				} else {
					e.StatusLabel = "Sent"
				}
			case 2:
				e.StatusLabel = "Accepted"
			case 3:
				e.StatusLabel = "Rejected"
			}
			list = append(list, e)
		}
	}
	return list, total, nil
}

func (r *EstimateRepo) getEstimateDetailByWhere(ctx context.Context, whereClause string, arg interface{}) (*estimates.EstimateDetail, error) {
	var d estimates.EstimateDetail
	var productsCSV, taxCSV string
	var lineRaw []byte
	err := r.pool.QueryRow(ctx, `
		SELECT i.id, i.created_by, i.from_id, COALESCE(i.to_id, 0), i.lead_id, i.project_id, COALESCE(p.title, ''), COALESCE(i.title, ''),
		       i.products_id, i.line_items, i.overhead_pct, i.amount, i.note, i.status, i.tax,
		       TO_CHAR(i.invoice_date, 'YYYY-MM-DD'), TO_CHAR(i.due_date, 'YYYY-MM-DD'), i.created,
		       COALESCE(NULLIF(TRIM(COALESCE(u.first_name,'') || ' ' || COALESCE(u.last_name,'')), ''), COALESCE(l.company, ''), ''),
		       COALESCE(l.company, ''), COALESCE(l.email, ''), COALESCE(l.mobile, ''),
		       COALESCE(i.share_token, ''), COALESCE(i.lead_note, ''),
		       TRIM(COALESCE(uu.first_name,'') || ' ' || COALESCE(uu.last_name,''))
		FROM invoices i
		LEFT JOIN users u ON u.id = i.to_id
		LEFT JOIN leads l ON l.id = i.lead_id
		JOIN users uu ON uu.id = i.from_id
		LEFT JOIN projects p ON p.id = i.project_id
		WHERE `+whereClause+` AND i.type = 'estimate'
	`, arg).Scan(
		&d.ID, &d.CreatedBy, &d.FromID, &d.ToID, &d.LeadID, &d.ProjectID, &d.ProjectTitle, &d.Title,
		&productsCSV, &lineRaw, &d.OverheadPct, &d.Amount, &d.Note, &d.Status, &taxCSV,
		&d.EstimateDate, &d.DueDate, &d.Created,
		&d.ToUser, &d.LeadCompany, &d.LeadEmail, &d.LeadMobile, &d.ShareToken, &d.LeadNote, &d.FromUser,
	)
	if err != nil {
		return nil, err
	}
	d.EstimateID = fmt.Sprintf("EST-%06d", d.ID)
	d.ProductsID = parseCSVInts(productsCSV)
	d.TaxIDs = parseCSVInts(taxCSV)
	d.Products, _ = r.productTax.ListProductsByIDs(ctx, d.ProductsID)
	d.LineItems, d.InternalCost = parseBOQLineItems(lineRaw)

	taxMap, _ := r.productTax.GetTaxMap(ctx)
	ohAmt, taxes, totalTax, finalTot, _, _ := computeDocumentFinancials(d.Amount, d.OverheadPct, 0, d.TaxIDs, taxMap)
	d.OverheadAmount = ohAmt
	d.Taxes = taxes
	d.TotalTax = totalTax
	d.FinalTotal = finalTot
	quotedPreTax := d.Amount + ohAmt
	d.EstimatedProfit = math.Round((quotedPreTax-d.InternalCost)*100) / 100
	if quotedPreTax > 0 {
		d.MarginPct = math.Round((d.EstimatedProfit/quotedPreTax)*10000) / 100
	}
	d.EstimateFrom = r.settings.GetMap(ctx, fmt.Sprintf("company_%d", d.FromID))
	if d.ToID > 0 {
		d.EstimateTo = r.settings.GetMap(ctx, fmt.Sprintf("company_%d", d.ToID))
	} else if d.LeadID != nil && *d.LeadID > 0 {
		d.EstimateTo = map[string]interface{}{
			"company_name": d.LeadCompany,
			"email":        d.LeadEmail,
			"mobile":       d.LeadMobile,
		}
	}
	return &d, nil
}

func (r *EstimateRepo) GetEstimateDetail(ctx context.Context, id int) (*estimates.EstimateDetail, error) {
	return r.getEstimateDetailByWhere(ctx, "i.id = $1", id)
}

func (r *EstimateRepo) GetEstimateByShareToken(ctx context.Context, token string) (*estimates.EstimateDetail, error) {
	return r.getEstimateDetailByWhere(ctx, "i.share_token = $1 AND i.share_token <> ''", token)
}

func (r *EstimateRepo) CreateEstimate(ctx context.Context, createdBy int, amount float64, shareToken string, input estimates.SaveEstimateInput) (int, error) {
	lineBytes, _ := json.Marshal(input.LineItems)
	var id int
	err := r.pool.QueryRow(ctx, `
		INSERT INTO invoices (created_by, from_id, to_id, lead_id, project_id, title, type, products_id, line_items, overhead_pct, amount, note, status, tax, invoice_date, due_date, share_token)
		VALUES ($1, $2, $3, $4, $5, $6, 'estimate', $7, $8::jsonb, $9, $10, $11, $12, $13, $14, $15, $16) RETURNING id
	`, createdBy, createdBy, nullIntIfZero(input.ToID), nullIntIfZero(input.LeadID), nullIntIfZero(input.ProjectID), input.Title, joinInts(input.ProductsID), string(lineBytes), input.OverheadPct, amount, input.Note, input.Status, joinInts(input.Tax), input.EstimateDate, input.DueDate, shareToken).Scan(&id)
	return id, err
}

func (r *EstimateRepo) UpdateEstimate(ctx context.Context, amount float64, input estimates.SaveEstimateInput) error {
	lineBytes, _ := json.Marshal(input.LineItems)
	_, err := r.pool.Exec(ctx, `
		UPDATE invoices SET to_id = $1, lead_id = $2, project_id = $3, title = $4, products_id = $5, line_items = $6::jsonb, overhead_pct = $7, amount = $8, note = $9, status = $10, tax = $11, invoice_date = $12, due_date = $13
		WHERE id = $14 AND type = 'estimate'
	`, nullIntIfZero(input.ToID), nullIntIfZero(input.LeadID), nullIntIfZero(input.ProjectID), input.Title, joinInts(input.ProductsID), string(lineBytes), input.OverheadPct, amount, input.Note, input.Status, joinInts(input.Tax), input.EstimateDate, input.DueDate, input.UpdateID)
	return err
}

func (r *EstimateRepo) EnsureEstimateShareToken(ctx context.Context, id int, token string) (string, error) {
	var existing string
	if err := r.pool.QueryRow(ctx, `SELECT COALESCE(share_token, '') FROM invoices WHERE id = $1 AND type = 'estimate'`, id).Scan(&existing); err != nil {
		return "", err
	}
	if strings.TrimSpace(existing) != "" {
		return existing, nil
	}
	_, err := r.pool.Exec(ctx, `UPDATE invoices SET share_token = $1 WHERE id = $2 AND type = 'estimate'`, token, id)
	return token, err
}

func (r *EstimateRepo) RespondLeadEstimateByToken(ctx context.Context, token string, status int, leadNote string) (int, int, *int, error) {
	var id, fromID int
	var leadID *int
	err := r.pool.QueryRow(ctx, `
		UPDATE invoices SET status = $1, lead_note = $2
		WHERE share_token = $3 AND share_token <> '' AND type = 'estimate'
		RETURNING id, from_id, lead_id
	`, status, leadNote, token).Scan(&id, &fromID, &leadID)
	if err != nil {
		return 0, 0, nil, domain.ErrNotFound
	}
	if leadID != nil && *leadID > 0 {
		nextLeadStatus := "discussion"
		if status == 2 {
			nextLeadStatus = "won"
		}
		_, _ = r.pool.Exec(ctx, `UPDATE leads SET status = $1 WHERE id = $2`, nextLeadStatus, *leadID)
	}
	return id, fromID, leadID, nil
}

func (r *EstimateRepo) LinkLeadEstimatesToClient(ctx context.Context, leadID, clientUserID int) error {
	_, err := r.pool.Exec(ctx, `UPDATE invoices SET to_id = $1, lead_id = NULL WHERE lead_id = $2`, clientUserID, leadID)
	return err
}

func (r *EstimateRepo) DeleteEstimate(ctx context.Context, id int) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM invoices WHERE id = $1 AND type = 'estimate'`, id)
	return err
}

func (r *EstimateRepo) UpdateEstimateStatus(ctx context.Context, id, status int) (int, int, error) {
	var fromID, toID int
	if err := r.pool.QueryRow(ctx, `SELECT from_id, to_id FROM invoices WHERE id = $1 AND type = 'estimate'`, id).Scan(&fromID, &toID); err != nil {
		return 0, 0, domain.ErrNotFound
	}
	_, err := r.pool.Exec(ctx, `UPDATE invoices SET status = $1 WHERE id = $2`, status, id)
	return fromID, toID, err
}

func (r *EstimateRepo) ConvertEstimateToInvoice(ctx context.Context, id int) error {
	_, err := r.pool.Exec(ctx, `UPDATE invoices SET type = 'invoice', status = 0 WHERE id = $1`, id)
	return err
}

func (r *EstimateRepo) CreateMilestoneInvoice(ctx context.Context, createdBy, sourceEstimateID int, input invoices.SaveInvoiceInput, amount float64, milestonePct float64) (int, error) {
	lineBytes, _ := json.Marshal(input.LineItems)
	var id int
	err := r.pool.QueryRow(ctx, `
		INSERT INTO invoices (created_by, from_id, to_id, project_id, title, type, items_id, products_id, line_items, overhead_pct, retention_pct, milestone_pct, source_estimate_id, amount, note, status, tax, invoice_date, due_date)
		VALUES ($1, $2, $3, $4, $5, 'invoice', $6, $7, $8::jsonb, $9, $10, $11, $12, $13, $14, 0, $15, $16, $17) RETURNING id
	`, createdBy, createdBy, input.ToID, nullIntIfZero(input.ProjectID), input.Title, joinInts(input.ItemsID), joinInts(input.ProductsID), string(lineBytes), input.OverheadPct, input.RetentionPct, milestonePct, sourceEstimateID, amount, input.Note, joinInts(input.Tax), input.InvoiceDate, input.DueDate).Scan(&id)
	return id, err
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

func nullIntIfZero(v int) *int {
	if v <= 0 {
		return nil
	}
	return &v
}

func joinInts(ids []int) string {
	if len(ids) == 0 {
		return ""
	}
	strs := make([]string, 0, len(ids))
	seen := map[int]bool{}
	for _, id := range ids {
		if id <= 0 || seen[id] {
			continue
		}
		seen[id] = true
		strs = append(strs, strconv.Itoa(id))
	}
	return strings.Join(strs, ",")
}