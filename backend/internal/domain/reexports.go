package domain

import (
	"pms-backend/internal/domain/auth"
	"pms-backend/internal/domain/attendance"
	"pms-backend/internal/domain/collaboration"
	"pms-backend/internal/domain/chat"
	"pms-backend/internal/domain/contact_messages"
	"pms-backend/internal/domain/dashboard"
	"pms-backend/internal/domain/estimates"
	"pms-backend/internal/domain/expenses"
	"pms-backend/internal/domain/gantt_calendar"
	"pms-backend/internal/domain/invoices"
	"pms-backend/internal/domain/languages"
	"pms-backend/internal/domain/leads"
	"pms-backend/internal/domain/leaves"
	"pms-backend/internal/domain/meetings"
	"pms-backend/internal/domain/products_taxes"
	"pms-backend/internal/domain/projects"
	"pms-backend/internal/domain/reports"
	"pms-backend/internal/domain/settings"
	"pms-backend/internal/domain/tasks"
	"pms-backend/internal/domain/timesheet"
	"pms-backend/internal/domain/users"
)

// AuthUser is the authenticated user from the auth domain
type AuthUser = auth.AuthUser

// UserRecord is the user record with password hash
type UserRecord = auth.UserRecord

// CreateUserInput is the input for creating a user
type CreateUserInput = users.CreateUserInput

// EditUserInput is the input for editing a user
type EditUserInput = users.EditUserInput

// UserItem is the user item for listings
type UserItem = users.UserItem

// ProjectFilter is the filter for listing projects
type ProjectFilter = projects.ProjectFilter

// Project is a project
type Project = projects.Project

// StatusOption is a status option
type StatusOption = projects.StatusOption

// SaveProjectInput is the input for saving a project
type SaveProjectInput = projects.SaveProjectInput

// Task is a task
type Task = tasks.Task

// TaskFilter is the filter for listing tasks
type TaskFilter = tasks.TaskFilter

// SaveTaskInput is the input for saving a task
type SaveTaskInput = tasks.SaveTaskInput

// Comment is a comment
type Comment = tasks.Comment

// MediaFile is a media file
type MediaFile = tasks.MediaFile

// TimesheetEntry is a timesheet entry
type TimesheetEntry = timesheet.TimesheetEntry

// SaveTimesheetInput is the input for saving a timesheet
type SaveTimesheetInput = timesheet.SaveTimesheetInput

// GanttItem is a gantt chart item
type GanttItem = gantt_calendar.GanttItem

// CalendarEvent is a calendar event
type CalendarEvent = gantt_calendar.CalendarEvent

// AttendanceRecord is an attendance record
type AttendanceRecord = attendance.AttendanceRecord

// SaveAttendanceInput is the input for saving attendance
type SaveAttendanceInput = attendance.SaveAttendanceInput

// LeaveRequest is a leave request
type LeaveRequest = leaves.LeaveRequest

// SaveLeaveInput is the input for saving a leave
type SaveLeaveInput = leaves.SaveLeaveInput

// Lead is a lead
type Lead = leads.Lead

// SaveLeadInput is the input for saving a lead
type SaveLeadInput = leads.SaveLeadInput

// Product is a product from the products_taxes domain
type Product = products_taxes.Product

// Tax is a tax
type Tax = products_taxes.Tax

// Estimate is an estimate
type Estimate = estimates.Estimate

// EstimateDetail is the detailed estimate view
type EstimateDetail = estimates.EstimateDetail

// SaveEstimateInput is the input for saving an estimate
type SaveEstimateInput = estimates.SaveEstimateInput

// MilestoneInvoiceInput is the input for creating a milestone invoice
type MilestoneInvoiceInput = estimates.MilestoneInvoiceInput

// Invoice is an invoice
type Invoice = invoices.Invoice

// Payment is a payment
type Payment = invoices.Payment

// InvoiceDetail is the detailed invoice view
type InvoiceDetail = invoices.InvoiceDetail

// SaveInvoiceInput is the input for saving an invoice
type SaveInvoiceInput = invoices.SaveInvoiceInput

// ProjectCostSummary is the project cost summary
type ProjectCostSummary = invoices.ProjectCostSummary

// Expense is an expense
type Expense = expenses.Expense

// SaveExpenseInput is the input for saving an expense
type SaveExpenseInput = expenses.SaveExpenseInput

// Meeting is a meeting
type Meeting = meetings.Meeting

// SaveMeetingInput is the input for saving a meeting
type SaveMeetingInput = meetings.SaveMeetingInput

// ChatUser is a chat user
type ChatUser = chat.ChatUser

// ChatMessage is a chat message
type ChatMessage = chat.ChatMessage

// TodoItem is a todo item
type TodoItem = collaboration.TodoItem

// Note is a note
type Note = collaboration.Note

// Notification is a notification
type Notification = collaboration.Notification

// Broadcast is a broadcast
type Broadcast = collaboration.Broadcast

// IncomeReportRow is an income report row
type IncomeReportRow = reports.IncomeReportRow

// IncomeVsExpensesReport is the income vs expenses report
type IncomeVsExpensesReport = reports.IncomeVsExpensesReport

// IncomeVsExpensesRow is a single day row in income vs expenses report
type IncomeVsExpensesRow = reports.IncomeVsExpensesRow

// IncomeVsExpensesSummary is the aggregated totals for income vs expenses
type IncomeVsExpensesSummary = reports.IncomeVsExpensesSummary

// RoleGroup is a role group
type RoleGroup = settings.RoleGroup

// PermissionModule is a permission module
type PermissionModule = settings.PermissionModule

// PermissionAuditLog is a permission audit log
type PermissionAuditLog = settings.PermissionAuditLog

// FormatOption is a format option
type FormatOption = settings.FormatOption

// EmailTemplate is an email template
type EmailTemplate = settings.EmailTemplate

// Language is a language
type Language = languages.Language

// DashboardStats is the dashboard stats
type DashboardStats = dashboard.DashboardStats

// BOQLineItem is a bill of quantities line item
type BOQLineItem = estimates.BOQLineItem

// DocumentTaxLine is a tax line in a document
type DocumentTaxLine = estimates.DocumentTaxLine

// DocumentProjectItem is a project item in a document
type DocumentProjectItem = invoices.DocumentProjectItem

// StatusStat is a status stat
type StatusStat = dashboard.StatusStat

// ContactMessage is a public website inquiry message
type ContactMessage = contact_messages.ContactMessage

// SubmitContactMessageInput is the input for submitting a public contact message
type SubmitContactMessageInput = contact_messages.SubmitContactMessageInput