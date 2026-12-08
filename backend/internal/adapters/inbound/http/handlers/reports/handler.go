package reports

import (
	"fmt"
	"net/http"
	"time"

	"pms-backend/internal/adapters/inbound/http/dto"
	"pms-backend/internal/adapters/inbound/http/respond"
	"pms-backend/internal/ports"
)

type ReportHandler struct {
	svc ports.ReportService
}

func NewReportHandler(svc ports.ReportService) *ReportHandler {
	return &ReportHandler{svc: svc}
}

// GetReportIncome godoc
// @Summary      Get income report rows (Admin, paginated)
// @Tags         Finance & Cashflow
// @Security     BearerAuth
// @Produce      json
// @Param        from      query     string  false  "From date"
// @Param        to        query     string  false  "To date"
// @Param        search    query     string  false  "Search"
// @Param        page      query     int     false  "Page"
// @Param        per_page  query     int     false  "Per page"
// @Success      200       {object}  respond.APIResponse
// @Router       /reports/income [get]
func (h *ReportHandler) GetReportIncome(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	pq := respond.ParsePageQuery(r)
	rows, total, err := h.svc.GetIncomeReportPaged(r.Context(), q.Get("from"), q.Get("to"), q.Get("search"), pq)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WritePaginated(w, dto.FromIncomeReportRows(rows), pq, total)
}

// GetReportIncomeVsExpenses godoc
// @Summary      Get paginated daily cashflow (Income vs Expenses)
// @Tags         Finance & Cashflow
// @Security     BearerAuth
// @Produce      json
// @Param        from      query     string  false  "From date (YYYY-MM-DD)"
// @Param        to        query     string  false  "To date (YYYY-MM-DD)"
// @Param        search    query     string  false  "Search date or amount"
// @Param        activity  query     string  false  "Set nonzero for active days only"
// @Param        page      query     int     false  "Page"
// @Param        per_page  query     int     false  "Per page"
// @Success      200       {object}  respond.APIResponse
// @Router       /reports/income-vs-expenses [get]
func (h *ReportHandler) GetReportIncomeVsExpenses(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	pq := respond.ParsePageQuery(r)
	rows, total, summary, err := h.svc.GetIncomeVsExpensesPaged(
		r.Context(),
		q.Get("from"),
		q.Get("to"),
		q.Get("search"),
		q.Get("activity"),
		pq,
	)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	respond.WritePaginatedWithSummary(
		w,
		dto.FromIncomeVsExpensesRows(rows),
		pq,
		total,
		dto.FromIncomeVsExpensesSummary(summary),
	)
}

// ExportIncomeVsExpenses godoc
// @Summary      Export Income vs Expenses summary and daily breakdown to Excel (.xlsx)
// @Tags         Finance & Cashflow
// @Security     BearerAuth
// @Produce      application/vnd.openxmlformats-officedocument.spreadsheetml.sheet
// @Param        from      query     string  false  "From date"
// @Param        to        query     string  false  "To date"
// @Param        search    query     string  false  "Search"
// @Param        activity  query     string  false  "Activity filter"
// @Param        lang      query     string  false  "Language"
// @Success      200       {file}    binary
// @Router       /reports/income-vs-expenses/export [get]
func (h *ReportHandler) ExportIncomeVsExpenses(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	fromStr := q.Get("from")
	toStr := q.Get("to")
	rows, summary, err := h.svc.GetIncomeVsExpensesFiltered(
		r.Context(),
		fromStr,
		toStr,
		q.Get("search"),
		q.Get("activity"),
	)
	if err != nil {
		respond.WriteDomainError(w, err)
		return
	}
	dailyRows := make([][]interface{}, 0, len(rows))
	for _, row := range rows {
		dailyRows = append(dailyRows, []interface{}{row.Date, row.Income, row.Expenses, row.Profit})
	}
	periodLabel := fmt.Sprintf("%s -> %s", fromStr, toStr)
	if fromStr == "" && toStr == "" {
		periodLabel = time.Now().Format("2006-01-02")
	}
	summaryRows := [][]interface{}{
		{"Total Income", summary.TotalIncome, periodLabel},
		{"Total Expenses", summary.TotalExpenses, periodLabel},
		{"Net Profit", summary.NetProfit, periodLabel},
	}
	respond.WriteExcel(
		w,
		r,
		fmt.Sprintf("Income_vs_Expenses_%s.xlsx", time.Now().Format("2006-01-02")),
		respond.ExcelSheet{
			Name:    "Summary",
			Headers: []string{"Metric", "Amount", "Period"},
			Rows:    summaryRows,
		},
		respond.ExcelSheet{
			Name:    "Daily Breakdown",
			Headers: []string{"Date", "Income", "Expenses", "Profit"},
			Rows:    dailyRows,
		},
	)
}
