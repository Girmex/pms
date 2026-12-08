package ports

import (
	"context"
	"io"

	"pms-backend/internal/domain"
)

type AuthService interface {
	Login(ctx context.Context, identity, password, ip string, remember bool) (userID int, token string, err error)
	LoginAsAdmin(ctx context.Context, targetUserID int) (string, error)
	Me(ctx context.Context, user *domain.AuthUser) map[string]interface{}
	ChangePassword(ctx context.Context, userID int, oldPwd, newPwd, confirmPwd string) error
	ForgotPassword(ctx context.Context, email string) (resetLink string, err error)
	ResetPassword(ctx context.Context, code, newPwd, confirmPwd string) error
	CreateUser(ctx context.Context, input domain.CreateUserInput) (int, error)
	EditUser(ctx context.Context, actor *domain.AuthUser, input domain.EditUserInput, fileReader io.Reader, fileName, contentType string) error
	ActivateByCode(ctx context.Context, code string) error
	ActivateUser(ctx context.Context, id int) error
	DeactivateUser(ctx context.Context, actor *domain.AuthUser, id int) error
	DeleteUser(ctx context.Context, id int) error
}

type UserService interface {
	GetTeamList(ctx context.Context, user *domain.AuthUser) ([]domain.UserItem, error)
	GetTeamListPaged(ctx context.Context, user *domain.AuthUser, search string, groupID int, active string, pq domain.PageQuery) ([]domain.UserItem, int, error)
	GetClientList(ctx context.Context, user *domain.AuthUser) ([]domain.UserItem, error)
	GetClientListPaged(ctx context.Context, user *domain.AuthUser, search, active string, pq domain.PageQuery) ([]domain.UserItem, int, error)
	GetAllSystemUsers(ctx context.Context, user *domain.AuthUser) ([]domain.UserItem, error)
	GetAllSystemUsersPaged(ctx context.Context, user *domain.AuthUser, search string, groupID int, active string, pq domain.PageQuery) ([]domain.UserItem, int, error)
	GetUserByID(ctx context.Context, user *domain.AuthUser, id int) (*domain.UserItem, error)
	GetProfile(ctx context.Context, user *domain.AuthUser) (map[string]interface{}, error)
	GetCompanyDetails(ctx context.Context, userID int) map[string]interface{}
}

type DashboardService interface {
	GetDashboard(ctx context.Context, user *domain.AuthUser) (*domain.DashboardStats, error)
}

type ProjectService interface {
	GetProjects(ctx context.Context, user *domain.AuthUser, filter domain.ProjectFilter) ([]domain.Project, error)
	GetProjectsPaged(ctx context.Context, user *domain.AuthUser, filter domain.ProjectFilter, pq domain.PageQuery) ([]domain.Project, int, error)
	GetProjectDetail(ctx context.Context, user *domain.AuthUser, id int) (*domain.Project, error)
	GetProjectStatuses(ctx context.Context) ([]domain.StatusOption, error)
	CreateProject(ctx context.Context, user *domain.AuthUser, input domain.SaveProjectInput) (int, error)
	EditProject(ctx context.Context, user *domain.AuthUser, input domain.SaveProjectInput) error
	DeleteProject(ctx context.Context, user *domain.AuthUser, id int) error
	GetProjectComments(ctx context.Context, user *domain.AuthUser, projectID int) ([]domain.Comment, error)
	CreateProjectComment(ctx context.Context, user *domain.AuthUser, projectID int, message string) (int, error)
	GetProjectFiles(ctx context.Context, user *domain.AuthUser, projectID int) ([]domain.MediaFile, error)
	UploadProjectFile(ctx context.Context, user *domain.AuthUser, projectID int, r io.Reader, filename, contentType string) (domain.MediaFile, error)
	DeleteProjectFile(ctx context.Context, user *domain.AuthUser, fileID int) error
}

