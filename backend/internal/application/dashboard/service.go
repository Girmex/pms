package dashboard

import (
	"context"
	"sort"
	"strings"
	"time"

	"pms-backend/internal/domain/auth"
	"pms-backend/internal/domain/dashboard"
	"pms-backend/internal/domain/projects"
	"pms-backend/internal/domain/tasks"
	"pms-backend/internal/ports"
)

type DashboardService struct {
	projects   ports.ProjectRepository
	tasks      ports.TaskRepository
	invoices   ports.EstimateInvoiceRepository
	expenses   ports.ExpenseRepository
	leads      ports.LeadRepository
	leaves     ports.LeaveRepository
	users      ports.UserRepository
	reports    ports.ReportRepository
	settings   ports.SettingsRepository
	attendance ports.AttendanceRepository
	timesheet  ports.TimesheetRepository
}

func NewDashboardService(
	projects ports.ProjectRepository,
	tasks ports.TaskRepository,
	invoices ports.EstimateInvoiceRepository,
	expenses ports.ExpenseRepository,
	leads ports.LeadRepository,
	leaves ports.LeaveRepository,
	users ports.UserRepository,
	reports ports.ReportRepository,
	settings ports.SettingsRepository,
	attendance ports.AttendanceRepository,
	timesheet ports.TimesheetRepository,
) *DashboardService {
	return &DashboardService{
		projects: projects, tasks: tasks, invoices: invoices,
		expenses: expenses, leads: leads, leaves: leaves,
		users: users, reports: reports, settings: settings,
		attendance: attendance, timesheet: timesheet,
	}
}

