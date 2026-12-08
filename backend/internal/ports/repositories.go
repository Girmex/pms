package ports

import (
	"context"
	"time"

	"pms-backend/internal/domain/auth"
	"pms-backend/internal/domain/collaboration"
	"pms-backend/internal/domain/contact_messages"
	"pms-backend/internal/domain/estimates"
	"pms-backend/internal/domain/invoices"
	"pms-backend/internal/domain/leads"
	"pms-backend/internal/domain/projects"
	"pms-backend/internal/domain/tasks"
	"pms-backend/internal/domain/timesheet"
	"pms-backend/internal/domain/attendance"
	"pms-backend/internal/domain/expenses"
	"pms-backend/internal/domain/leaves"
	"pms-backend/internal/domain/meetings"
	"pms-backend/internal/domain/products_taxes"
	"pms-backend/internal/domain/chat"
	"pms-backend/internal/domain/reports"
	"pms-backend/internal/domain/settings"
	"pms-backend/internal/domain/users"
	"pms-backend/internal/domain/dashboard"
	"pms-backend/internal/domain"
	"pms-backend/internal/domain/gantt_calendar"
	"pms-backend/internal/domain/languages"
)

type UserRepository interface {
	GetAuthUserByID(ctx context.Context, id int) (*auth.AuthUser, error)
	FindCredentialsByEmail(ctx context.Context, email string) (*auth.UserRecord, error)
	CountRecentLoginAttempts(ctx context.Context, identity, ip string, sinceUnix int64) (int, error)
	RecordLoginAttempt(ctx context.Context, identity, ip string, atUnix int64) error
	ClearLoginAttempts(ctx context.Context, identity string) error
	UpdateLastLogin(ctx context.Context, userID int, atUnix int64) error
	ExistsByEmail(ctx context.Context, email string) (bool, error)
	CreateUser(ctx context.Context, input users.CreateUserInput, passwordHash string, active int, actSelector, actCode *string) (int, error)
	GetPasswordHash(ctx context.Context, userID int) (string, error)
	UpdatePasswordHash(ctx context.Context, userID int, passwordHash string) error
	SetResetToken(ctx context.Context, email, selector, validator string, atUnix int64) error
	ResetPasswordByToken(ctx context.Context, selector, validator, passwordHash string, minTimeUnix int64) (bool, error)
	ActivateByCode(ctx context.Context, selector, validator string) (bool, error)
	SetActiveStatus(ctx context.Context, userID, active int) error
	GetUserActive(ctx context.Context, userID int) (int, error)
	UpdateUserProfile(ctx context.Context, input users.EditUserInput, updateGroup bool) error
	DeleteUserCascade(ctx context.Context, userID int) ([]struct{ Type, FileName string }, error)
	ListTeamUsers(ctx context.Context) ([]users.UserItem, error)
	ListTeamUsersPaged(ctx context.Context, search string, groupID int, active string, pq domain.PageQuery) ([]users.UserItem, int, error)
	ListClients(ctx context.Context) ([]users.UserItem, error)
	ListClientsPaged(ctx context.Context, search, active string, pq domain.PageQuery) ([]users.UserItem, int, error)
	ListAllSystemUsers(ctx context.Context) ([]users.UserItem, error)
	ListAllSystemUsersPaged(ctx context.Context, search string, groupID int, active string, pq domain.PageQuery) ([]users.UserItem, int, error)
	GetUserByID(ctx context.Context, id int) (*users.UserItem, error)
	GetProfileCounts(ctx context.Context, userID int, isClient bool) (projects int, tasks int, err error)
	GetAdminIDs(ctx context.Context) ([]int, error)
	GetUserEmail(ctx context.Context, userID int) (string, error)
	GetEmailsByGroup(ctx context.Context, groupID int) ([]string, error)
	GetAllActiveEmails(ctx context.Context) ([]string, error)
}

