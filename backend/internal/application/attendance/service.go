package attendance

import (
	"context"
	"strings"
	"time"

	"pms-backend/internal/domain"
	"pms-backend/internal/domain/attendance"
	"pms-backend/internal/domain/auth"
	"pms-backend/internal/ports"
	"pms-backend/internal/shared/utils"
)

type AttendanceService struct {
	repo ports.AttendanceRepository
}

func NewAttendanceService(repo ports.AttendanceRepository) *AttendanceService {
	return &AttendanceService{repo: repo}
}

func (s *AttendanceService) ToggleAttendance(ctx context.Context, user *auth.AuthUser) (string, int, error) {
	if openID, err := s.repo.FindOpenAttendanceID(ctx, user.ID); err == nil && openID > 0 {
		if err := s.repo.CloseAttendance(ctx, openID); err != nil {
			return "", 0, err
		}
		return "checked_out", openID, nil
	}
	id, err := s.repo.OpenAttendance(ctx, user.ID)
	return "checked_in", id, err
}

func (s *AttendanceService) GetAttendance(ctx context.Context, user *auth.AuthUser, userFilter int, fromDate, toDate, search string) ([]attendance.AttendanceRecord, error) {
	return s.repo.ListAttendance(ctx, user, userFilter, fromDate, toDate, search)
}

func (s *AttendanceService) GetAttendancePaged(ctx context.Context, user *auth.AuthUser, userFilter int, fromDate, toDate, search string, pq domain.PageQuery) ([]attendance.AttendanceRecord, int, error) {
	return s.repo.ListAttendancePaged(ctx, user, userFilter, fromDate, toDate, search, pq)
}

func (s *AttendanceService) CreateAttendance(ctx context.Context, user *auth.AuthUser, input attendance.SaveAttendanceInput) (int, error) {
	targetUser := user.ID
	if user.IsAdmin() && input.UserID > 0 {
		targetUser = input.UserID
	}
	checkIn := time.Now()
	if strings.TrimSpace(input.CheckIn) != "" {
		if parsed, err := utils.ParseDateTime(input.CheckIn); err == nil {
			checkIn = parsed
		}
	}
	var checkOut *time.Time
	if strings.TrimSpace(input.CheckOut) != "" {
		if parsed, err := utils.ParseDateTime(input.CheckOut); err == nil {
			checkOut = &parsed
		}
	}
	return s.repo.CreateAttendance(ctx, targetUser, input.Note, checkIn, checkOut)
}

func (s *AttendanceService) EditAttendance(ctx context.Context, user *auth.AuthUser, input attendance.SaveAttendanceInput) error {
	if input.UpdateID <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Valid update_id is required")
	}
	ownerID, err := s.repo.GetOwnerID(ctx, input.UpdateID)
	if err != nil {
		return domain.NewError(domain.ErrNotFound, "Attendance record not found")
	}
	if !user.IsAdmin() && ownerID != user.ID {
		return domain.NewError(domain.ErrForbidden, "Access Denied")
	}
	targetUser := ownerID
	if user.IsAdmin() && input.UserID > 0 {
		targetUser = input.UserID
	}
	var ciPtr, coPtr *time.Time
	if strings.TrimSpace(input.CheckIn) != "" {
		if parsed, err := utils.ParseDateTime(input.CheckIn); err == nil {
			ciPtr = &parsed
		}
	}
	if strings.TrimSpace(input.CheckOut) != "" {
		if parsed, err := utils.ParseDateTime(input.CheckOut); err == nil {
			coPtr = &parsed
		}
	}
	return s.repo.UpdateAttendance(ctx, input.UpdateID, targetUser, input.Note, ciPtr, coPtr)
}

func (s *AttendanceService) DeleteAttendance(ctx context.Context, user *auth.AuthUser, id int) error {
	if id <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Invalid attendance ID")
	}
	return s.repo.DeleteAttendance(ctx, id, user.ID, user.IsAdmin())
}