func (s *DashboardService) GetDashboard(ctx context.Context, user *auth.AuthUser) (*dashboard.DashboardStats, error) {
	isAdmin := user.IsAdmin()
	isClient := user.IsClient()

	canProjects := isAdmin || s.settings.HasPermission(ctx, user.GroupID, "project_view")
	canTasks := isAdmin || s.settings.HasPermission(ctx, user.GroupID, "task_view")
	canBudget := isAdmin || s.settings.HasPermission(ctx, user.GroupID, "project_budget")
	canEstimates := isAdmin || (!isClient && s.settings.HasPermission(ctx, user.GroupID, "estimate_view"))
	canExpenses := isAdmin || (!isClient && s.settings.HasPermission(ctx, user.GroupID, "expense_view"))
	canLeads := isAdmin || (!isClient && s.settings.HasPermission(ctx, user.GroupID, "lead_view"))

	out := &dashboard.DashboardStats{
		Projects:           map[string]int{"pending": 0, "completed": 0, "total": 0, "overdue": 0},
		Tasks:              map[string]int{"pending": 0, "completed": 0, "total": 0, "overdue": 0},
		ProjectStatusStats: []dashboard.StatusStat{},
		TaskStatusStats:    []dashboard.StatusStat{},
	}

	if canProjects {
		pStats, pendingP, completedP, err := s.projects.GetProjectStatusStats(ctx, user)
		if err != nil {
			return nil, err
		}
		out.ProjectStatusStats = pStats
		pList, _ := s.projects.ListProjects(ctx, user, projects.ProjectFilter{SortBy: "latest"})
		overdueP := 0
		var budgetTotal float64
		recentProjects := make([]dashboard.DashboardProjectRow, 0, 5)
		for _, p := range pList {
			if p.DaysStatus == "Overdue" && p.Status != 3 {
				overdueP++
			}
			if canBudget || isClient {
				budgetTotal += p.Budget
			}
			if len(recentProjects) < 5 {
				pct := 0
				if p.TotalTasks > 0 {
					pct = (p.CompletedTasks * 100) / p.TotalTasks
				}
				b := p.Budget
				if !canBudget && !isClient {
					b = 0
				}
				recentProjects = append(recentProjects, dashboard.DashboardProjectRow{
					ID:             p.ID,
					Title:          p.Title,
					ClientName:     p.ClientName,
					StatusTitle:    p.StatusTitle,
					StatusClass:    p.StatusClass,
					CompletedTasks: p.CompletedTasks,
					TotalTasks:     p.TotalTasks,
					ProgressPct:    pct,
					Budget:         b,
					DaysLeft:       p.DaysLeft,
					DaysStatus:     p.DaysStatus,
					EndingDate:     p.EndingDate,
				})
			}
		}
		out.Projects = map[string]int{"pending": pendingP, "completed": completedP, "total": pendingP + completedP, "overdue": overdueP}
		out.ProjectBudgetTotal = budgetTotal
		out.RecentProjects = recentProjects
	}

	if canTasks {
		tStats, pendingT, completedT, err := s.tasks.GetTaskStatusStats(ctx, user)
		if err != nil {
			return nil, err
		}
		out.TaskStatusStats = tStats
		tList, _ := s.tasks.ListTasks(ctx, user, tasks.TaskFilter{})
		overdueT := 0
		prioOrder := []string{}
		prioCounts := map[string]int{}
		prioClass := map[string]string{}
		openTasks := make([]tasks.Task, 0)
		for _, tk := range tList {
			if tk.DaysStatus == "Overdue" && tk.Status != 4 {
				overdueT++
			}
			if tk.PriorityTitle != "" {
				if _, ok := prioCounts[tk.PriorityTitle]; !ok {
					prioOrder = append(prioOrder, tk.PriorityTitle)
				}
				prioCounts[tk.PriorityTitle]++
				prioClass[tk.PriorityTitle] = tk.PriorityClass
			}
			if tk.Status != 4 {
				openTasks = append(openTasks, tk)
			}
		}
		out.Tasks = map[string]int{"pending": pendingT, "completed": completedT, "total": pendingT + completedT, "overdue": overdueT}

		prioStats := make([]dashboard.StatusStat, 0, len(prioOrder))
		for idx, title := range prioOrder {
			prioStats = append(prioStats, dashboard.StatusStat{
				ID:    idx + 1,
				Title: title,
				Class: prioClass[title],
				Count: prioCounts[title],
			})
		}
		out.TaskPriorityStats = prioStats

		sort.Slice(openTasks, func(i, j int) bool {
			return openTasks[i].DueDate < openTasks[j].DueDate
		})
		upcoming := make([]dashboard.DashboardTaskRow, 0, 5)
		for _, tk := range openTasks {
			if len(upcoming) >= 5 {
				break
			}
			upcoming = append(upcoming, dashboard.DashboardTaskRow{
				ID:            tk.ID,
				ProjectID:     tk.ProjectID,
				ProjectTitle:  tk.ProjectTitle,
				Title:         tk.Title,
				DueDate:       tk.DueDate,
				PriorityTitle: tk.PriorityTitle,
				PriorityClass: tk.PriorityClass,
				StatusTitle:   tk.StatusTitle,
				StatusClass:   tk.StatusClass,
				DaysLeft:      tk.DaysLeft,
				DaysStatus:    tk.DaysStatus,
			})
		}
		out.UpcomingTasks = upcoming
	}

	if isAdmin || isClient {
		due, paid, _ := s.invoices.GetInvoiceSummary(ctx, user)
		invList, _ := s.invoices.ListInvoices(ctx, user, 0, 0, "", "")
		invSum := &dashboard.DashboardInvoiceSummary{Due: due, Paid: paid, Total: due + paid, TotalCount: len(invList)}
		for _, inv := range invList {
			invSum.BalanceDue += inv.BalanceDue
			invSum.RetentionHeld += inv.RetentionAmount
			switch {
			case inv.Status == 1:
				invSum.PaidCount++
			case inv.StatusLabel == "Partial":
				invSum.PartialCount++
			case inv.Status == 2:
				invSum.OverdueCount++
			default:
				invSum.DueCount++
			}
		}
		out.InvoiceBreakdown = invSum
		out.Invoices = map[string]float64{
			"due": due, "paid": paid, "total": due + paid,
			"balance_due": invSum.BalanceDue, "retention_held": invSum.RetentionHeld,
		}
	}

	if canEstimates {
		estList, _ := s.invoices.ListEstimates(ctx, user, 0, "", "")
		estSum := &dashboard.DashboardEstimateSummary{TotalCount: len(estList)}
		for _, est := range estList {
			estSum.QuotedTotal += est.FinalTotal
			if !isClient {
				estSum.InternalCost += est.InternalCost
				estSum.EstimatedProfit += est.EstimatedProfit
			}
			switch est.Status {
			case 0:
				estSum.DraftCount++
			case 1:
				estSum.SentCount++
			case 2:
				estSum.AcceptedCount++
			case 3:
				estSum.RejectedCount++
			}
		}
		out.Estimates = estSum
	}

	if canExpenses {
		expList, _ := s.expenses.ListExpenses(ctx, user, 0, 0, 0, "", "", "")
		expSum := &dashboard.DashboardExpenseSummary{TotalCount: len(expList)}
		catTotals := map[string]*dashboard.DashboardCategoryStat{}
		for _, ex := range expList {
			expSum.TotalAmount += ex.Amount
			switch ex.Status {
			case 1:
				expSum.ApprovedAmount += ex.Amount
				expSum.ApprovedCount++
			case 2:
				expSum.RejectedAmount += ex.Amount
			default:
				expSum.PendingAmount += ex.Amount
				expSum.PendingCount++
			}
			cat := strings.TrimSpace(ex.Category)
			if cat == "" {
				cat = "Other"
			}
			entry, ok := catTotals[cat]
			if !ok {
				entry = &dashboard.DashboardCategoryStat{Category: cat}
				catTotals[cat] = entry
			}
			entry.Amount += ex.Amount
			entry.Count++
		}
		cats := make([]dashboard.DashboardCategoryStat, 0, len(catTotals))
		for _, c := range catTotals {
			cats = append(cats, *c)
		}
		sort.Slice(cats, func(i, j int) bool { return cats[i].Amount > cats[j].Amount })
		out.Expenses = expSum
		out.ExpenseByCategory = cats
	}

	if canLeads {
		canViewAllLeads := isAdmin || s.settings.HasPermission(ctx, user.GroupID, "lead_view_all")
		leadList, _ := s.leads.ListLeads(ctx, user, canViewAllLeads, 0, "", "")
		leadSum := &dashboard.DashboardLeadSummary{Total: len(leadList)}
		for _, ld := range leadList {
			switch strings.ToLower(ld.Status) {
			case "new":
				leadSum.NewCount++
			case "qualified":
				leadSum.QualifiedCount++
			case "discussion":
				leadSum.DiscussionCount++
			case "won":
				leadSum.WonCount++
			case "lost":
				leadSum.LostCount++
			}
		}
		out.Leads = leadSum
	}

	if !isClient {
		leaveList, _ := s.leaves.ListLeaves(ctx, user, 0, "")
		leaveSum := &dashboard.DashboardLeaveSummary{TotalCount: len(leaveList)}
		for _, lv := range leaveList {
			switch lv.Status {
			case 1:
				leaveSum.ApprovedCount++
			case 2:
				leaveSum.RejectedCount++
			default:
				leaveSum.PendingCount++
			}
		}
		out.Leaves = leaveSum

		if isAdmin {
			teamList, _ := s.users.ListTeamUsers(ctx)
			clientList, _ := s.users.ListClients(ctx)
			out.People = map[string]int{
				"team_count":    len(teamList),
				"clients_count": len(clientList),
			}

			now := time.Now()
			startMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local).AddDate(0, -5, 0)
			fromDate := startMonth.Format("2006-01-02")
			toDate := now.Format("2006-01-02")
			incMap, expMap, err := s.reports.GetIncomeAndExpenseTotalsByDate(ctx, fromDate, toDate)
			if err == nil {
				monthBuckets := make([]string, 0, 6)
				incByMonth := map[string]float64{}
				expByMonth := map[string]float64{}
				for i := 0; i < 6; i++ {
					mKey := startMonth.AddDate(0, i, 0).Format("2006-01")
					monthBuckets = append(monthBuckets, mKey)
				}
				for dt, val := range incMap {
					if len(dt) >= 7 {
						incByMonth[dt[:7]] += val
					}
				}
				for dt, val := range expMap {
					if len(dt) >= 7 {
						expByMonth[dt[:7]] += val
					}
				}
				cashflow := make([]dashboard.DashboardMonthlyCashflow, 0, 6)
				for _, m := range monthBuckets {
					inc := incByMonth[m]
					exp := expByMonth[m]
					cashflow = append(cashflow, dashboard.DashboardMonthlyCashflow{
						Month:    m,
						Income:   inc,
						Expenses: exp,
						Profit:   inc - exp,
					})
				}
				out.MonthlyCashflow = cashflow
			}
		}

		if att, err := s.attendance.GetRunningForUser(ctx, user.ID); err == nil {
			out.AttendanceRunning = att
		}
		if timer, err := s.timesheet.GetActiveTimerForUser(ctx, user.ID); err == nil {
			out.ActiveTimer = timer
		}
	}
	return out, nil
}