type ProjectRepository interface {
	ListProjects(ctx context.Context, viewer *auth.AuthUser, filter projects.ProjectFilter) ([]projects.Project, error)
	ListProjectsPaged(ctx context.Context, viewer *auth.AuthUser, filter projects.ProjectFilter, pq domain.PageQuery) ([]projects.Project, int, error)
	GetProjectByID(ctx context.Context, id int) (*projects.Project, error)
	IsUserInProject(ctx context.Context, projectID, userID int) (bool, error)
	ListProjectUsers(ctx context.Context, projectID int) ([]users.UserItem, error)
	ListProjectStatuses(ctx context.Context) ([]projects.StatusOption, error)
	CreateProject(ctx context.Context, createdBy int, input projects.SaveProjectInput, assignedUsers []int) (int, error)
	UpdateProject(ctx context.Context, input projects.SaveProjectInput, assignedUsers []int) (oldStatus int, err error)
	DeleteProjectCascade(ctx context.Context, projectID int) ([]struct{ Type, FileName string }, error)
	GetProjectClientID(ctx context.Context, projectID int) (*int, error)
	ListComments(ctx context.Context, commentType string, targetID, currentUserID int, isAdmin bool) ([]tasks.Comment, error)
	CreateComment(ctx context.Context, commentType string, fromID, targetID int, message string) (int, error)
	DeleteComment(ctx context.Context, commentID, userID int, isAdmin bool) error
	ListMediaFiles(ctx context.Context, fileType string, targetID int) ([]tasks.MediaFile, error)
	CreateMediaFile(ctx context.Context, fileType string, targetID, userID int, file domain.UploadedFile) (int, error)
	DeleteMediaFile(ctx context.Context, fileID int, fileType string) (string, error)
	ListProjectsForGantt(ctx context.Context, viewer *auth.AuthUser, projectID, status, userFilter, clientFilter int) ([]gantt_calendar.GanttItem, error)
	ListProjectsForCalendar(ctx context.Context, viewer *auth.AuthUser, projectID, status, userFilter, clientFilter int) ([]gantt_calendar.CalendarEvent, error)
	UpdateProjectDates(ctx context.Context, projectID int, start, end string) error
	GetProjectStatusStats(ctx context.Context, viewer *auth.AuthUser) ([]dashboard.StatusStat, int, int, error)
}

type TaskRepository interface {
	ListTasks(ctx context.Context, viewer *auth.AuthUser, filter tasks.TaskFilter) ([]tasks.Task, error)
	ListTasksPaged(ctx context.Context, viewer *auth.AuthUser, filter tasks.TaskFilter, pq domain.PageQuery) ([]tasks.Task, int, error)
	GetTaskByID(ctx context.Context, id, viewerID int) (*tasks.Task, error)
	IsUserInTask(ctx context.Context, taskID, userID int) (bool, error)
	GetTaskProjectID(ctx context.Context, taskID int) (int, error)
	ListTaskUsers(ctx context.Context, taskID int) ([]users.UserItem, error)
	ListTaskStatuses(ctx context.Context) ([]tasks.StatusOption, error)
	ListPriorities(ctx context.Context) ([]tasks.StatusOption, error)
	CreateTask(ctx context.Context, createdBy int, input tasks.SaveTaskInput, assignedUsers []int) (int, error)
	UpdateTask(ctx context.Context, input tasks.SaveTaskInput, assignedUsers []int) (oldStatus int, projectID int, err error)
	UpdateTaskStatus(ctx context.Context, taskID, newStatus int) (oldStatus int, projectID int, err error)
	DeleteTaskCascade(ctx context.Context, taskID int) ([]string, error)
	ListTasksForGantt(ctx context.Context, projectIDs []int) ([]gantt_calendar.GanttItem, error)
	ListTasksForCalendar(ctx context.Context, projectIDs []int) ([]gantt_calendar.CalendarEvent, error)
	UpdateTaskDates(ctx context.Context, taskID int, start, due string) error
	GetTaskStatusStats(ctx context.Context, viewer *auth.AuthUser) ([]dashboard.StatusStat, int, int, error)
}

