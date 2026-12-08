package container

import (
	"context"
	"fmt"
	"time"

	"pms-backend/internal/adapters/inbound/http/handlers"
	"pms-backend/internal/adapters/outbound/chapa"
	"pms-backend/internal/adapters/outbound/email"
	"pms-backend/internal/adapters/outbound/pdf"
	"pms-backend/internal/adapters/outbound/postgres"
	pgattendance "pms-backend/internal/adapters/outbound/postgres/attendance"
	pgchat "pms-backend/internal/adapters/outbound/postgres/chat"
	pgcollab "pms-backend/internal/adapters/outbound/postgres/collaboration"
	pgcontact "pms-backend/internal/adapters/outbound/postgres/contact_messages"
	pgexpenses "pms-backend/internal/adapters/outbound/postgres/expenses"
	pginvoices "pms-backend/internal/adapters/outbound/postgres/invoices"
	pglanguages "pms-backend/internal/adapters/outbound/postgres/languages"
	pgleads "pms-backend/internal/adapters/outbound/postgres/leads"
	pgleaves "pms-backend/internal/adapters/outbound/postgres/leaves"
	pgmeetings "pms-backend/internal/adapters/outbound/postgres/meetings"
	pgprodtax "pms-backend/internal/adapters/outbound/postgres/products_taxes"
	pgprojects "pms-backend/internal/adapters/outbound/postgres/projects"
	pgreports "pms-backend/internal/adapters/outbound/postgres/reports"
	pgsettings "pms-backend/internal/adapters/outbound/postgres/settings"
	pgtasks "pms-backend/internal/adapters/outbound/postgres/tasks"
	pgtimesheet "pms-backend/internal/adapters/outbound/postgres/timesheet"
	pgusers "pms-backend/internal/adapters/outbound/postgres/users"
	"pms-backend/internal/adapters/outbound/security"
	"pms-backend/internal/adapters/outbound/realtime"
	"pms-backend/internal/adapters/outbound/storage"
	"pms-backend/internal/application/attendance"
	"pms-backend/internal/application/auth"
	"pms-backend/internal/application/chat"
	"pms-backend/internal/application/collaboration"
	"pms-backend/internal/application/contact_messages"
	"pms-backend/internal/application/dashboard"
	"pms-backend/internal/application/estimates"
	"pms-backend/internal/application/expenses"
	"pms-backend/internal/application/gantt_calendar"
	"pms-backend/internal/application/invoices"
	"pms-backend/internal/application/languages"
	"pms-backend/internal/application/leads"
	"pms-backend/internal/application/leaves"
	"pms-backend/internal/application/meetings"
	"pms-backend/internal/application/products_taxes"
	"pms-backend/internal/application/projects"
	"pms-backend/internal/application/reports"
	"pms-backend/internal/application/settings"
	"pms-backend/internal/application/tasks"
	"pms-backend/internal/application/timesheet"
	"pms-backend/internal/application/users"
	"pms-backend/internal/config"
	"pms-backend/internal/ports"
	"pms-backend/internal/shared/logger"

	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

// Container holds all wired dependencies for the application.
// It follows a clean dependency injection pattern, avoiding the
// monolithic wiring previously done in cmd/server/main.go.
type Container struct {
	Config   *config.Config
	Logger   *zap.Logger
	Pool     *pgxpool.Pool
	Handlers *handlers.Handlers
	Realtime *realtime.Hub

	Hasher    ports.PasswordHasher
	Tokens    ports.TokenService
	FileStore ports.FileStorage
	PDFGen    ports.PDFGenerator
	ChapaGW   ports.ChapaGateway
	EmailSvc  ports.EmailService

	UserRepo        ports.UserRepository
	ProjectRepo     ports.ProjectRepository
	TaskRepo        ports.TaskRepository
	TimesheetRepo   ports.TimesheetRepository
	AttendanceRepo  ports.AttendanceRepository
	LeaveRepo       ports.LeaveRepository
	LeadRepo        ports.LeadRepository
	ProductTaxRepo  ports.ProductTaxRepository
	SettingsRepo    ports.SettingsRepository
	EstInvRepo      ports.EstimateInvoiceRepository
	ExpenseRepo     ports.ExpenseRepository
	MeetingRepo     ports.MeetingRepository
	ChatRepo        ports.ChatRepository
	CollabRepo      ports.CollaborationRepository
	ReportRepo      ports.ReportRepository
	LangRepo        ports.LanguageRepository
	ContactRepo     ports.ContactMessageRepository

	AuthSvc         ports.AuthService
	UserSvc         ports.UserService
	DashboardSvc    ports.DashboardService
	ProjectSvc      ports.ProjectService
	TaskSvc         ports.TaskService
	TimesheetSvc    ports.TimesheetService
	GanttCalSvc     ports.GanttCalendarService
	AttendanceSvc   ports.AttendanceService
	LeavesSvc       ports.LeaveService
	LeadsSvc        ports.LeadService
	ProductTaxSvc   ports.ProductTaxService
	EstimatesSvc    ports.EstimateService
	InvoicesSvc     ports.InvoiceService
	ExpensesSvc     ports.ExpenseService
	MeetingsSvc     ports.MeetingService
	ChatSvc         ports.ChatService
	CollabSvc       ports.CollaborationService
	ReportsSvc      ports.ReportService
	SettingsSvc     ports.SettingsService
	LanguagesSvc    ports.LanguageService
	ContactSvc      ports.ContactMessageService
}

// NewContainer wires all infrastructure, repository, and application
// dependencies together and returns a fully initialized Container.
func NewContainer(cfg *config.Config, logs ...*zap.Logger) (*Container, error) {
	var zapLog *zap.Logger
	if len(logs) > 0 && logs[0] != nil {
		zapLog = logs[0]
	} else {
		var err error
		zapLog, err = logger.New(cfg.AppEnv, cfg.LogLevel)
		if err != nil {
			zapLog = logger.Nop()
		}
	}
	c := &Container{Config: cfg, Logger: zapLog}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// --- Outbound Infrastructure Adapters ---
	c.Hasher = security.NewBcryptHasher(10)
	c.Tokens = security.NewJWTTokenService(cfg.JWTSecret)
	c.FileStore = storage.NewLocalStorage(cfg.UploadDir)
	c.PDFGen = pdf.NewFPDFGenerator()
	c.ChapaGW = chapa.NewHTTPChapaGateway()

	// --- PostgreSQL Connection ---
	var err error
	c.Pool, err = postgres.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, logErr(c.Logger, "database connection failed", err)
	}

	if err := postgres.RunMigrationsAndSeed(ctx, c.Pool, "migrations", c.Hasher); err != nil {
		return nil, logErr(c.Logger, "database migration failed", err)
	}

	// --- PostgreSQL Repositories ---
	c.UserRepo = pgusers.NewUserRepo(c.Pool)
	c.ProjectRepo = pgprojects.NewProjectRepo(c.Pool)
	c.TaskRepo = pgtasks.NewTaskRepo(c.Pool)
	c.TimesheetRepo = pgtimesheet.NewTimesheetRepo(c.Pool)
	c.AttendanceRepo = pgattendance.NewAttendanceRepo(c.Pool)
	c.LeaveRepo = pgleaves.NewLeaveRepo(c.Pool)
	c.LeadRepo = pgleads.NewLeadRepo(c.Pool)
	c.ProductTaxRepo = pgprodtax.NewProductTaxRepo(c.Pool)
	c.SettingsRepo = pgsettings.NewSettingsRepo(c.Pool)
	c.EstInvRepo = pginvoices.NewInvoiceRepo(c.Pool, c.ProductTaxRepo, c.SettingsRepo)
	c.ExpenseRepo = pgexpenses.NewExpenseRepo(c.Pool)
	c.MeetingRepo = pgmeetings.NewMeetingRepo(c.Pool)
	c.ChatRepo = pgchat.NewChatRepo(c.Pool)
	c.CollabRepo = pgcollab.NewCollaborationRepo(c.Pool)
	c.ReportRepo = pgreports.NewReportRepo(c.Pool, c.ProductTaxRepo)
	c.LangRepo = pglanguages.NewLanguageRepo(c.Pool)
	c.ContactRepo = pgcontact.NewContactMessageRepo(c.Pool)

	// --- Email & Realtime Adapters ---
	c.EmailSvc = email.NewSMTPEmailService(c.SettingsRepo, cfg.FrontendURL)
	c.Realtime = realtime.NewHub(cfg.FrontendURL, c.Logger)

	// --- Application Use-Case Services ---
	c.AuthSvc = auth.NewAuthService(
		c.UserRepo, c.LeadRepo, c.SettingsRepo, c.Hasher, c.Tokens, c.EmailSvc, c.FileStore, cfg.FrontendURL,
	)
	c.UserSvc = users.NewUserService(c.UserRepo, c.SettingsRepo)
	c.DashboardSvc = dashboard.NewDashboardService(
		c.ProjectRepo, c.TaskRepo, c.EstInvRepo, c.ExpenseRepo, c.LeadRepo, c.LeaveRepo,
		c.UserRepo, c.ReportRepo, c.SettingsRepo, c.AttendanceRepo, c.TimesheetRepo,
	)
	c.ProjectSvc = projects.NewProjectService(
		c.ProjectRepo, c.UserRepo, c.CollabRepo, c.SettingsRepo, c.EmailSvc, c.FileStore, cfg.FrontendURL,
	)
	c.TaskSvc = tasks.NewTaskService(
		c.TaskRepo, c.ProjectRepo, c.TimesheetRepo, c.UserRepo, c.CollabRepo, c.SettingsRepo,
		c.EmailSvc, c.FileStore, cfg.FrontendURL,
	)
	c.TimesheetSvc = timesheet.NewTimesheetService(c.TimesheetRepo)
	c.GanttCalSvc = gantt_calendar.NewGanttCalendarService(c.ProjectRepo, c.TaskRepo)
	c.AttendanceSvc = attendance.NewAttendanceService(c.AttendanceRepo)
	c.LeavesSvc = leaves.NewLeaveService(c.LeaveRepo, c.UserRepo, c.CollabRepo)
	c.LeadsSvc = leads.NewLeadService(c.LeadRepo, c.UserRepo, c.CollabRepo, c.SettingsRepo)
	c.ProductTaxSvc = products_taxes.NewProductTaxService(c.ProductTaxRepo)
	c.EstimatesSvc = estimates.NewEstimateService(
		c.EstInvRepo, c.ProductTaxRepo, c.UserRepo, c.CollabRepo, c.SettingsRepo,
		c.EmailSvc, c.PDFGen, cfg.FrontendURL,
	)
	c.InvoicesSvc = invoices.NewInvoiceService(
		c.EstInvRepo, c.ProductTaxRepo, c.UserRepo, c.CollabRepo, c.SettingsRepo,
		c.EmailSvc, c.FileStore, c.PDFGen, c.ChapaGW, cfg.FrontendURL,
	)
	c.ExpensesSvc = expenses.NewExpenseService(c.ExpenseRepo, c.UserRepo, c.CollabRepo, c.SettingsRepo, c.FileStore)
	c.MeetingsSvc = meetings.NewMeetingService(c.MeetingRepo, c.UserRepo, c.CollabRepo, c.EmailSvc, cfg.FrontendURL)
	c.ChatSvc = chat.NewChatService(c.ChatRepo, c.SettingsRepo, c.Realtime)
	c.CollabSvc = collaboration.NewCollaborationService(c.CollabRepo, c.ChatRepo, c.UserRepo, c.EmailSvc)
	c.ReportsSvc = reports.NewReportService(c.ReportRepo)
	c.SettingsSvc = settings.NewSettingsService(c.SettingsRepo, c.FileStore, c.EmailSvc)
	c.LanguagesSvc = languages.NewLanguageService(c.LangRepo)
	c.ContactSvc = contact_messages.NewContactMessageService(c.ContactRepo, c.LeadRepo, c.UserRepo, c.CollabRepo, c.Realtime)

	// --- HTTP Handlers ---
	c.Handlers = handlers.NewHandlers(
		cfg,
		c.AuthSvc,
		c.UserSvc,
		c.DashboardSvc,
		c.ProjectSvc,
		c.TaskSvc,
		c.TimesheetSvc,
		c.GanttCalSvc,
		c.AttendanceSvc,
		c.LeavesSvc,
		c.LeadsSvc,
		c.ProductTaxSvc,
		c.EstimatesSvc,
		c.InvoicesSvc,
		c.ExpensesSvc,
		c.MeetingsSvc,
		c.ChatSvc,
		c.CollabSvc,
		c.ReportsSvc,
		c.SettingsSvc,
		c.LanguagesSvc,
		c.ContactSvc,
		c.Realtime,
	)

	c.Logger.Info("Container initialized successfully")
	return c, nil
}

// Close releases all held resources (e.g., database pool and WebSocket connections).
func (c *Container) Close() {
	if c.Realtime != nil {
		c.Realtime.Close()
	}
	if c.Pool != nil {
		c.Pool.Close()
	}
}

func logErr(l *zap.Logger, msg string, err error) error {
	if l != nil {
		l.Error(msg, zap.Error(err))
	}
	return fmt.Errorf("%s: %w", msg, err)
}