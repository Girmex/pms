package expenses

import (
	"context"
	"fmt"
	"io"
	"strings"

	"pms-backend/internal/domain"
	"pms-backend/internal/domain/auth"
	"pms-backend/internal/domain/expenses"
	"pms-backend/internal/ports"
	"pms-backend/internal/shared/utils"
)

type ExpenseService struct {
	repo     ports.ExpenseRepository
	users    ports.UserRepository
	collab   ports.CollaborationRepository
	settings ports.SettingsRepository
	storage  ports.FileStorage
}

func NewExpenseService(repo ports.ExpenseRepository, users ports.UserRepository, collab ports.CollaborationRepository, settings ports.SettingsRepository, storage ports.FileStorage) *ExpenseService {
	return &ExpenseService{repo: repo, users: users, collab: collab, settings: settings, storage: storage}
}

func (s *ExpenseService) GetExpenses(ctx context.Context, user *auth.AuthUser, teamID, clientID, projectID int, fromDate, toDate, search string) ([]expenses.Expense, error) {
	return s.repo.ListExpenses(ctx, user, teamID, clientID, projectID, fromDate, toDate, search)
}

func (s *ExpenseService) GetExpensesPaged(ctx context.Context, user *auth.AuthUser, teamID, clientID, projectID int, category, fromDate, toDate, search string, pq domain.PageQuery) ([]expenses.Expense, int, error) {
	return s.repo.ListExpensesPaged(ctx, user, teamID, clientID, projectID, category, fromDate, toDate, search, pq)
}

func (s *ExpenseService) CreateExpense(ctx context.Context, user *auth.AuthUser, input expenses.SaveExpenseInput, receiptReader io.Reader, receiptName, contentType string) (int, error) {
	input.Description = strings.TrimSpace(input.Description)
	if input.Description == "" || input.Date == "" || input.Amount <= 0 {
		return 0, domain.NewError(domain.ErrBadRequest, "Description, date, and positive amount are required")
	}
	dt, err := utils.ParseDate(input.Date)
	if err != nil {
		return 0, domain.NewError(domain.ErrBadRequest, "Invalid date")
	}
	input.Date = dt.Format("2006-01-02")
	if user.IsAdmin() {
		input.Status = 1
	} else {
		input.Status = 0
		input.TeamMemberID = user.ID
	}
	if receiptReader != nil && receiptName != "" {
		saved, err := s.storage.Save("receipt", receiptName, contentType, receiptReader, utils.AllowedUploadFormats(ctx, s.settings))
		if err != nil {
			return 0, err
		}
		input.Receipt = saved.FileName
	}
	id, err := s.repo.CreateExpense(ctx, input)
	if err == nil && !user.IsAdmin() {
		utils.NotifyAdmins(ctx, s.users, s.collab, "new_expense", id, user.ID, fmt.Sprintf("%s (%.2f)", input.Description, input.Amount))
	}
	return id, err
}

func (s *ExpenseService) EditExpense(ctx context.Context, user *auth.AuthUser, input expenses.SaveExpenseInput, oldReceipt string, receiptReader io.Reader, receiptName, contentType string) error {
	input.Description = strings.TrimSpace(input.Description)
	if input.UpdateID <= 0 || input.Description == "" || input.Date == "" {
		return domain.NewError(domain.ErrBadRequest, "Valid update_id, description, and date are required")
	}
	ownerID, curStatus, err := s.repo.GetExpenseOwnerAndStatus(ctx, input.UpdateID)
	if err != nil {
		return domain.NewError(domain.ErrNotFound, "Expense not found")
	}
	if !user.IsAdmin() {
		if ownerID != user.ID || curStatus != 0 {
			return domain.NewError(domain.ErrForbidden, "Only pending expenses you submitted can be edited")
		}
		input.TeamMemberID = user.ID
		input.Status = 0
	} else if input.Status < 0 || input.Status > 2 {
		input.Status = curStatus
	}
	dt, err := utils.ParseDate(input.Date)
	if err != nil {
		return domain.NewError(domain.ErrBadRequest, "Invalid date")
	}
	input.Date = dt.Format("2006-01-02")
	input.Receipt = oldReceipt
	if receiptReader != nil && receiptName != "" {
		saved, err := s.storage.Save("receipt", receiptName, contentType, receiptReader, utils.AllowedUploadFormats(ctx, s.settings))
		if err != nil {
			return err
		}
		if oldReceipt != "" {
			s.storage.Delete("receipt", oldReceipt)
		}
		input.Receipt = saved.FileName
	}
	return s.repo.UpdateExpense(ctx, input)
}

func (s *ExpenseService) SetExpenseStatus(ctx context.Context, actor *auth.AuthUser, id, status int) error {
	if !actor.IsAdmin() {
		return domain.NewError(domain.ErrForbidden, "Access Denied")
	}
	if id <= 0 || (status != 1 && status != 2) {
		return domain.NewError(domain.ErrBadRequest, "Valid expense id and status (1=Approve, 2=Reject) are required")
	}
	tid, err := s.repo.UpdateExpenseStatus(ctx, id, status)
	if err != nil {
		return domain.NewError(domain.ErrNotFound, "Expense not found")
	}
	if tid > 0 && tid != actor.ID {
		nt := "expense_approved"
		if status == 2 {
			nt = "expense_rejected"
		}
		s.collab.CreateNotification(ctx, nt, id, actor.ID, tid, fmt.Sprintf("Expense #%d", id))
	}
	return nil
}

func (s *ExpenseService) DeleteExpense(ctx context.Context, user *auth.AuthUser, id int) error {
	if id <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Invalid expense ID")
	}
	if !user.IsAdmin() {
		ownerID, curStatus, err := s.repo.GetExpenseOwnerAndStatus(ctx, id)
		if err != nil {
			return domain.NewError(domain.ErrNotFound, "Expense not found")
		}
		if ownerID != user.ID || curStatus != 0 {
			return domain.NewError(domain.ErrForbidden, "Only pending expenses you submitted can be deleted")
		}
	}
	rec, err := s.repo.DeleteExpense(ctx, id)
	if rec != "" {
		s.storage.Delete("receipt", rec)
	}
	return err
}