type TimesheetRepository interface {
	ListTimesheets(ctx context.Context, viewer *auth.AuthUser, userFilter, projectFilter, taskFilter int, search string) ([]timesheet.TimesheetEntry, error)
	ListTimesheetsPaged(ctx context.Context, viewer *auth.AuthUser, userFilter, projectFilter, taskFilter int, fromDate, toDate, search string, pq domain.PageQuery) ([]timesheet.TimesheetEntry, int, error)
	HasRunningTimer(ctx context.Context, taskID, userID int) (int, error)
	CreateTimesheet(ctx context.Context, projectID, taskID, userID int, note string, start time.Time, end *time.Time) (int, error)
	GetOwnerID(ctx context.Context, id int) (int, error)
	UpdateTimesheet(ctx context.Context, id, projectID, taskID, userID int, note string, start, end *time.Time) error
	StopTimer(ctx context.Context, id, taskID, userID int, isAdmin bool, note string) error
	DeleteTimesheet(ctx context.Context, id, userID int, isAdmin bool) error
	GetActiveTimerForUser(ctx context.Context, userID int) (map[string]interface{}, error)
}

type AttendanceRepository interface {
	FindOpenAttendanceID(ctx context.Context, userID int) (int, error)
	CloseAttendance(ctx context.Context, id int) error
	OpenAttendance(ctx context.Context, userID int) (int, error)
	ListAttendance(ctx context.Context, viewer *auth.AuthUser, userFilter int, fromDate, toDate, search string) ([]attendance.AttendanceRecord, error)
	ListAttendancePaged(ctx context.Context, viewer *auth.AuthUser, userFilter int, fromDate, toDate, search string, pq domain.PageQuery) ([]attendance.AttendanceRecord, int, error)
	CreateAttendance(ctx context.Context, userID int, note string, checkIn time.Time, checkOut *time.Time) (int, error)
	GetOwnerID(ctx context.Context, id int) (int, error)
	UpdateAttendance(ctx context.Context, id, userID int, note string, checkIn, checkOut *time.Time) error
	DeleteAttendance(ctx context.Context, id, userID int, isAdmin bool) error
	GetRunningForUser(ctx context.Context, userID int) (map[string]interface{}, error)
}

type LeaveRepository interface {
	ListLeaves(ctx context.Context, viewer *auth.AuthUser, userFilter int, search string) ([]leaves.LeaveRequest, error)
	ListLeavesPaged(ctx context.Context, viewer *auth.AuthUser, userFilter int, statusFilter, fromDate, toDate, search string, pq domain.PageQuery) ([]leaves.LeaveRequest, int, error)
	CreateLeave(ctx context.Context, userID, days int, start, end, reason string) (int, error)
	GetOwnerAndStatus(ctx context.Context, id int) (ownerID int, status int, err error)
	UpdateLeave(ctx context.Context, id, userID, days int, start, end, reason string, status int) error
	DeleteLeave(ctx context.Context, id, userID int, isAdmin bool) error
}

type LeadRepository interface {
	ListLeads(ctx context.Context, viewer *auth.AuthUser, canViewAll bool, assignedFilter int, statusFilter, search string) ([]leads.Lead, error)
	ListLeadsPaged(ctx context.Context, viewer *auth.AuthUser, canViewAll bool, assignedFilter int, statusFilter, fromDate, toDate, search string, pq domain.PageQuery) ([]leads.Lead, int, error)
	GetLeadOwnerAndAssigned(ctx context.Context, id int) (createdBy int, assigned int, err error)
	CreateLead(ctx context.Context, createdBy, assigned int, input leads.SaveLeadInput) (int, error)
	UpdateLead(ctx context.Context, assigned int, input leads.SaveLeadInput) error
	LinkEstimatesToClient(ctx context.Context, leadID, clientUserID int) error
	DeleteLead(ctx context.Context, id int) error
}

type ProductTaxRepository interface {
	ListProducts(ctx context.Context, search string) ([]products_taxes.Product, error)
	ListProductsPaged(ctx context.Context, search, category string, pq domain.PageQuery) ([]products_taxes.Product, int, error)
	SumProductPrices(ctx context.Context, ids []int) (float64, error)
	ListProductsByIDs(ctx context.Context, ids []int) ([]products_taxes.Product, error)
	CreateProduct(ctx context.Context, name, unit, category string, unitCost, price float64) (int, error)
	UpdateProduct(ctx context.Context, id int, name, unit, category string, unitCost, price float64) error
	DeleteProduct(ctx context.Context, id int) error
	ListTaxes(ctx context.Context) ([]products_taxes.Tax, error)
	ListTaxesPaged(ctx context.Context, search string, pq domain.PageQuery) ([]products_taxes.Tax, int, error)
	GetTaxMap(ctx context.Context) (map[int]products_taxes.Tax, error)
	CreateTax(ctx context.Context, title string, rate float64) (int, error)
	UpdateTax(ctx context.Context, id int, title string, rate float64) error
	DeleteTax(ctx context.Context, id int) error
}

