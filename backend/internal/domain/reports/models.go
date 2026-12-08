package reports

type StatusStat struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Class string `json:"class"`
	Count int    `json:"count"`
}

type IncomeReportRow struct {
	ID          int     `json:"id"`
	InvoiceID   string  `json:"invoice_id"`
	ToID        int     `json:"to_id"`
	ToUser      string  `json:"to_user"`
	Amount      float64 `json:"amount"`
	Status      int     `json:"status"`
	StatusLabel string  `json:"status_label"`
	PaymentType string  `json:"payment_type"`
	PaymentDate string  `json:"payment_date"`
}

type IncomeVsExpensesRow struct {
	Date     string  `json:"date"`
	Income   float64 `json:"income"`
	Expenses float64 `json:"expenses"`
	Profit   float64 `json:"profit"`
}

type IncomeVsExpensesReport struct {
	Dates    []string              `json:"dates"`
	Income   []float64             `json:"income"`
	Expenses []float64             `json:"expenses"`
	Rows     []IncomeVsExpensesRow `json:"rows"`
}

type IncomeVsExpensesSummary struct {
	TotalIncome   float64 `json:"total_income"`
	TotalExpenses float64 `json:"total_expenses"`
	NetProfit     float64 `json:"net_profit"`
	ActiveDays    int     `json:"active_days"`
}