type TaskService interface {
	GetTasks(ctx context.Context, user *domain.AuthUser, filter domain.TaskFilter) ([]domain.Task, error)
	GetTasksPaged(ctx context.Context, user *domain.AuthUser, filter domain.TaskFilter, pq domain.PageQuery) ([]domain.Task, int, error)
	GetTaskByID(ctx context.Context, user *domain.AuthUser, id int) (*domain.Task, error)
	GetMeta(ctx context.Context) (statuses []domain.StatusOption, priorities []domain.StatusOption, err error)
	CreateTask(ctx context.Context, user *domain.AuthUser, input domain.SaveTaskInput) (int, error)
	EditTask(ctx context.Context, user *domain.AuthUser, input domain.SaveTaskInput) error
	UpdateTaskStatus(ctx context.Context, user *domain.AuthUser, taskID, newStatus int) error
	DeleteTask(ctx context.Context, user *domain.AuthUser, id int) error
	GetTaskComments(ctx context.Context, user *domain.AuthUser, taskID int) ([]domain.Comment, error)
	CreateTaskComment(ctx context.Context, user *domain.AuthUser, taskID int, message string) (int, error)
	DeleteComment(ctx context.Context, user *domain.AuthUser, commentID int) error
	GetTaskFiles(ctx context.Context, user *domain.AuthUser, taskID int) ([]domain.MediaFile, error)
	UploadTaskFile(ctx context.Context, user *domain.AuthUser, taskID int, r io.Reader, filename, contentType string) (domain.MediaFile, error)
	DeleteTaskFile(ctx context.Context, user *domain.AuthUser, fileID int) error
}

type TimesheetService interface {
	GetTimesheet(ctx context.Context, user *domain.AuthUser, userFilter, projectFilter, taskFilter int, search string) ([]domain.TimesheetEntry, error)
	GetTimesheetPaged(ctx context.Context, user *domain.AuthUser, userFilter, projectFilter, taskFilter int, fromDate, toDate, search string, pq domain.PageQuery) ([]domain.TimesheetEntry, int, error)
	CreateTimesheet(ctx context.Context, user *domain.AuthUser, input domain.SaveTimesheetInput) (int, error)
	EditTimesheet(ctx context.Context, user *domain.AuthUser, input domain.SaveTimesheetInput) error
	StopTimer(ctx context.Context, user *domain.AuthUser, id, taskID int, note string) error
	DeleteTimesheet(ctx context.Context, user *domain.AuthUser, id int) error
}

type GanttCalendarService interface {
	GetGanttData(ctx context.Context, user *domain.AuthUser, projectID, status, userFilter, clientFilter int) ([]domain.GanttItem, error)
	EditGantt(ctx context.Context, user *domain.AuthUser, updateID string, isProject bool, startingDate, endingDate string) error
	GetCalendarEvents(ctx context.Context, user *domain.AuthUser, projectID, status, userFilter, clientFilter int) ([]domain.CalendarEvent, error)
}

type AttendanceService interface {
	ToggleAttendance(ctx context.Context, user *domain.AuthUser) (string, int, error)
	GetAttendance(ctx context.Context, user *domain.AuthUser, userFilter int, fromDate, toDate, search string) ([]domain.AttendanceRecord, error)
	GetAttendancePaged(ctx context.Context, user *domain.AuthUser, userFilter int, fromDate, toDate, search string, pq domain.PageQuery) ([]domain.AttendanceRecord, int, error)
	CreateAttendance(ctx context.Context, user *domain.AuthUser, input domain.SaveAttendanceInput) (int, error)
	EditAttendance(ctx context.Context, user *domain.AuthUser, input domain.SaveAttendanceInput) error
	DeleteAttendance(ctx context.Context, user *domain.AuthUser, id int) error
}

type LeaveService interface {
	GetLeaves(ctx context.Context, user *domain.AuthUser, userFilter int, search string) ([]domain.LeaveRequest, error)
	GetLeavesPaged(ctx context.Context, user *domain.AuthUser, userFilter int, statusFilter, fromDate, toDate, search string, pq domain.PageQuery) ([]domain.LeaveRequest, int, error)
	CreateLeave(ctx context.Context, user *domain.AuthUser, input domain.SaveLeaveInput) (int, error)
	EditLeave(ctx context.Context, user *domain.AuthUser, input domain.SaveLeaveInput) error
	DeleteLeave(ctx context.Context, user *domain.AuthUser, id int) error
}

type LeadService interface {
	GetLeads(ctx context.Context, user *domain.AuthUser, assignedFilter int, statusFilter, search string) ([]domain.Lead, error)
	GetLeadsPaged(ctx context.Context, user *domain.AuthUser, assignedFilter int, statusFilter, fromDate, toDate, search string, pq domain.PageQuery) ([]domain.Lead, int, error)
	CreateLead(ctx context.Context, user *domain.AuthUser, input domain.SaveLeadInput) (int, error)
	CreatePublicQuote(ctx context.Context, input domain.SaveLeadInput) (int, error)
	EditLead(ctx context.Context, user *domain.AuthUser, input domain.SaveLeadInput) error
	DeleteLead(ctx context.Context, user *domain.AuthUser, id int) error
}