type EstimateInvoiceRepository interface {
	ListEstimates(ctx context.Context, viewer *auth.AuthUser, toID int, statusStr, search string) ([]estimates.Estimate, error)
	ListEstimatesPaged(ctx context.Context, viewer *auth.AuthUser, toID, leadID, projectID int, statusStr, search, fromDate, toDate string, pq domain.PageQuery) ([]estimates.Estimate, int, error)
	GetEstimateDetail(ctx context.Context, id int) (*estimates.EstimateDetail, error)
	GetEstimateByShareToken(ctx context.Context, token string) (*estimates.EstimateDetail, error)
	CreateEstimate(ctx context.Context, createdBy int, amount float64, shareToken string, input estimates.SaveEstimateInput) (int, error)
	UpdateEstimate(ctx context.Context, amount float64, input estimates.SaveEstimateInput) error
	EnsureEstimateShareToken(ctx context.Context, id int, token string) (string, error)
	RespondLeadEstimateByToken(ctx context.Context, token string, status int, leadNote string) (estimateID, fromID int, leadID *int, err error)
	LinkLeadEstimatesToClient(ctx context.Context, leadID, clientUserID int) error
	DeleteEstimate(ctx context.Context, id int) error
	UpdateEstimateStatus(ctx context.Context, id, status int) (fromID, toID int, err error)
	ConvertEstimateToInvoice(ctx context.Context, id int) error
	CreateMilestoneInvoice(ctx context.Context, createdBy, sourceEstimateID int, input invoices.SaveInvoiceInput, amount float64, milestonePct float64) (int, error)
	ListInvoices(ctx context.Context, viewer *auth.AuthUser, toID, itemID int, statusStr, search string) ([]invoices.Invoice, error)
	ListInvoicesPaged(ctx context.Context, viewer *auth.AuthUser, toID, itemID int, statusStr, search, fromDate, toDate string, pq domain.PageQuery) ([]invoices.Invoice, int, error)
	ListPayments(ctx context.Context, viewer *auth.AuthUser, toID int, statusStr string) ([]invoices.Payment, error)
	ListPaymentsPaged(ctx context.Context, viewer *auth.AuthUser, toID int, statusStr, search, paymentType, fromDate, toDate string, pq domain.PageQuery) ([]invoices.Payment, int, error)
	GetInvoiceDetail(ctx context.Context, id int) (*invoices.InvoiceDetail, error)
	SumProjectBudgets(ctx context.Context, ids []int) (float64, error)
	CreateInvoice(ctx context.Context, createdBy int, amount float64, payType string, payDate *string, input invoices.SaveInvoiceInput) (int, error)
	UpdateInvoice(ctx context.Context, amount float64, input invoices.SaveInvoiceInput) error
	DeleteInvoice(ctx context.Context, id int) (string, error)
	ConvertInvoiceToEstimate(ctx context.Context, id int) error
	RecordBankTransfer(ctx context.Context, invoiceID int, payDate, receiptFile string) error
	RecordDirectPayment(ctx context.Context, invoiceID int, paymentType, payDate string, paidAmount float64) error
	UpdateInvoiceBankApproval(ctx context.Context, invoiceID, status int) (toID int, err error)
	GetInvoiceSummary(ctx context.Context, viewer *auth.AuthUser) (due, paid float64, err error)
	GetProjectCostSummary(ctx context.Context, projectID int) (*invoices.ProjectCostSummary, error)
}

