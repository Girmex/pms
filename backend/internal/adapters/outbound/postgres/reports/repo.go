package reports

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"pms-backend/internal/adapters/outbound/postgres/common"
	"pms-backend/internal/domain"
	"pms-backend/internal/domain/reports"
	"pms-backend/internal/ports"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ReportRepo struct {
	pool       *pgxpool.Pool
	productTax ports.ProductTaxRepository
}

func NewReportRepo(pool *pgxpool.Pool, productTax ports.ProductTaxRepository) *ReportRepo {
	return &ReportRepo{pool: pool, productTax: productTax}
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

func invoiceTotalWithOverheadAndTax(amount, overheadPct float64, taxCSV string, taxMap map[int]float64) float64 {
	ohAmt := math.Round(amount*overheadPct) / 100
	taxable := amount + ohAmt
	var totalTax float64
	for _, tid := range parseCSVInts(taxCSV) {
		if rate, ok := taxMap[tid]; ok {
			totalTax += taxable * rate / 100.0
		}
	}
	return math.Round(taxable + totalTax)
}

func (r *ReportRepo) taxRateMap(ctx context.Context) map[int]float64 {
	m := map[int]float64{}
	if r.productTax == nil {
		return m
	}
	if tm, err := r.productTax.GetTaxMap(ctx); err == nil {
		for id, t := range tm {
			m[id] = t.Tax
		}
	}
	return m
}

func (r *ReportRepo) GetIncomeReport(ctx context.Context, fromDate, toDate string) ([]reports.IncomeReportRow, error) {
	list, _, err := r.GetIncomeReportPaged(ctx, fromDate, toDate, "", domain.PageQuery{All: true})
	return list, err
}

func (r *ReportRepo) GetIncomeReportPaged(ctx context.Context, fromDate, toDate, search string, pq domain.PageQuery) ([]reports.IncomeReportRow, int, error) {
	taxRates := r.taxRateMap(ctx)
	where := []string{
		"i.type = 'invoice'",
		"i.status = 1",
		"COALESCE(i.payment_date, i.invoice_date) >= $1",
		"COALESCE(i.payment_date, i.invoice_date) <= $2",
	}
	args := []interface{}{fromDate, toDate}
	if s := strings.TrimSpace(search); s != "" {
		where = append(where, "(TRIM(COALESCE(u.first_name,'') || ' ' || COALESCE(u.last_name,'')) ILIKE $3 OR COALESCE(i.payment_type,'') ILIKE $3 OR ('INV-' || LPAD(i.id::text, 6, '0')) ILIKE $3)")
		args = append(args, "%"+s+"%")
	}
	baseQuery := fmt.Sprintf(`
		SELECT i.id, i.to_id, TRIM(COALESCE(u.first_name,'') || ' ' || COALESCE(u.last_name,'')),
		       COALESCE(i.amount, 0), COALESCE(i.overhead_pct, 0), COALESCE(i.paid_amount, 0),
		       COALESCE(i.tax, ''), i.status, COALESCE(i.payment_type, ''),
		       COALESCE(TO_CHAR(i.payment_date, 'YYYY-MM-DD'), TO_CHAR(i.invoice_date, 'YYYY-MM-DD'), '')
		FROM invoices i
		LEFT JOIN users u ON u.id = i.to_id
		WHERE %s
	`, strings.Join(where, " AND "))

	rows, total, err := common.QueryPaginated(ctx, r.pool, baseQuery, "ORDER BY i.id DESC", args, pq)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	list := []reports.IncomeReportRow{}
	for rows.Next() {
		var row reports.IncomeReportRow
		var amount, ohPct, paidAmt float64
		var taxCSV string
		if rows.Scan(&row.ID, &row.ToID, &row.ToUser, &amount, &ohPct, &paidAmt, &taxCSV, &row.Status, &row.PaymentType, &row.PaymentDate) == nil {
			row.InvoiceID = fmt.Sprintf("INV-%06d", row.ID)
			row.StatusLabel = "Paid"
			if paidAmt > 0 {
				row.Amount = paidAmt
			} else {
				row.Amount = invoiceTotalWithOverheadAndTax(amount, ohPct, taxCSV, taxRates)
			}
			list = append(list, row)
		}
	}
	return list, total, nil
}

func (r *ReportRepo) GetIncomeAndExpenseTotalsByDate(ctx context.Context, fromDate, toDate string) (map[string]float64, map[string]float64, error) {
	taxRates := r.taxRateMap(ctx)
	incMap := map[string]float64{}
	expMap := map[string]float64{}

	iRows, err := r.pool.Query(ctx, `
		SELECT COALESCE(TO_CHAR(payment_date, 'YYYY-MM-DD'), TO_CHAR(invoice_date, 'YYYY-MM-DD'), ''),
		       COALESCE(amount, 0), COALESCE(overhead_pct, 0), COALESCE(paid_amount, 0), COALESCE(tax, '')
		FROM invoices
		WHERE type = 'invoice' AND status = 1
		  AND COALESCE(payment_date, invoice_date) >= $1
		  AND COALESCE(payment_date, invoice_date) <= $2
	`, fromDate, toDate)
	if err != nil {
		return nil, nil, err
	}
	for iRows.Next() {
		var dt, taxCSV string
		var amt, ohPct, paidAmt float64
		if iRows.Scan(&dt, &amt, &ohPct, &paidAmt, &taxCSV) == nil && dt != "" {
			if paidAmt > 0 {
				incMap[dt] += paidAmt
			} else {
				incMap[dt] += invoiceTotalWithOverheadAndTax(amt, ohPct, taxCSV, taxRates)
			}
		}
	}
	iRows.Close()

	eRows, err := r.pool.Query(ctx, `
		SELECT TO_CHAR(date, 'YYYY-MM-DD'), COALESCE(SUM(amount), 0)
		FROM expenses
		WHERE status = 1 AND date >= $1 AND date <= $2
		GROUP BY TO_CHAR(date, 'YYYY-MM-DD')
	`, fromDate, toDate)
	if err != nil {
		return nil, nil, err
	}
	for eRows.Next() {
		var dt string
		var amt float64
		if eRows.Scan(&dt, &amt) == nil && dt != "" {
			expMap[dt] += amt
		}
	}
	eRows.Close()

	return incMap, expMap, nil
}