type ProductTaxService interface {
	GetProducts(ctx context.Context, search string) ([]domain.Product, error)
	GetProductsPaged(ctx context.Context, search, category string, pq domain.PageQuery) ([]domain.Product, int, error)
	CreateProduct(ctx context.Context, name, unit, category string, unitCost, price float64) (int, error)
	EditProduct(ctx context.Context, id int, name, unit, category string, unitCost, price float64) error
	DeleteProduct(ctx context.Context, id int) error
	GetTaxes(ctx context.Context) ([]domain.Tax, error)
	GetTaxesPaged(ctx context.Context, search string, pq domain.PageQuery) ([]domain.Tax, int, error)
	SaveTax(ctx context.Context, updateID int, title string, rate float64) (int, error)
	DeleteTax(ctx context.Context, id int) error
}

type EstimateService interface {
	GetEstimates(ctx context.Context, user *domain.AuthUser, toID int, statusStr, search string) ([]domain.Estimate, error)
	GetEstimatesPaged(ctx context.Context, user *domain.AuthUser, toID, leadID, projectID int, statusStr, search, fromDate, toDate string, pq domain.PageQuery) ([]domain.Estimate, int, error)
	GetEstimateByID(ctx context.Context, user *domain.AuthUser, id int) (*domain.EstimateDetail, error)
	CreateEstimate(ctx context.Context, user *domain.AuthUser, input domain.SaveEstimateInput) (int, error)
	EditEstimate(ctx context.Context, user *domain.AuthUser, input domain.SaveEstimateInput) error
	DeleteEstimate(ctx context.Context, user *domain.AuthUser, id int) error
	ShareEstimateLink(ctx context.Context, user *domain.AuthUser, id int) (string, string, error)
	GetPublicBOQ(ctx context.Context, token string) (*domain.EstimateDetail, string, error)
	RespondPublicBOQ(ctx context.Context, token, action, note string) error
	GeneratePublicBOQPDF(ctx context.Context, token string) ([]byte, string, error)
	AcceptEstimate(ctx context.Context, user *domain.AuthUser, id int) error
	RejectEstimate(ctx context.Context, user *domain.AuthUser, id int) error
	ConvertToInvoice(ctx context.Context, id int) error
	CreateMilestoneInvoice(ctx context.Context, user *domain.AuthUser, estimateID int, input domain.MilestoneInvoiceInput) (int, error)
	GeneratePDF(ctx context.Context, user *domain.AuthUser, id int) ([]byte, string, error)
}

type InvoiceService interface {
	GetInvoices(ctx context.Context, user *domain.AuthUser, toID, itemID int, statusStr, search string) ([]domain.Invoice, error)
	GetInvoicesPaged(ctx context.Context, user *domain.AuthUser, toID, itemID int, statusStr, search, fromDate, toDate string, pq domain.PageQuery) ([]domain.Invoice, int, error)
	GetPayments(ctx context.Context, user *domain.AuthUser, toID int, statusStr string) ([]domain.Payment, error)
	GetPaymentsPaged(ctx context.Context, user *domain.AuthUser, toID int, statusStr, search, paymentType, fromDate, toDate string, pq domain.PageQuery) ([]domain.Payment, int, error)
	GetInvoiceByID(ctx context.Context, user *domain.AuthUser, id int) (*domain.InvoiceDetail, error)
	GetProjectCostSummary(ctx context.Context, user *domain.AuthUser, projectID int) (*domain.ProjectCostSummary, error)
	CreateInvoice(ctx context.Context, user *domain.AuthUser, input domain.SaveInvoiceInput) (int, error)
	EditInvoice(ctx context.Context, input domain.SaveInvoiceInput) error
	DeleteInvoice(ctx context.Context, id int) error
	ConvertToEstimate(ctx context.Context, id int) error
	GeneratePDF(ctx context.Context, user *domain.AuthUser, id int) ([]byte, string, error)
	OrderCompleted(ctx context.Context, user *domain.AuthUser, invoiceID int, paymentType string, paidAmount float64, receiptReader io.Reader, receiptName, contentType string) (string, error)
	AcceptBankTransfer(ctx context.Context, user *domain.AuthUser, invoiceID int) error
	RejectBankTransfer(ctx context.Context, user *domain.AuthUser, invoiceID int) error
	CreateChapaSession(ctx context.Context, user *domain.AuthUser, invoiceID int) (map[string]interface{}, error)
	VerifyChapaTransaction(ctx context.Context, user *domain.AuthUser, txRef string) (map[string]interface{}, error)
}

