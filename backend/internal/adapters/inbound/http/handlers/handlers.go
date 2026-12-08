package handlers

import (
	"net/http"

	"pms-backend/internal/adapters/inbound/http/handlers/attendance"
	"pms-backend/internal/adapters/inbound/http/handlers/auth"
	"pms-backend/internal/adapters/inbound/http/handlers/chat"
	"pms-backend/internal/adapters/inbound/http/handlers/collaboration"
	"pms-backend/internal/adapters/inbound/http/handlers/contact_messages"
	"pms-backend/internal/adapters/inbound/http/handlers/dashboard"
	"pms-backend/internal/adapters/inbound/http/handlers/estimates"
	"pms-backend/internal/adapters/inbound/http/handlers/expenses"
	"pms-backend/internal/adapters/inbound/http/handlers/gantt_calendar"
	"pms-backend/internal/adapters/inbound/http/handlers/invoices"
	"pms-backend/internal/adapters/inbound/http/handlers/languages"
	"pms-backend/internal/adapters/inbound/http/handlers/leads"
	"pms-backend/internal/adapters/inbound/http/handlers/leaves"
	"pms-backend/internal/adapters/inbound/http/handlers/meetings"
	"pms-backend/internal/adapters/inbound/http/handlers/products_taxes"
	"pms-backend/internal/adapters/inbound/http/handlers/projects"
	"pms-backend/internal/adapters/inbound/http/handlers/reports"
	"pms-backend/internal/adapters/inbound/http/handlers/settings"
	"pms-backend/internal/adapters/inbound/http/handlers/tasks"
	"pms-backend/internal/adapters/inbound/http/handlers/timesheet"
	"pms-backend/internal/adapters/inbound/http/handlers/users"
	"pms-backend/internal/adapters/inbound/http/respond"
	"pms-backend/internal/config"
	"pms-backend/internal/ports"
)

type Handlers struct {
	Config *config.Config
	ws     http.Handler
	*auth.AuthHandler
	*users.UserHandler
	*dashboard.DashboardHandler
	*projects.ProjectHandler
	*tasks.TaskHandler
	*timesheet.TimesheetHandler
	*gantt_calendar.GanttCalendarHandler
	*attendance.AttendanceHandler
	*leaves.LeaveHandler
	*leads.LeadHandler
	*products_taxes.ProductTaxHandler
	*estimates.EstimateHandler
	*invoices.InvoiceHandler
	*expenses.ExpenseHandler
	*meetings.MeetingHandler
	*chat.ChatHandler
	*collaboration.CollabHandler
	*reports.ReportHandler
	*settings.SettingsHandler
	*languages.LanguageHandler
	*contact_messages.ContactMessageHandler
}

func NewHandlers(
	cfg *config.Config,
	authSvc ports.AuthService,
	userSvc ports.UserService,
	dashboardSvc ports.DashboardService,
	projectSvc ports.ProjectService,
	taskSvc ports.TaskService,
	timesheetSvc ports.TimesheetService,
	ganttCalSvc ports.GanttCalendarService,
	attendanceSvc ports.AttendanceService,
	leaveSvc ports.LeaveService,
	leadSvc ports.LeadService,
	productTaxSvc ports.ProductTaxService,
	estimateSvc ports.EstimateService,
	invoiceSvc ports.InvoiceService,
	expenseSvc ports.ExpenseService,
	meetingSvc ports.MeetingService,
	chatSvc ports.ChatService,
	collabSvc ports.CollaborationService,
	reportSvc ports.ReportService,
	settingsSvc ports.SettingsService,
	languageSvc ports.LanguageService,
	contactSvc ports.ContactMessageService,
	ws ...http.Handler,
) *Handlers {
	var wsHandler http.Handler
	if len(ws) > 0 {
		wsHandler = ws[0]
	}
	return &Handlers{
		Config:               cfg,
		ws:                   wsHandler,
		AuthHandler:          auth.NewAuthHandler(authSvc, cfg),
		UserHandler:          users.NewUserHandler(userSvc),
		DashboardHandler:     dashboard.NewDashboardHandler(dashboardSvc),
		ProjectHandler:       projects.NewProjectHandler(projectSvc),
		TaskHandler:          tasks.NewTaskHandler(taskSvc),
		TimesheetHandler:     timesheet.NewTimesheetHandler(timesheetSvc),
		GanttCalendarHandler: gantt_calendar.NewGanttCalendarHandler(ganttCalSvc),
		AttendanceHandler:    attendance.NewAttendanceHandler(attendanceSvc),
		LeaveHandler:         leaves.NewLeaveHandler(leaveSvc),
		LeadHandler:          leads.NewLeadHandler(leadSvc),
		ProductTaxHandler:    products_taxes.NewProductTaxHandler(productTaxSvc),
		EstimateHandler:      estimates.NewEstimateHandler(estimateSvc),
		InvoiceHandler:       invoices.NewInvoiceHandler(invoiceSvc),
		ExpenseHandler:       expenses.NewExpenseHandler(expenseSvc),
		MeetingHandler:       meetings.NewMeetingHandler(meetingSvc),
		ChatHandler:          chat.NewChatHandler(chatSvc),
		CollabHandler:        collaboration.NewCollabHandler(collabSvc),
		ReportHandler:        reports.NewReportHandler(reportSvc),
		SettingsHandler:       settings.NewSettingsHandler(settingsSvc),
		LanguageHandler:       languages.NewLanguageHandler(languageSvc),
		ContactMessageHandler: contact_messages.NewContactMessageHandler(contactSvc),
	}
}

// ServeWebSocket godoc
// @Summary      Connect WebSocket for live chat, contact inquiries, and notifications
// @Tags         Realtime
// @Security     BearerAuth
// @Produce      json
// @Success      101  {string}  string  "Switching Protocols"
// @Router       /ws [get]
func (h *Handlers) ServeWebSocket(w http.ResponseWriter, r *http.Request) {
	if h.ws == nil {
		respond.WriteError(w, http.StatusServiceUnavailable, "Realtime hub unavailable")
		return
	}
	h.ws.ServeHTTP(w, r)
}
