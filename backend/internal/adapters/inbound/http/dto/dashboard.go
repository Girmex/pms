package dto

import domaindash "pms-backend/internal/domain/dashboard"

type DashboardProjectRowDTO struct {
	ID             int     `json:"id"`
	Title          string  `json:"title"`
	ClientName     string  `json:"client_name"`
	StatusTitle    string  `json:"status_title"`
	StatusClass    string  `json:"status_class"`
	CompletedTasks int     `json:"completed_tasks"`
	TotalTasks     int     `json:"total_tasks"`
	ProgressPct    int     `json:"progress_pct"`
	Budget         float64 `json:"budget"`
	DaysLeft       int     `json:"days_left"`
	DaysStatus     string  `json:"days_status"`
	EndingDate     string  `json:"ending_date"`
}

type DashboardTaskRowDTO struct {
	ID            int    `json:"id"`
	ProjectID     int    `json:"project_id"`
	ProjectTitle  string `json:"project_title"`
	Title         string `json:"title"`
	DueDate       string `json:"due_date"`
	PriorityTitle string `json:"priority_title"`
	PriorityClass string `json:"priority_class"`
	StatusTitle   string `json:"status_title"`
	StatusClass   string `json:"status_class"`
	DaysLeft      int    `json:"days_left"`
	DaysStatus    string `json:"days_status"`
}

type DashboardInvoiceSummaryDTO struct {
	Due           float64 `json:"due"`
	Paid          float64 `json:"paid"`
	Total         float64 `json:"total"`
	BalanceDue    float64 `json:"balance_due"`
	RetentionHeld float64 `json:"retention_held"`
	PaidCount     int     `json:"paid_count"`
	DueCount      int     `json:"due_count"`
	OverdueCount  int     `json:"overdue_count"`
	PartialCount  int     `json:"partial_count"`
	TotalCount    int     `json:"total_count"`
}

type DashboardEstimateSummaryDTO struct {
	TotalCount      int     `json:"total_count"`
	DraftCount      int     `json:"draft_count"`
	SentCount       int     `json:"sent_count"`
	AcceptedCount   int     `json:"accepted_count"`
	RejectedCount   int     `json:"rejected_count"`
	QuotedTotal     float64 `json:"quoted_total"`
	InternalCost    float64 `json:"internal_cost"`
	EstimatedProfit float64 `json:"estimated_profit"`
}

type DashboardExpenseSummaryDTO struct {
	TotalAmount    float64 `json:"total_amount"`
	ApprovedAmount float64 `json:"approved_amount"`
	PendingAmount  float64 `json:"pending_amount"`
	RejectedAmount float64 `json:"rejected_amount"`
	PendingCount   int     `json:"pending_count"`
	ApprovedCount  int     `json:"approved_count"`
	TotalCount     int     `json:"total_count"`
}

type DashboardCategoryStatDTO struct {
	Category string  `json:"category"`
	Amount   float64 `json:"amount"`
	Count    int     `json:"count"`
}

type DashboardLeadSummaryDTO struct {
	Total           int `json:"total"`
	NewCount        int `json:"new_count"`
	QualifiedCount  int `json:"qualified_count"`
	DiscussionCount int `json:"discussion_count"`
	WonCount        int `json:"won_count"`
	LostCount       int `json:"lost_count"`
}

type DashboardLeaveSummaryDTO struct {
	PendingCount  int `json:"pending_count"`
	ApprovedCount int `json:"approved_count"`
	RejectedCount int `json:"rejected_count"`
	TotalCount    int `json:"total_count"`
}

type DashboardMonthlyCashflowDTO struct {
	Month    string  `json:"month"`
	Income   float64 `json:"income"`
	Expenses float64 `json:"expenses"`
	Profit   float64 `json:"profit"`
}

type DashboardStatusStatDTO struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Class string `json:"class"`
	Count int    `json:"count"`
}

type DashboardResponse struct {
	Projects           map[string]int                `json:"projects"`
	Tasks              map[string]int                `json:"tasks"`
	ProjectStatusStats []DashboardStatusStatDTO      `json:"project_status_stats"`
	TaskStatusStats    []DashboardStatusStatDTO      `json:"task_status_stats"`
	TaskPriorityStats  []DashboardStatusStatDTO      `json:"task_priority_stats,omitempty"`
	Invoices           map[string]float64            `json:"invoices,omitempty"`
	InvoiceBreakdown   *DashboardInvoiceSummaryDTO   `json:"invoice_breakdown,omitempty"`
	Estimates          *DashboardEstimateSummaryDTO  `json:"estimates,omitempty"`
	Expenses           *DashboardExpenseSummaryDTO   `json:"expenses,omitempty"`
	ExpenseByCategory  []DashboardCategoryStatDTO    `json:"expense_by_category,omitempty"`
	Leads              *DashboardLeadSummaryDTO      `json:"leads,omitempty"`
	Leaves             *DashboardLeaveSummaryDTO     `json:"leaves,omitempty"`
	People             map[string]int                `json:"people,omitempty"`
	ProjectBudgetTotal float64                       `json:"project_budget_total,omitempty"`
	MonthlyCashflow    []DashboardMonthlyCashflowDTO `json:"monthly_cashflow,omitempty"`
	RecentProjects     []DashboardProjectRowDTO      `json:"recent_projects,omitempty"`
	UpcomingTasks      []DashboardTaskRowDTO         `json:"upcoming_tasks,omitempty"`
	AttendanceRunning  map[string]interface{}        `json:"attendance_running,omitempty"`
	ActiveTimer        map[string]interface{}        `json:"active_timer,omitempty"`
}