type ExpenseService interface {
	GetExpenses(ctx context.Context, user *domain.AuthUser, teamID, clientID, projectID int, fromDate, toDate, search string) ([]domain.Expense, error)
	GetExpensesPaged(ctx context.Context, user *domain.AuthUser, teamID, clientID, projectID int, category, fromDate, toDate, search string, pq domain.PageQuery) ([]domain.Expense, int, error)
	CreateExpense(ctx context.Context, user *domain.AuthUser, input domain.SaveExpenseInput, receiptReader io.Reader, receiptName, contentType string) (int, error)
	EditExpense(ctx context.Context, user *domain.AuthUser, input domain.SaveExpenseInput, oldReceipt string, receiptReader io.Reader, receiptName, contentType string) error
	SetExpenseStatus(ctx context.Context, actor *domain.AuthUser, id, status int) error
	DeleteExpense(ctx context.Context, user *domain.AuthUser, id int) error
}

type MeetingService interface {
	GetMeetings(ctx context.Context, user *domain.AuthUser, search string) ([]domain.Meeting, error)
	GetMeetingsPaged(ctx context.Context, user *domain.AuthUser, statusFilter, fromDate, toDate, search string, pq domain.PageQuery) ([]domain.Meeting, int, error)
	GetMeetingByID(ctx context.Context, user *domain.AuthUser, id int) (*domain.Meeting, error)
	CreateMeeting(ctx context.Context, user *domain.AuthUser, input domain.SaveMeetingInput) (int, error)
	EditMeeting(ctx context.Context, input domain.SaveMeetingInput) error
	EndMeeting(ctx context.Context, user *domain.AuthUser, id int) error
	DeleteMeeting(ctx context.Context, id int) error
}

type ChatService interface {
	GetChatUsers(ctx context.Context, user *domain.AuthUser) ([]domain.ChatUser, error)
	GetMessages(ctx context.Context, user *domain.AuthUser, oppositeUserID int) ([]domain.ChatMessage, error)
	SendMessage(ctx context.Context, user *domain.AuthUser, toID int, message string) (int, error)
	MarkRead(ctx context.Context, user *domain.AuthUser, oppositeUserID int) error
	DeleteChat(ctx context.Context, user *domain.AuthUser, oppositeUserID int) error
}

type CollaborationService interface {
	GetTodos(ctx context.Context, user *domain.AuthUser, filter string) ([]domain.TodoItem, error)
	GetTodosPaged(ctx context.Context, user *domain.AuthUser, filter, search string, pq domain.PageQuery) ([]domain.TodoItem, int, error)
	CreateTodo(ctx context.Context, user *domain.AuthUser, todo, dueDate string) (int, error)
	EditTodo(ctx context.Context, user *domain.AuthUser, id int, todo, dueDate string) error
	UpdateTodoStatus(ctx context.Context, user *domain.AuthUser, id, status int) error
	DeleteTodo(ctx context.Context, user *domain.AuthUser, id int) error
	GetNotes(ctx context.Context, user *domain.AuthUser) ([]domain.Note, error)
	GetNotesPaged(ctx context.Context, user *domain.AuthUser, search string, pq domain.PageQuery) ([]domain.Note, int, error)
	CreateNote(ctx context.Context, user *domain.AuthUser, description string) (int, error)
	EditNote(ctx context.Context, user *domain.AuthUser, id int, description string) error
	DeleteNote(ctx context.Context, user *domain.AuthUser, id int) error
	GetNotifications(ctx context.Context, user *domain.AuthUser) ([]domain.Notification, error)
	GetNotificationsPaged(ctx context.Context, user *domain.AuthUser, readFilter, notifType, search string, pq domain.PageQuery) ([]domain.Notification, int, error)
	GetLiveNotifications(ctx context.Context, user *domain.AuthUser) ([]domain.Notification, int, error)
	MarkAllNotificationsRead(ctx context.Context, user *domain.AuthUser) error
	DeleteNotification(ctx context.Context, user *domain.AuthUser, id int) error
	GetBroadcasts(ctx context.Context, fromDate, toDate, search string) ([]domain.Broadcast, error)
	GetBroadcastsPaged(ctx context.Context, fromDate, toDate, search string, pq domain.PageQuery) ([]domain.Broadcast, int, error)
	CreateBroadcast(ctx context.Context, user *domain.AuthUser, toUser []string, subject, message string) (int, int, error)
	DeleteBroadcast(ctx context.Context, id int) error
}