type ExpenseRepository interface {
	ListExpenses(ctx context.Context, viewer *auth.AuthUser, teamID, clientID, projectID int, fromDate, toDate, search string) ([]expenses.Expense, error)
	ListExpensesPaged(ctx context.Context, viewer *auth.AuthUser, teamID, clientID, projectID int, category, fromDate, toDate, search string, pq domain.PageQuery) ([]expenses.Expense, int, error)
	CreateExpense(ctx context.Context, input expenses.SaveExpenseInput) (int, error)
	GetExpenseOwnerAndStatus(ctx context.Context, id int) (teamMemberID int, status int, err error)
	UpdateExpense(ctx context.Context, input expenses.SaveExpenseInput) error
	UpdateExpenseStatus(ctx context.Context, id, status int) (teamMemberID int, err error)
	DeleteExpense(ctx context.Context, id int) (string, error)
}

type MeetingRepository interface {
	ListMeetings(ctx context.Context, viewer *auth.AuthUser, search string) ([]meetings.Meeting, error)
	ListMeetingsPaged(ctx context.Context, viewer *auth.AuthUser, statusFilter, fromDate, toDate, search string, pq domain.PageQuery) ([]meetings.Meeting, int, error)
	GetMeetingByID(ctx context.Context, id int) (*meetings.Meeting, error)
	UpdateMeetingStatus(ctx context.Context, id, status int) error
	CreateMeeting(ctx context.Context, createdBy int, title string, start time.Time, duration int, usersCSV string) (int, error)
	UpdateMeeting(ctx context.Context, id int, title string, start time.Time, duration int, usersCSV string, status int) error
	DeleteMeeting(ctx context.Context, id int) error
}

type ChatRepository interface {
	ListChatUsers(ctx context.Context, currentUserID int, allowedGroups []int) ([]chat.ChatUser, error)
	ListMessages(ctx context.Context, currentUserID, oppositeUserID int) ([]chat.ChatMessage, error)
	CreateMessage(ctx context.Context, fromID, toID int, message string) (int, error)
	MarkRead(ctx context.Context, fromID, toID int) error
	DeleteConversation(ctx context.Context, userA, userB int) error
	CountUnreadMessages(ctx context.Context, userID int) (int, error)
}

type CollaborationRepository interface {
	ListTodos(ctx context.Context, userID int, filter, today string) ([]collaboration.TodoItem, error)
	ListTodosPaged(ctx context.Context, userID int, filter, today, search string, pq domain.PageQuery) ([]collaboration.TodoItem, int, error)
	CreateTodo(ctx context.Context, userID int, text, dueDate string) (int, error)
	UpdateTodo(ctx context.Context, id, userID int, text, dueDate string) error
	UpdateTodoStatus(ctx context.Context, id, userID, status int) error
	DeleteTodo(ctx context.Context, id, userID int) error
	ListNotes(ctx context.Context, userID int) ([]collaboration.Note, error)
	ListNotesPaged(ctx context.Context, userID int, search string, pq domain.PageQuery) ([]collaboration.Note, int, error)
	CreateNote(ctx context.Context, userID int, description string) (int, error)
	UpdateNote(ctx context.Context, id, userID int, description string) error
	DeleteNote(ctx context.Context, id, userID int) error
	CreateNotification(ctx context.Context, notifType string, typeID, fromID, toID int, text string)
	MarkNotificationsRead(ctx context.Context, userID int, notifType string, typeID int)
	MarkAllNotificationsRead(ctx context.Context, userID int) error
	ListNotifications(ctx context.Context, userID int, onlyUnread bool, limit int) ([]collaboration.Notification, error)
	ListNotificationsPaged(ctx context.Context, userID int, readFilter, notifType, search string, pq domain.PageQuery) ([]collaboration.Notification, int, error)
	DeleteNotification(ctx context.Context, id, userID int) error
	DeleteNotificationsByType(ctx context.Context, types []string, typeID int)
	ListBroadcasts(ctx context.Context, fromDate, toDate, search string) ([]collaboration.Broadcast, error)
	ListBroadcastsPaged(ctx context.Context, fromDate, toDate, search string, pq domain.PageQuery) ([]collaboration.Broadcast, int, error)
	CreateBroadcast(ctx context.Context, fromID int, toWhomJSON, subject, msg string) (int, error)
	DeleteBroadcast(ctx context.Context, id int) error
}

