package dashboard

type StatusStat struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Class string `json:"class"`
	Count int    `json:"count"`
}

type DashboardProjectRow struct {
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

type DashboardTaskRow struct {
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

type DashboardInvoiceSummary struct {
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

type DashboardEstimateSummary struct {
	TotalCount      int     `json:"total_count"`
	DraftCount      int     `json:"draft_count"`
	SentCount       int     `json:"sent_count"`
	AcceptedCount   int     `json:"accepted_count"`
	RejectedCount   int     `json:"rejected_count"`
	QuotedTotal     float64 `json:"quoted_total"`
	InternalCost    float64 `json:"internal_cost"`
	EstimatedProfit float64 `json:"estimated_profit"`
}

type DashboardExpenseSummary struct {
	TotalAmount    float64 `json:"total_amount"`
	ApprovedAmount float64 `json:"approved_amount"`
	PendingAmount  float64 `json:"pending_amount"`
	RejectedAmount float64 `json:"rejected_amount"`
	PendingCount   int     `json:"pending_count"`
	ApprovedCount  int     `json:"approved_count"`
	TotalCount     int     `json:"total_count"`
}

type DashboardCategoryStat struct {
	Category string  `json:"category"`
	Amount   float64 `json:"amount"`
	Count    int     `json:"count"`
}

type DashboardLeadSummary struct {
	Total           int `json:"total"`
	NewCount        int `json:"new_count"`
	QualifiedCount  int `json:"qualified_count"`
	DiscussionCount int `json:"discussion_count"`
	WonCount        int `json:"won_count"`
	LostCount       int `json:"lost_count"`
}

type DashboardLeaveSummary struct {
	PendingCount  int `json:"pending_count"`
	ApprovedCount int `json:"approved_count"`
	RejectedCount int `json:"rejected_count"`
	TotalCount    int `json:"total_count"`
}

type DashboardMonthlyCashflow struct {
	Month    string  `json:"month"`
	Income   float64 `json:"income"`
	Expenses float64 `json:"expenses"`
	Profit   float64 `json:"profit"`
}

type DashboardStats struct {
	Projects           map[string]int             `json:"projects"`
	Tasks              map[string]int             `json:"tasks"`
	ProjectStatusStats []StatusStat               `json:"project_status_stats"`
	TaskStatusStats    []StatusStat               `json:"task_status_stats"`
	TaskPriorityStats  []StatusStat               `json:"task_priority_stats,omitempty"`
	Invoices           map[string]float64         `json:"invoices,omitempty"`
	InvoiceBreakdown   *DashboardInvoiceSummary   `json:"invoice_breakdown,omitempty"`
	Estimates          *DashboardEstimateSummary  `json:"estimates,omitempty"`
	Expenses           *DashboardExpenseSummary   `json:"expenses,omitempty"`
	ExpenseByCategory  []DashboardCategoryStat    `json:"expense_by_category,omitempty"`
	Leads              *DashboardLeadSummary      `json:"leads,omitempty"`
	Leaves             *DashboardLeaveSummary     `json:"leaves,omitempty"`
	People             map[string]int             `json:"people,omitempty"`
	ProjectBudgetTotal float64                    `json:"project_budget_total,omitempty"`
	MonthlyCashflow    []DashboardMonthlyCashflow `json:"monthly_cashflow,omitempty"`
	RecentProjects     []DashboardProjectRow      `json:"recent_projects,omitempty"`
	UpcomingTasks      []DashboardTaskRow         `json:"upcoming_tasks,omitempty"`
	AttendanceRunning  map[string]interface{}     `json:"attendance_running,omitempty"`
	ActiveTimer        map[string]interface{}     `json:"active_timer,omitempty"`
}

type ProjectFilter struct {
	Status int
	User   int
	Client int
	Search string
	SortBy string
}

type TaskFilter struct {
	ProjectID    int
	User         int
	Status       int
	Priority     int
	UpcomingDays int
	Search       string
	SortBy       string
}

type Task struct {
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
	Status        int    `json:"status"`
}