type ReportService interface {
	GetIncomeReport(ctx context.Context, fromStr, toStr string) ([]domain.IncomeReportRow, error)
	GetIncomeReportPaged(ctx context.Context, fromStr, toStr, search string, pq domain.PageQuery) ([]domain.IncomeReportRow, int, error)
	GetIncomeVsExpenses(ctx context.Context, fromStr, toStr string) (*domain.IncomeVsExpensesReport, error)
	GetIncomeVsExpensesFiltered(ctx context.Context, fromStr, toStr, search, activity string) ([]domain.IncomeVsExpensesRow, *domain.IncomeVsExpensesSummary, error)
	GetIncomeVsExpensesPaged(ctx context.Context, fromStr, toStr, search, activity string, pq domain.PageQuery) ([]domain.IncomeVsExpensesRow, int, *domain.IncomeVsExpensesSummary, error)
}

type SettingsService interface {
	GetPublicSettings(ctx context.Context) map[string]interface{}
	GetAllSettings(ctx context.Context, user *domain.AuthUser) (map[string]interface{}, error)
	SaveGeneralSetting(ctx context.Context, updates map[string]interface{}, uploads map[string]struct {
		Reader      io.Reader
		FileName    string
		ContentType string
	}) (map[string]interface{}, error)
	SaveCompanySetting(ctx context.Context, user *domain.AuthUser, data map[string]string) error
	SavePaymentSetting(ctx context.Context, data map[string]interface{}) error
	SaveEmailSetting(ctx context.Context, data map[string]string, testEmail string) error
	GetEmailTemplateByName(ctx context.Context, name string) (*domain.EmailTemplate, error)
	SaveEmailTemplate(ctx context.Context, name, subject, message string) error
	SavePermissionsSetting(ctx context.Context, permissions, clientsPermissions map[string]int) error
	ListRoles(ctx context.Context) ([]domain.RoleGroup, error)
	GetPermissionModules(ctx context.Context) []domain.PermissionModule
	CreateRole(ctx context.Context, name, description string, isAdmin bool, permissions map[string]int, inheritsFrom int) (*domain.RoleGroup, error)
	UpdateRole(ctx context.Context, id int, name, description string, isAdmin bool, permissions map[string]int, inheritsFrom int) error
	DeleteRole(ctx context.Context, id int) error
	GetPermissionAuditLogs(ctx context.Context, limit, offset int) ([]domain.PermissionAuditLog, error)
	GetPermissionAuditLogsPaged(ctx context.Context, action, search string, pq domain.PageQuery) ([]domain.PermissionAuditLog, int, error)
	SaveCustomCodeSetting(ctx context.Context, headerCode, footerCode string) error
	SaveMaintenanceModeSetting(ctx context.Context, mode int) error
	SaveLivechatSetting(ctx context.Context, data map[string]interface{}) error
	SaveWebsiteCMSSetting(ctx context.Context, data map[string]interface{}) error
	UploadWebsiteAsset(ctx context.Context, reader io.Reader, fileName, contentType string) (string, error)
}

type LanguageService interface {
	GetLanguages(ctx context.Context, onlyActive bool) ([]domain.Language, error)
	GetLanguagesPaged(ctx context.Context, onlyActive bool, search string, pq domain.PageQuery) ([]domain.Language, int, error)
	CreateLanguage(ctx context.Context, language, shortCode string, active int) (int, error)
	EditLanguage(ctx context.Context, lang domain.Language) error
	DeleteLanguage(ctx context.Context, id int) error
}

type ContactMessageService interface {
	SubmitPublicContact(ctx context.Context, input domain.SubmitContactMessageInput) (int, error)
	GetContactMessages(ctx context.Context, user *domain.AuthUser, statusFilter, search string) ([]domain.ContactMessage, error)
	GetContactMessagesPaged(ctx context.Context, user *domain.AuthUser, statusFilter, search, fromDate, toDate, converted string, pq domain.PageQuery) ([]domain.ContactMessage, int, map[string]int, error)
	UpdateContactMessage(ctx context.Context, id int, status, adminNote string) error
	ConvertToLead(ctx context.Context, user *domain.AuthUser, id, assigned int) (int, error)
	DeleteContactMessage(ctx context.Context, id int) error
}

type RealtimeEvent struct {
	Type      string      `json:"type"`
	Payload   interface{} `json:"payload,omitempty"`
	Timestamp int64       `json:"timestamp"`
}

type RealtimeHub interface {
	PublishToUser(userID int, eventType string, payload interface{})
	PublishToUsers(userIDs []int, eventType string, payload interface{})
	PublishToAdmins(eventType string, payload interface{})
}
