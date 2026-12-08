package leaves

import (
	"context"
	"strings"

	"pms-backend/internal/domain"
	"pms-backend/internal/domain/auth"
	"pms-backend/internal/domain/leaves"
	"pms-backend/internal/ports"
	"pms-backend/internal/shared/utils"
)

type LeaveService struct {
	repo   ports.LeaveRepository
	users  ports.UserRepository
	collab ports.CollaborationRepository
}

func NewLeaveService(repo ports.LeaveRepository, users ports.UserRepository, collab ports.CollaborationRepository) *LeaveService {
	return &LeaveService{repo: repo, users: users, collab: collab}
}

func (s *LeaveService) GetLeaves(ctx context.Context, user *auth.AuthUser, userFilter int, search string) ([]leaves.LeaveRequest, error) {
	return s.repo.ListLeaves(ctx, user, userFilter, search)
}

func (s *LeaveService) GetLeavesPaged(ctx context.Context, user *auth.AuthUser, userFilter int, statusFilter, fromDate, toDate, search string, pq domain.PageQuery) ([]leaves.LeaveRequest, int, error) {
	return s.repo.ListLeavesPaged(ctx, user, userFilter, statusFilter, fromDate, toDate, search, pq)
}

func (s *LeaveService) CreateLeave(ctx context.Context, user *auth.AuthUser, input leaves.SaveLeaveInput) (int, error) {
	if input.LeaveDays <= 0 || input.StartingDate == "" || input.EndingDate == "" || strings.TrimSpace(input.LeaveReason) == "" {
		return 0, domain.NewError(domain.ErrBadRequest, "Leave days, dates, and reason are required")
	}
	startDt, err1 := utils.ParseDate(input.StartingDate)
	endDt, err2 := utils.ParseDate(input.EndingDate)
	if err1 != nil || err2 != nil {
		return 0, domain.NewError(domain.ErrBadRequest, "Invalid dates")
	}
	targetUser := user.ID
	if user.IsAdmin() && input.UserID > 0 {
		targetUser = input.UserID
	}
	id, err := s.repo.CreateLeave(ctx, targetUser, input.LeaveDays, startDt.Format("2006-01-02"), endDt.Format("2006-01-02"), strings.TrimSpace(input.LeaveReason))
	if err != nil {
		return 0, err
	}
	if user.IsMember() {
		utils.NotifyAdmins(ctx, s.users, s.collab, "leave_request", id, user.ID, input.LeaveReason)
	}
	return id, nil
}

func (s *LeaveService) EditLeave(ctx context.Context, user *auth.AuthUser, input leaves.SaveLeaveInput) error {
	if input.UpdateID <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Valid update_id is required")
	}
	ownerID, oldStatus, err := s.repo.GetOwnerAndStatus(ctx, input.UpdateID)
	if err != nil {
		return domain.NewError(domain.ErrNotFound, "Leave request not found")
	}
	if !user.IsAdmin() && (ownerID != user.ID || oldStatus != 0) {
		return domain.NewError(domain.ErrForbidden, "Access Denied")
	}
	startDt, err1 := utils.ParseDate(input.StartingDate)
	endDt, err2 := utils.ParseDate(input.EndingDate)
	if err1 != nil || err2 != nil {
		return domain.NewError(domain.ErrBadRequest, "Invalid dates")
	}
	targetUser := ownerID
	newStatus := oldStatus
	if user.IsAdmin() {
		if input.UserID > 0 {
			targetUser = input.UserID
		}
		newStatus = input.Status
	}
	if err := s.repo.UpdateLeave(ctx, input.UpdateID, targetUser, input.LeaveDays, startDt.Format("2006-01-02"), endDt.Format("2006-01-02"), strings.TrimSpace(input.LeaveReason), newStatus); err != nil {
		return err
	}
	if user.IsAdmin() && newStatus != oldStatus {
		if newStatus == 1 {
			s.collab.CreateNotification(ctx, "leave_request_accepted", input.UpdateID, user.ID, targetUser, input.LeaveReason)
		} else if newStatus == 2 {
			s.collab.CreateNotification(ctx, "leave_request_rejected", input.UpdateID, user.ID, targetUser, input.LeaveReason)
		}
	}
	return nil
}

func (s *LeaveService) DeleteLeave(ctx context.Context, user *auth.AuthUser, id int) error {
	if id <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Invalid leave ID")
	}
	return s.repo.DeleteLeave(ctx, id, user.ID, user.IsAdmin())
}