func fromDashStats(src []domaindash.StatusStat) []DashboardStatusStatDTO {
	out := make([]DashboardStatusStatDTO, len(src))
	for i, s := range src {
		out[i] = DashboardStatusStatDTO{ID: s.ID, Title: s.Title, Class: s.Class, Count: s.Count}
	}
	return out
}

func FromDashboardStats(s *domaindash.DashboardStats) *DashboardResponse {
	if s == nil {
		return nil
	}
	out := &DashboardResponse{
		Projects:           s.Projects,
		Tasks:              s.Tasks,
		ProjectStatusStats: fromDashStats(s.ProjectStatusStats),
		TaskStatusStats:    fromDashStats(s.TaskStatusStats),
		TaskPriorityStats:  fromDashStats(s.TaskPriorityStats),
		Invoices:           s.Invoices,
		People:             s.People,
		ProjectBudgetTotal: s.ProjectBudgetTotal,
		AttendanceRunning:  s.AttendanceRunning,
		ActiveTimer:        s.ActiveTimer,
	}
	if s.InvoiceBreakdown != nil {
		b := s.InvoiceBreakdown
		out.InvoiceBreakdown = &DashboardInvoiceSummaryDTO{
			Due: b.Due, Paid: b.Paid, Total: b.Total, BalanceDue: b.BalanceDue, RetentionHeld: b.RetentionHeld,
			PaidCount: b.PaidCount, DueCount: b.DueCount, OverdueCount: b.OverdueCount, PartialCount: b.PartialCount, TotalCount: b.TotalCount,
		}
	}
	if s.Estimates != nil {
		e := s.Estimates
		out.Estimates = &DashboardEstimateSummaryDTO{
			TotalCount: e.TotalCount, DraftCount: e.DraftCount, SentCount: e.SentCount, AcceptedCount: e.AcceptedCount,
			RejectedCount: e.RejectedCount, QuotedTotal: e.QuotedTotal, InternalCost: e.InternalCost, EstimatedProfit: e.EstimatedProfit,
		}
	}
	if s.Expenses != nil {
		x := s.Expenses
		out.Expenses = &DashboardExpenseSummaryDTO{
			TotalAmount: x.TotalAmount, ApprovedAmount: x.ApprovedAmount, PendingAmount: x.PendingAmount,
			RejectedAmount: x.RejectedAmount, PendingCount: x.PendingCount, ApprovedCount: x.ApprovedCount, TotalCount: x.TotalCount,
		}
	}
	if len(s.ExpenseByCategory) > 0 {
		out.ExpenseByCategory = make([]DashboardCategoryStatDTO, len(s.ExpenseByCategory))
		for i, c := range s.ExpenseByCategory {
			out.ExpenseByCategory[i] = DashboardCategoryStatDTO{Category: c.Category, Amount: c.Amount, Count: c.Count}
		}
	}
	if s.Leads != nil {
		l := s.Leads
		out.Leads = &DashboardLeadSummaryDTO{
			Total: l.Total, NewCount: l.NewCount, QualifiedCount: l.QualifiedCount,
			DiscussionCount: l.DiscussionCount, WonCount: l.WonCount, LostCount: l.LostCount,
		}
	}
	if s.Leaves != nil {
		lv := s.Leaves
		out.Leaves = &DashboardLeaveSummaryDTO{
			PendingCount: lv.PendingCount, ApprovedCount: lv.ApprovedCount, RejectedCount: lv.RejectedCount, TotalCount: lv.TotalCount,
		}
	}
	if len(s.MonthlyCashflow) > 0 {
		out.MonthlyCashflow = make([]DashboardMonthlyCashflowDTO, len(s.MonthlyCashflow))
		for i, m := range s.MonthlyCashflow {
			out.MonthlyCashflow[i] = DashboardMonthlyCashflowDTO{Month: m.Month, Income: m.Income, Expenses: m.Expenses, Profit: m.Profit}
		}
	}
	if len(s.RecentProjects) > 0 {
		out.RecentProjects = make([]DashboardProjectRowDTO, len(s.RecentProjects))
		for i, p := range s.RecentProjects {
			out.RecentProjects[i] = DashboardProjectRowDTO{
				ID: p.ID, Title: p.Title, ClientName: p.ClientName, StatusTitle: p.StatusTitle, StatusClass: p.StatusClass,
				CompletedTasks: p.CompletedTasks, TotalTasks: p.TotalTasks, ProgressPct: p.ProgressPct,
				Budget: p.Budget, DaysLeft: p.DaysLeft, DaysStatus: p.DaysStatus, EndingDate: p.EndingDate,
			}
		}
	}
	if len(s.UpcomingTasks) > 0 {
		out.UpcomingTasks = make([]DashboardTaskRowDTO, len(s.UpcomingTasks))
		for i, t := range s.UpcomingTasks {
			out.UpcomingTasks[i] = DashboardTaskRowDTO{
				ID: t.ID, ProjectID: t.ProjectID, ProjectTitle: t.ProjectTitle, Title: t.Title, DueDate: t.DueDate,
				PriorityTitle: t.PriorityTitle, PriorityClass: t.PriorityClass, StatusTitle: t.StatusTitle,
				StatusClass: t.StatusClass, DaysLeft: t.DaysLeft, DaysStatus: t.DaysStatus,
			}
		}
	}
	return out
}
