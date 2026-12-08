package leads

import (
	"context"
	"strings"

	"pms-backend/internal/domain"
	"pms-backend/internal/domain/auth"
	"pms-backend/internal/domain/leads"
	"pms-backend/internal/ports"
)

type LeadService struct {
	repo     ports.LeadRepository
	users    ports.UserRepository
	collab   ports.CollaborationRepository
	settings ports.SettingsRepository
}

func NewLeadService(repo ports.LeadRepository, users ports.UserRepository, collab ports.CollaborationRepository, settings ports.SettingsRepository) *LeadService {
	return &LeadService{repo: repo, users: users, collab: collab, settings: settings}
}

func (s *LeadService) CreatePublicQuote(ctx context.Context, input leads.SaveLeadInput) (int, error) {
	input.Company = strings.TrimSpace(input.Company)
	input.Email = strings.TrimSpace(input.Email)
	input.Mobile = strings.TrimSpace(input.Mobile)
	if input.Company == "" || (input.Email == "" && input.Mobile == "") {
		return 0, domain.NewError(domain.ErrBadRequest, "Name/Company and email or phone are required")
	}
	if strings.TrimSpace(input.Source) == "" {
		input.Source = "Website Finishing Quote"
	}
	if strings.TrimSpace(input.Value) == "" {
		input.Value = "0"
	}
	input.Status = "new"

	adminIDs, _ := s.users.GetAdminIDs(ctx)
	ownerID := 1
	if len(adminIDs) > 0 {
		ownerID = adminIDs[0]
	}
	id, err := s.repo.CreateLead(ctx, ownerID, ownerID, input)
	if err != nil {
		return 0, err
	}
	for _, aid := range adminIDs {
		s.collab.CreateNotification(ctx, "new_lead", id, ownerID, aid, input.Company)
	}
	return id, nil
}

func (s *LeadService) GetLeads(ctx context.Context, user *auth.AuthUser, assignedFilter int, statusFilter, search string) ([]leads.Lead, error) {
	list, _, err := s.GetLeadsPaged(ctx, user, assignedFilter, statusFilter, "", "", search, domain.PageQuery{All: true})
	return list, err
}

func (s *LeadService) GetLeadsPaged(ctx context.Context, user *auth.AuthUser, assignedFilter int, statusFilter, fromDate, toDate, search string, pq domain.PageQuery) ([]leads.Lead, int, error) {
	s.collab.MarkNotificationsRead(ctx, user.ID, "new_lead", 0)
	canViewAll := user.IsAdmin() || s.settings.HasPermission(ctx, user.GroupID, "lead_view_all")
	return s.repo.ListLeadsPaged(ctx, user, canViewAll, assignedFilter, statusFilter, fromDate, toDate, search, pq)
}

func (s *LeadService) CreateLead(ctx context.Context, user *auth.AuthUser, input leads.SaveLeadInput) (int, error) {
	input.Company = strings.TrimSpace(input.Company)
	input.Email = strings.TrimSpace(input.Email)
	if input.Company == "" || input.Email == "" {
		return 0, domain.NewError(domain.ErrBadRequest, "Company and email are required")
	}
	if input.Status == "" {
		input.Status = "new"
	}
	assigned := input.Assigned
	if assigned <= 0 {
		assigned = user.ID
	}
	id, err := s.repo.CreateLead(ctx, user.ID, assigned, input)
	if err != nil {
		return 0, err
	}
	if assigned != user.ID {
		s.collab.CreateNotification(ctx, "new_lead", id, user.ID, assigned, input.Company)
	}
	return id, nil
}

func (s *LeadService) EditLead(ctx context.Context, user *auth.AuthUser, input leads.SaveLeadInput) error {
	if input.UpdateID <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Valid update_id is required")
	}
	canViewAll := user.IsAdmin() || s.settings.HasPermission(ctx, user.GroupID, "lead_view_all")
	if !canViewAll {
		createdBy, curAssigned, err := s.repo.GetLeadOwnerAndAssigned(ctx, input.UpdateID)
		if err != nil {
			return domain.NewError(domain.ErrNotFound, "Lead not found")
		}
		if createdBy != user.ID && curAssigned != user.ID {
			return domain.NewError(domain.ErrForbidden, "Access Denied")
		}
	}
	assigned := input.Assigned
	if assigned <= 0 {
		assigned = user.ID
	}
	input.Company = strings.TrimSpace(input.Company)
	input.Email = strings.TrimSpace(input.Email)
	return s.repo.UpdateLead(ctx, assigned, input)
}

func (s *LeadService) DeleteLead(ctx context.Context, user *auth.AuthUser, id int) error {
	if id <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Invalid lead ID")
	}
	canViewAll := user.IsAdmin() || s.settings.HasPermission(ctx, user.GroupID, "lead_view_all")
	if !canViewAll {
		createdBy, curAssigned, err := s.repo.GetLeadOwnerAndAssigned(ctx, id)
		if err != nil {
			return domain.NewError(domain.ErrNotFound, "Lead not found")
		}
		if createdBy != user.ID && curAssigned != user.ID {
			return domain.NewError(domain.ErrForbidden, "Access Denied")
		}
	}
	return s.repo.DeleteLead(ctx, id)
}