type ReportRepository interface {
	GetIncomeReport(ctx context.Context, fromDate, toDate string) ([]reports.IncomeReportRow, error)
	GetIncomeReportPaged(ctx context.Context, fromDate, toDate, search string, pq domain.PageQuery) ([]reports.IncomeReportRow, int, error)
	GetIncomeAndExpenseTotalsByDate(ctx context.Context, fromDate, toDate string) (incomeByDate map[string]float64, expByDate map[string]float64, err error)
}

type SettingsRepository interface {
	GetRaw(ctx context.Context, settingType string) string
	GetMap(ctx context.Context, settingType string) map[string]interface{}
	SaveMap(ctx context.Context, settingType string, data interface{}) error
	GetPermissionsForGroup(ctx context.Context, groupID int) map[string]int
	GetEffectivePermissions(ctx context.Context, groupID int) map[string]int
	GetRoleInheritance(ctx context.Context, groupID int) *int
	SaveGroupPermissions(ctx context.Context, groupID int, perms map[string]int) error
	HasPermission(ctx context.Context, groupID int, key string) bool
	HasPermissionWithProject(ctx context.Context, groupID int, key string, projectID *int) bool
	IsAdminGroup(ctx context.Context, groupID int) bool
	RoleExists(ctx context.Context, groupID int) bool
	ListRoles(ctx context.Context) ([]settings.RoleGroup, error)
	GetRoleByID(ctx context.Context, id int) (*settings.RoleGroup, error)
	CreateRole(ctx context.Context, name, description string, isAdmin bool, perms map[string]int, inheritsFrom int) (int, error)
	UpdateRole(ctx context.Context, id int, description string, isAdmin bool, perms map[string]int, inheritsFrom int) error
	DeleteRole(ctx context.Context, id int) error
	LogPermissionChange(ctx context.Context, actorID int, actorName, action, targetType string, targetID int, oldPerms, newPerms map[string]int) error
	GetPermissionAuditLogs(ctx context.Context, limit, offset int) ([]settings.PermissionAuditLog, error)
	GetPermissionAuditLogsPaged(ctx context.Context, action, search string, pq domain.PageQuery) ([]settings.PermissionAuditLog, int, error)
	GetPermissionModules(ctx context.Context) []settings.PermissionModule
	IsMaintenanceMode(ctx context.Context) bool
	ListDateFormats(ctx context.Context) ([]settings.FormatOption, error)
	ListTimeFormats(ctx context.Context) ([]settings.FormatOption, error)
	ListEmailTemplates(ctx context.Context) ([]settings.EmailTemplate, error)
	GetEmailTemplateByName(ctx context.Context, name string) (*settings.EmailTemplate, error)
	UpdateEmailTemplate(ctx context.Context, name, subject, message string) error
}

type LanguageRepository interface {
	ListLanguages(ctx context.Context, onlyActive bool) ([]languages.Language, error)
	ListLanguagesPaged(ctx context.Context, onlyActive bool, search string, pq domain.PageQuery) ([]languages.Language, int, error)
	CreateLanguage(ctx context.Context, language, shortCode string, active int) (int, error)
	UpdateLanguage(ctx context.Context, lang languages.Language) error
	DeleteLanguage(ctx context.Context, id int) error
}

type ContactMessageRepository interface {
	CreateContactMessage(ctx context.Context, input contact_messages.SubmitContactMessageInput) (int, error)
	ListContactMessages(ctx context.Context, statusFilter, search string) ([]contact_messages.ContactMessage, error)
	ListContactMessagesPaged(ctx context.Context, statusFilter, search, fromDate, toDate, converted string, pq domain.PageQuery) ([]contact_messages.ContactMessage, int, map[string]int, error)
	GetContactMessageByID(ctx context.Context, id int) (*contact_messages.ContactMessage, error)
	UpdateContactMessage(ctx context.Context, id int, status, adminNote string) error
	LinkLeadToContactMessage(ctx context.Context, id, leadID int) error
	DeleteContactMessage(ctx context.Context, id int) error
}
