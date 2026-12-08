package invoices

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
	"pms-backend/internal/domain/invoices"
	"pms-backend/internal/domain/products_taxes"
	"pms-backend/internal/adapters/outbound/postgres/estimates"
	"pms-backend/internal/ports"

	"github.com/jackc/pgx/v5/pgxpool"
)

type InvoiceRepo struct {
	*estimates.EstimateRepo
	pool       *pgxpool.Pool
	productTax ports.ProductTaxRepository
	settings   ports.SettingsRepository
}

func NewInvoiceRepo(pool *pgxpool.Pool, productTax ports.ProductTaxRepository, settings ports.SettingsRepository) *InvoiceRepo {
	return &InvoiceRepo{
		EstimateRepo: estimates.NewEstimateRepo(pool, productTax, settings),
		pool:         pool,
		productTax:   productTax,
		settings:     settings,
	}
}

func parseBOQLineItems(raw []byte) ([]invoices.BOQLineItem, float64) {
	items := []invoices.BOQLineItem{}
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

func computeDocumentFinancials(amount, overheadPct, retentionPct float64, taxIDs []int, taxMap map[int]products_taxes.Tax) (overheadAmt float64, taxes []invoices.DocumentTaxLine, totalTax float64, finalTotal float64, retentionAmt float64, payableTotal float64) {
	overheadAmt = math.Round(amount*overheadPct) / 100
	taxableBase := amount + overheadAmt
	taxes = []invoices.DocumentTaxLine{}
	for _, tid := range taxIDs {
		if t, ok := taxMap[tid]; ok {
			amt := taxableBase * t.Tax / 100.0
			totalTax += amt
			taxes = append(taxes, invoices.DocumentTaxLine{ID: t.ID, Title: t.Title, Tax: t.Tax, TaxAmount: amt})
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

func (r *InvoiceRepo) ListInvoices(ctx context.Context, viewer *auth.AuthUser, toID, itemID int, statusStr, search string) ([]invoices.Invoice, error) {
	list, _, err := r.ListInvoicesPaged(ctx, viewer, toID, itemID, statusStr, search, "", "", domain.PageQuery{All: true})
	return list, err
}

func (r *InvoiceRepo) ListInvoicesPaged(ctx context.Context, viewer *auth.AuthUser, toID, itemID int, statusStr, search, fromDate, toDate string, pq domain.PageQuery) ([]invoices.Invoice, int, error) {
	where := []string{"i.type = 'invoice'"}
	args := []interface{}{}
	idx := 1

	if viewer.IsClient() {
		where = append(where, fmt.Sprintf("i.to_id = $%d", idx))
		args = append(args, viewer.ID)
		idx++
	} else if toID > 0 {
		where = append(where, fmt.Sprintf("i.to_id = $%d", idx))
		args = append(args, toID)
		idx++
	}
	if itemID > 0 {
		where = append(where, fmt.Sprintf("(',' || i.items_id || ',' LIKE $%d OR i.project_id = $%d)", idx, idx+1))
		args = append(args, fmt.Sprintf("%%,%d,%%", itemID), itemID)
		idx += 2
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
		where = append(where, fmt.Sprintf("(TRIM(COALESCE(u.first_name,'') || ' ' || COALESCE(u.last_name,'')) ILIKE $%d OR i.note ILIKE $%d OR i.title ILIKE $%d OR COALESCE(p.title,'') ILIKE $%d OR ('INV-' || LPAD(i.id::text, 6, '0')) ILIKE $%d)", idx, idx, idx, idx, idx))
		args = append(args, "%"+s+"%")
		idx++
	}

	baseQuery := fmt.Sprintf(`
		SELECT i.id, i.created_by, i.from_id, i.to_id, i.project_id, COALESCE(p.title, ''), COALESCE(i.title, ''),
		       i.items_id, i.products_id, i.line_items, i.overhead_pct, i.retention_pct, i.paid_amount, i.milestone_pct, i.source_estimate_id,
		       i.amount, i.note, i.status, i.tax,
		       TO_CHAR(i.invoice_date, 'YYYY-MM-DD'), TO_CHAR(i.due_date, 'YYYY-MM-DD'),
		       i.payment_type, COALESCE(TO_CHAR(i.payment_date, 'YYYY-MM-DD'), ''), COALESCE(i.receipt, ''), i.created,
		       TRIM(COALESCE(u.first_name,'') || ' ' || COALESCE(u.last_name,''))
		FROM invoices i
		JOIN users u ON u.id = i.to_id
		LEFT JOIN projects p ON p.id = i.project_id
		WHERE %s
	`, strings.Join(where, " AND "))

	rows, total, err := common.QueryPaginated(ctx, r.pool, baseQuery, "ORDER BY i.id DESC", args, pq)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	taxMap, _ := r.productTax.GetTaxMap(ctx)
	list := []invoices.Invoice{}
	for rows.Next() {
		var inv invoices.Invoice
		var itemsCSV, productsCSV, taxCSV string
		var lineRaw []byte
		if rows.Scan(&inv.ID, &inv.CreatedBy, &inv.FromID, &inv.ToID, &inv.ProjectID, &inv.ProjectTitle, &inv.Title, &itemsCSV, &productsCSV, &lineRaw, &inv.OverheadPct, &inv.RetentionPct, &inv.PaidAmount, &inv.MilestonePct, &inv.SourceEstimateID, &inv.Amount, &inv.Note, &inv.Status, &taxCSV, &inv.InvoiceDate, &inv.DueDate, &inv.PaymentType, &inv.PaymentDate, &inv.Receipt, &inv.Created, &inv.ToUser) == nil {
			inv.InvoiceID = fmt.Sprintf("INV-%06d", inv.ID)
			inv.ItemsID = parseCSVInts(itemsCSV)
			inv.ProductsID = parseCSVInts(productsCSV)
			inv.TaxIDs = parseCSVInts(taxCSV)
			inv.LineItems, inv.InternalCost = parseBOQLineItems(lineRaw)
			ohAmt, _, _, finalTot, retAmt, payable := computeDocumentFinancials(inv.Amount, inv.OverheadPct, inv.RetentionPct, inv.TaxIDs, taxMap)
			inv.OverheadAmount = ohAmt
			inv.FinalTotal = finalTot
			inv.RetentionAmount = retAmt
			inv.PayableTotal = payable
			if inv.Status == 1 && inv.PaidAmount <= 0 {
				inv.PaidAmount = payable
			}
			inv.BalanceDue = math.Max(0, math.Round((payable-inv.PaidAmount)*100)/100)
			inv.StatusLabel = "Due"
			if inv.Status == 1 {
				inv.StatusLabel = "Paid"
			} else if inv.PaidAmount > 0 && inv.BalanceDue > 0 {
				inv.StatusLabel = "Partial"
			} else if inv.Status == 2 || inv.Status == 3 {
				inv.StatusLabel = "Overdue"
			}
			list = append(list, inv)
		}
	}
	return list, total, nil
}

func (r *InvoiceRepo) ListPayments(ctx context.Context, viewer *auth.AuthUser, toID int, statusStr string) ([]invoices.Payment, error) {
	list, _, err := r.ListPaymentsPaged(ctx, viewer, toID, statusStr, "", "", "", "", domain.PageQuery{All: true})
	return list, err
}

func (r *InvoiceRepo) ListPaymentsPaged(ctx context.Context, viewer *auth.AuthUser, toID int, statusStr, search, paymentType, fromDate, toDate string, pq domain.PageQuery) ([]invoices.Payment, int, error) {
	where := []string{"i.type = 'invoice'", "i.payment_type != ''"}
	args := []interface{}{}
	idx := 1

	if viewer.IsClient() {
		where = append(where, fmt.Sprintf("i.to_id = $%d", idx))
		args = append(args, viewer.ID)
		idx++
	} else if toID > 0 {
		where = append(where, fmt.Sprintf("i.to_id = $%d", idx))
		args = append(args, toID)
		idx++
	}
	if statusStr != "" && statusStr != "none" {
		if st, err := strconv.Atoi(statusStr); err == nil {
			where = append(where, fmt.Sprintf("i.status = $%d", idx))
			args = append(args, st)
			idx++
		}
	}
	if paymentType != "" {
		where = append(where, fmt.Sprintf("LOWER(i.payment_type) = LOWER($%d)", idx))
		args = append(args, paymentType)
		idx++
	}
	if fromDate != "" {
		where = append(where, fmt.Sprintf("i.payment_date >= $%d", idx))
		args = append(args, fromDate)
		idx++
	}
	if toDate != "" {
		where = append(where, fmt.Sprintf("i.payment_date <= $%d", idx))
		args = append(args, toDate)
		idx++
	}
	if s := strings.TrimSpace(search); s != "" {
		where = append(where, fmt.Sprintf("(TRIM(COALESCE(u.first_name,'') || ' ' || COALESCE(u.last_name,'')) ILIKE $%d OR i.payment_type ILIKE $%d OR ('INV-' || LPAD(i.id::text, 6, '0')) ILIKE $%d)", idx, idx, idx))
		args = append(args, "%"+s+"%")
		idx++
	}

	baseQuery := fmt.Sprintf(`
		SELECT i.id, i.to_id, i.amount, i.overhead_pct, i.retention_pct, i.paid_amount, i.status, i.tax, i.payment_type,
		       COALESCE(TO_CHAR(i.payment_date, 'YYYY-MM-DD'), ''), COALESCE(i.receipt, ''),
		       TRIM(COALESCE(u.first_name,'') || ' ' || COALESCE(u.last_name,''))
		FROM invoices i
		JOIN users u ON u.id = i.to_id
		WHERE %s
	`, strings.Join(where, " AND "))

	rows, total, err := common.QueryPaginated(ctx, r.pool, baseQuery, "ORDER BY i.id DESC", args, pq)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	taxMap, _ := r.productTax.GetTaxMap(ctx)
	list := []invoices.Payment{}
	for rows.Next() {
		var p invoices.Payment
		var taxCSV string
		var baseAmt, ohPct, retPct, paidAmt float64
		if rows.Scan(&p.ID, &p.ToID, &baseAmt, &ohPct, &retPct, &paidAmt, &p.Status, &taxCSV, &p.PaymentType, &p.PaymentDate, &p.Receipt, &p.ToUser) == nil {
			p.InvoiceID = fmt.Sprintf("INV-%06d", p.ID)
			_, _, _, _, _, payable := computeDocumentFinancials(baseAmt, ohPct, retPct, parseCSVInts(taxCSV), taxMap)
			if paidAmt > 0 {
				p.Amount = paidAmt
			} else {
				p.Amount = payable
			}
			p.StatusLabel = "Pending"
			if p.Status == 1 {
				p.StatusLabel = "Paid"
			} else if p.Status == 3 {
				p.StatusLabel = "Rejected"
			}
			list = append(list, p)
		}
	}
	return list, total, nil
}

func (r *InvoiceRepo) GetInvoiceDetail(ctx context.Context, id int) (*invoices.InvoiceDetail, error) {
	var d invoices.InvoiceDetail
	var itemsCSV, productsCSV, taxCSV string
	var lineRaw []byte
	err := r.pool.QueryRow(ctx, `
		SELECT i.created_by, i.from_id, i.to_id, i.project_id, COALESCE(p.title, ''), COALESCE(i.title, ''),
		       i.items_id, i.products_id, i.line_items, i.overhead_pct, i.retention_pct, i.paid_amount, i.milestone_pct, i.source_estimate_id,
		       i.amount, i.note, i.status, i.tax,
		       TO_CHAR(i.invoice_date, 'YYYY-MM-DD'), TO_CHAR(i.due_date, 'YYYY-MM-DD'),
		       i.payment_type, COALESCE(TO_CHAR(i.payment_date, 'YYYY-MM-DD'), ''), COALESCE(i.receipt, ''), i.created,
		       TRIM(COALESCE(u.first_name,'') || ' ' || COALESCE(u.last_name,'')),
		       TRIM(COALESCE(uu.first_name,'') || ' ' || COALESCE(uu.last_name,''))
		FROM invoices i
		JOIN users u ON u.id = i.to_id
		JOIN users uu ON uu.id = i.from_id
		LEFT JOIN projects p ON p.id = i.project_id
		WHERE i.id = $1 AND i.type = 'invoice'
	`, id).Scan(&d.CreatedBy, &d.FromID, &d.ToID, &d.ProjectID, &d.ProjectTitle, &d.Title, &itemsCSV, &productsCSV, &lineRaw, &d.OverheadPct, &d.RetentionPct, &d.PaidAmount, &d.MilestonePct, &d.SourceEstimateID, &d.Amount, &d.Note, &d.Status, &taxCSV, &d.InvoiceDate, &d.DueDate, &d.PaymentType, &d.PaymentDate, &d.Receipt, &d.Created, &d.ToUser, &d.FromUser)
	if err != nil {
		return nil, err
	}
	d.ID = id
	d.InvoiceID = fmt.Sprintf("INV-%06d", id)
	d.ItemsID = parseCSVInts(itemsCSV)
	d.ProductsID = parseCSVInts(productsCSV)
	d.TaxIDs = parseCSVInts(taxCSV)
	d.LineItems, d.InternalCost = parseBOQLineItems(lineRaw)

	d.Items = []invoices.DocumentProjectItem{}
	if len(d.ItemsID) > 0 {
		pRows, pErr := r.pool.Query(ctx, `SELECT id, title, COALESCE(budget, 0) FROM projects WHERE id = ANY($1)`, d.ItemsID)
		if pErr == nil {
			for pRows.Next() {
				var it invoices.DocumentProjectItem
				if pRows.Scan(&it.ID, &it.Title, &it.Budget) == nil {
					d.Items = append(d.Items, it)
				}
			}
			pRows.Close()
		}
	}
	d.Products, _ = r.productTax.ListProductsByIDs(ctx, d.ProductsID)

	taxMap, _ := r.productTax.GetTaxMap(ctx)
	ohAmt, taxes, totalTax, finalTot, retAmt, payable := computeDocumentFinancials(d.Amount, d.OverheadPct, d.RetentionPct, d.TaxIDs, taxMap)
	d.OverheadAmount = ohAmt
	d.Taxes = taxes
	d.TotalTax = totalTax
	d.FinalTotal = finalTot
	d.RetentionAmount = retAmt
	d.PayableTotal = payable
	if d.Status == 1 && d.PaidAmount <= 0 {
		d.PaidAmount = payable
	}
	d.BalanceDue = math.Max(0, math.Round((payable-d.PaidAmount)*100)/100)
	d.StatusLabel = "Due"
	if d.Status == 1 {
		d.StatusLabel = "Paid"
	} else if d.PaidAmount > 0 && d.BalanceDue > 0 {
		d.StatusLabel = "Partial"
	} else if d.Status == 2 || d.Status == 3 {
		d.StatusLabel = "Overdue"
	}
	d.InvoiceFrom = r.settings.GetMap(ctx, fmt.Sprintf("company_%d", d.FromID))
	d.InvoiceTo = r.settings.GetMap(ctx, fmt.Sprintf("company_%d", d.ToID))

	paymentCfg := r.settings.GetMap(ctx, "payment")
	chapaSecret, _ := paymentCfg["chapa_secret_key"].(string)
	telebirrAppID, _ := paymentCfg["telebirr_app_id"].(string)
	telebirrShortCode, _ := paymentCfg["telebirr_short_code"].(string)
	d.PaymentConfig = map[string]interface{}{
		"chapa_enabled":          chapaSecret != "",
		"chapa_public_key":       paymentCfg["chapa_public_key"],
		"telebirr_enabled":       telebirrAppID != "" || telebirrShortCode != "",
		"telebirr_short_code":    telebirrShortCode,
		"telebirr_merchant_name": paymentCfg["telebirr_merchant_name"],
		"offline_bank_transfer":  paymentCfg["offline_bank_transfer"],
		"bank_details":           paymentCfg["bank_details"],
	}
	return &d, nil
}

func (r *InvoiceRepo) SumProjectBudgets(ctx context.Context, ids []int) (float64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	var sum float64
	err := r.pool.QueryRow(ctx, `SELECT COALESCE(SUM(budget), 0) FROM projects WHERE id = ANY($1)`, ids).Scan(&sum)
	return sum, err
}

func (r *InvoiceRepo) CreateInvoice(ctx context.Context, createdBy int, amount float64, payType string, payDate *string, input invoices.SaveInvoiceInput) (int, error) {
	lineBytes, _ := json.Marshal(input.LineItems)
	var id int
	err := r.pool.QueryRow(ctx, `
		INSERT INTO invoices (created_by, from_id, to_id, project_id, title, type, items_id, products_id, line_items, overhead_pct, retention_pct, amount, note, status, tax, invoice_date, due_date, payment_type, payment_date)
		VALUES ($1, $2, $3, $4, $5, 'invoice', $6, $7, $8::jsonb, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18) RETURNING id
	`, createdBy, createdBy, input.ToID, nullIntIfZero(input.ProjectID), input.Title, joinInts(input.ItemsID), joinInts(input.ProductsID), string(lineBytes), input.OverheadPct, input.RetentionPct, amount, input.Note, input.Status, joinInts(input.Tax), input.InvoiceDate, input.DueDate, payType, payDate).Scan(&id)
	return id, err
}

func (r *InvoiceRepo) UpdateInvoice(ctx context.Context, amount float64, input invoices.SaveInvoiceInput) error {
	lineBytes, _ := json.Marshal(input.LineItems)
	_, err := r.pool.Exec(ctx, `
		UPDATE invoices SET to_id = $1, project_id = $2, title = $3, items_id = $4, products_id = $5, line_items = $6::jsonb, overhead_pct = $7, retention_pct = $8, amount = $9, note = $10, status = $11, tax = $12, invoice_date = $13, due_date = $14
		WHERE id = $15 AND type = 'invoice'
	`, input.ToID, nullIntIfZero(input.ProjectID), input.Title, joinInts(input.ItemsID), joinInts(input.ProductsID), string(lineBytes), input.OverheadPct, input.RetentionPct, amount, input.Note, input.Status, joinInts(input.Tax), input.InvoiceDate, input.DueDate, input.UpdateID)
	return err
}

func (r *InvoiceRepo) DeleteInvoice(ctx context.Context, id int) (string, error) {
	var rec *string
	_ = r.pool.QueryRow(ctx, `SELECT receipt FROM invoices WHERE id = $1`, id).Scan(&rec)
	_, err := r.pool.Exec(ctx, `DELETE FROM invoices WHERE id = $1 AND type = 'invoice'`, id)
	if rec != nil {
		return *rec, err
	}
	return "", err
}

func (r *InvoiceRepo) ConvertInvoiceToEstimate(ctx context.Context, id int) error {
	_, err := r.pool.Exec(ctx, `UPDATE invoices SET type = 'estimate', status = 1 WHERE id = $1`, id)
	return err
}

func (r *InvoiceRepo) RecordBankTransfer(ctx context.Context, invoiceID int, payDate, receiptFile string) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE invoices SET status = 0, payment_type = 'Bank Transfer', payment_date = $1, receipt = $2 WHERE id = $3
	`, payDate, receiptFile, invoiceID)
	return err
}

func (r *InvoiceRepo) RecordDirectPayment(ctx context.Context, invoiceID int, paymentType, payDate string, paidAmount float64) error {
	d, err := r.GetInvoiceDetail(ctx, invoiceID)
	if err != nil {
		return err
	}
	newPaid := d.PayableTotal
	newStatus := 1
	if paidAmount > 0 {
		newPaid = math.Min(d.PayableTotal, d.PaidAmount+paidAmount)
		if newPaid < d.PayableTotal-0.01 {
			newStatus = 0
		} else {
			newPaid = d.PayableTotal
		}
	}
	_, err = r.pool.Exec(ctx, `
		UPDATE invoices SET status = $1, payment_type = $2, payment_date = $3, paid_amount = $4 WHERE id = $5
	`, newStatus, paymentType, payDate, newPaid, invoiceID)
	return err
}

func (r *InvoiceRepo) UpdateInvoiceBankApproval(ctx context.Context, invoiceID, status int) (int, error) {
	var toID int
	if err := r.pool.QueryRow(ctx, `SELECT to_id FROM invoices WHERE id = $1`, invoiceID).Scan(&toID); err != nil {
		return 0, domain.ErrNotFound
	}
	if status == 1 {
		if d, err := r.GetInvoiceDetail(ctx, invoiceID); err == nil {
			_, err = r.pool.Exec(ctx, `UPDATE invoices SET status = 1, paid_amount = $1 WHERE id = $2`, d.PayableTotal, invoiceID)
			return toID, err
		}
	}
	_, err := r.pool.Exec(ctx, `UPDATE invoices SET status = $1 WHERE id = $2`, status, invoiceID)
	return toID, err
}

func (r *InvoiceRepo) GetInvoiceSummary(ctx context.Context, viewer *auth.AuthUser) (float64, float64, error) {
	query := `SELECT amount, overhead_pct, retention_pct, paid_amount, tax, status FROM invoices WHERE type = 'invoice'`
	args := []interface{}{}
	if viewer.IsClient() {
		query += ` AND to_id = $1`
		args = append(args, viewer.ID)
	}
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return 0, 0, err
	}
	defer rows.Close()

	taxMap, _ := r.productTax.GetTaxMap(ctx)
	var due, paid float64
	for rows.Next() {
		var amount, ohPct, retPct, paidAmt float64
		var taxCSV string
		var status int
		if rows.Scan(&amount, &ohPct, &retPct, &paidAmt, &taxCSV, &status) == nil {
			_, _, _, _, _, payable := computeDocumentFinancials(amount, ohPct, retPct, parseCSVInts(taxCSV), taxMap)
			if status == 1 {
				if paidAmt > 0 {
					paid += paidAmt
				} else {
					paid += payable
				}
			} else {
				paid += paidAmt
				rem := payable - paidAmt
				if rem > 0 {
					due += rem
				}
			}
		}
	}
	return due, paid, nil
}

func (r *InvoiceRepo) GetProjectCostSummary(ctx context.Context, projectID int) (*invoices.ProjectCostSummary, error) {
	var out invoices.ProjectCostSummary
	err := r.pool.QueryRow(ctx, `SELECT id, title, COALESCE(budget, 0) FROM projects WHERE id = $1`, projectID).
		Scan(&out.ProjectID, &out.ProjectTitle, &out.ContractBudget)
	if err != nil {
		return nil, err
	}

	taxMap, _ := r.productTax.GetTaxMap(ctx)
	rows, err := r.pool.Query(ctx, `
		SELECT type, status, amount, overhead_pct, retention_pct, paid_amount, tax, line_items
		FROM invoices
		WHERE project_id = $1 OR ',' || items_id || ',' LIKE $2
	`, projectID, fmt.Sprintf("%%,%d,%%", projectID))
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var docType, taxCSV string
			var status int
			var amount, ohPct, retPct, paidAmt float64
			var lineRaw []byte
			if rows.Scan(&docType, &status, &amount, &ohPct, &retPct, &paidAmt, &taxCSV, &lineRaw) == nil {
				_, lineCost := parseBOQLineItems(lineRaw)
				ohAmt, _, _, finalTot, _, payable := computeDocumentFinancials(amount, ohPct, retPct, parseCSVInts(taxCSV), taxMap)
				if docType == "estimate" && status != 3 {
					out.QuotedValue += finalTot
					out.EstimatedCost += lineCost
					_ = ohAmt
				} else if docType == "invoice" {
					out.InvoicedTotal += payable
					if status == 1 {
						if paidAmt > 0 {
							out.CollectedAmount += paidAmt
						} else {
							out.CollectedAmount += payable
						}
					} else {
						out.CollectedAmount += paidAmt
					}
				}
			}
		}
	}

	_ = r.pool.QueryRow(ctx, `SELECT COALESCE(SUM(amount), 0) FROM expenses WHERE project_id = $1 AND status = 1`, projectID).Scan(&out.ApprovedExpenses)
	_ = r.pool.QueryRow(ctx, `SELECT COALESCE(SUM(amount), 0) FROM expenses WHERE project_id = $1 AND status = 0`, projectID).Scan(&out.PendingExpenses)
	out.EstimatedProfit = math.Round((out.QuotedValue-out.EstimatedCost)*100) / 100
	out.ActualProfit = math.Round((out.CollectedAmount-out.ApprovedExpenses)*100) / 100
	return &out, nil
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