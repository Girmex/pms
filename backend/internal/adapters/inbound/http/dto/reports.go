package dto

import "pms-backend/internal/domain"

type IncomeReportRowResponse struct {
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

func FromIncomeReportRows(src []domain.IncomeReportRow) []IncomeReportRowResponse {
	out := make([]IncomeReportRowResponse, len(src))
	for i, r := range src {
		out[i] = IncomeReportRowResponse{
			ID: r.ID, InvoiceID: r.InvoiceID, ToID: r.ToID, ToUser: r.ToUser,
			Amount: r.Amount, Status: r.Status, StatusLabel: r.StatusLabel,
			PaymentType: r.PaymentType, PaymentDate: r.PaymentDate,
		}
	}
	return out
}

type IncomeVsExpensesRowDTO struct {
	Date     string  `json:"date"`
	Income   float64 `json:"income"`
	Expenses float64 `json:"expenses"`
	Profit   float64 `json:"profit"`
}

type IncomeVsExpensesResponse struct {
	Dates    []string                  `json:"dates"`
	Income   []float64                 `json:"income"`
	Expenses []float64                 `json:"expenses"`
	Rows     []IncomeVsExpensesRowDTO  `json:"rows"`
}

type IncomeVsExpensesSummaryDTO struct {
	TotalIncome   float64 `json:"total_income"`
	TotalExpenses float64 `json:"total_expenses"`
	NetProfit     float64 `json:"net_profit"`
	ActiveDays    int     `json:"active_days"`
}

func FromIncomeVsExpensesRows(src []domain.IncomeVsExpensesRow) []IncomeVsExpensesRowDTO {
	out := make([]IncomeVsExpensesRowDTO, len(src))
	for i, r := range src {
		out[i] = IncomeVsExpensesRowDTO{Date: r.Date, Income: r.Income, Expenses: r.Expenses, Profit: r.Profit}
	}
	return out
}

func FromIncomeVsExpensesSummary(s *domain.IncomeVsExpensesSummary) *IncomeVsExpensesSummaryDTO {
	if s == nil {
		return nil
	}
	return &IncomeVsExpensesSummaryDTO{
		TotalIncome:   s.TotalIncome,
		TotalExpenses: s.TotalExpenses,
		NetProfit:     s.NetProfit,
		ActiveDays:    s.ActiveDays,
	}
}

func FromIncomeVsExpenses(rep *domain.IncomeVsExpensesReport) *IncomeVsExpensesResponse {
	if rep == nil {
		return nil
	}
	return &IncomeVsExpensesResponse{
		Dates:    rep.Dates,
		Income:   rep.Income,
		Expenses: rep.Expenses,
		Rows:     FromIncomeVsExpensesRows(rep.Rows),
	}
}
