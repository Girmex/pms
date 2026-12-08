package reports

import (
	"context"
	"fmt"
	"strings"
	"time"

	"pms-backend/internal/domain"
	"pms-backend/internal/domain/reports"
	"pms-backend/internal/ports"
	"pms-backend/internal/shared/utils"
)

type ReportService struct {
	repo ports.ReportRepository
}

func NewReportService(repo ports.ReportRepository) *ReportService {
	return &ReportService{repo: repo}
}

func parseReportRange(fromStr, toStr string) (time.Time, time.Time) {
	now := time.Now().Truncate(24 * time.Hour)
	fromDt := now.AddDate(0, 0, -29)
	toDt := now
	if strings.TrimSpace(fromStr) != "" {
		if d, err := utils.ParseDate(fromStr); err == nil {
			fromDt = d
		}
	}
	if strings.TrimSpace(toStr) != "" {
		if d, err := utils.ParseDate(toStr); err == nil {
			toDt = d
		}
	}
	if toDt.Before(fromDt) {
		toDt = fromDt
	}
	return fromDt, toDt
}

func (s *ReportService) GetIncomeReport(ctx context.Context, fromStr, toStr string) ([]reports.IncomeReportRow, error) {
	fromDt, toDt := parseReportRange(fromStr, toStr)
	return s.repo.GetIncomeReport(ctx, fromDt.Format("2006-01-02"), toDt.Format("2006-01-02"))
}

func (s *ReportService) GetIncomeReportPaged(ctx context.Context, fromStr, toStr, search string, pq domain.PageQuery) ([]reports.IncomeReportRow, int, error) {
	fromDt, toDt := parseReportRange(fromStr, toStr)
	return s.repo.GetIncomeReportPaged(ctx, fromDt.Format("2006-01-02"), toDt.Format("2006-01-02"), search, pq)
}

func (s *ReportService) GetIncomeVsExpenses(ctx context.Context, fromStr, toStr string) (*reports.IncomeVsExpensesReport, error) {
	fromDt, toDt := parseReportRange(fromStr, toStr)
	incMap, expMap, err := s.repo.GetIncomeAndExpenseTotalsByDate(ctx, fromDt.Format("2006-01-02"), toDt.Format("2006-01-02"))
	if err != nil {
		return nil, err
	}
	rep := &reports.IncomeVsExpensesReport{
		Dates:    []string{},
		Income:   []float64{},
		Expenses: []float64{},
		Rows:     []reports.IncomeVsExpensesRow{},
	}
	for cur := fromDt; !cur.After(toDt); cur = cur.AddDate(0, 0, 1) {
		ds := cur.Format("2006-01-02")
		inc := incMap[ds]
		exp := expMap[ds]
		rep.Dates = append(rep.Dates, ds)
		rep.Income = append(rep.Income, inc)
		rep.Expenses = append(rep.Expenses, exp)
		rep.Rows = append(rep.Rows, reports.IncomeVsExpensesRow{
			Date: ds, Income: inc, Expenses: exp, Profit: inc - exp,
		})
	}
	return rep, nil
}

func (s *ReportService) GetIncomeVsExpensesFiltered(ctx context.Context, fromStr, toStr, search, activity string) ([]reports.IncomeVsExpensesRow, *reports.IncomeVsExpensesSummary, error) {
	rep, err := s.GetIncomeVsExpenses(ctx, fromStr, toStr)
	if err != nil {
		return nil, nil, err
	}
	needle := strings.ToLower(strings.TrimSpace(search))
	onlyActive := strings.EqualFold(strings.TrimSpace(activity), "nonzero") || strings.EqualFold(strings.TrimSpace(activity), "active")

	filtered := make([]reports.IncomeVsExpensesRow, 0, len(rep.Rows))
	summary := &reports.IncomeVsExpensesSummary{}
	// Return newest dates first for the cashflow table view
	for i := len(rep.Rows) - 1; i >= 0; i-- {
		row := rep.Rows[i]
		isActive := row.Income != 0 || row.Expenses != 0
		if onlyActive && !isActive {
			continue
		}
		if needle != "" {
			haystack := strings.ToLower(fmt.Sprintf("%s %.2f %.2f %.2f", row.Date, row.Income, row.Expenses, row.Profit))
			if !strings.Contains(haystack, needle) {
				continue
			}
		}
		filtered = append(filtered, row)
		summary.TotalIncome += row.Income
		summary.TotalExpenses += row.Expenses
		if isActive {
			summary.ActiveDays++
		}
	}
	summary.NetProfit = summary.TotalIncome - summary.TotalExpenses
	return filtered, summary, nil
}

func (s *ReportService) GetIncomeVsExpensesPaged(ctx context.Context, fromStr, toStr, search, activity string, pq domain.PageQuery) ([]reports.IncomeVsExpensesRow, int, *reports.IncomeVsExpensesSummary, error) {
	filtered, summary, err := s.GetIncomeVsExpensesFiltered(ctx, fromStr, toStr, search, activity)
	if err != nil {
		return nil, 0, nil, err
	}
	total := len(filtered)
	if pq.All {
		return filtered, total, summary, nil
	}
	perPage := pq.PerPage
	if perPage <= 0 {
		perPage = 10
	}
	page := pq.Page
	if page <= 0 {
		page = 1
	}
	start := (page - 1) * perPage
	if start >= total {
		return []reports.IncomeVsExpensesRow{}, total, summary, nil
	}
	end := start + perPage
	if end > total {
		end = total
	}
	return filtered[start:end], total, summary, nil
}