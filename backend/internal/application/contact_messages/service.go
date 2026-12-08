package contact_messages

import (
	"context"
	"fmt"
	"strings"

	"pms-backend/internal/domain"
	"pms-backend/internal/domain/auth"
	"pms-backend/internal/domain/contact_messages"
	"pms-backend/internal/domain/leads"
	"pms-backend/internal/ports"
	"pms-backend/internal/shared/utils"
)

type ContactMessageService struct {
	repo     ports.ContactMessageRepository
	leads    ports.LeadRepository
	users    ports.UserRepository
	collab   ports.CollaborationRepository
	realtime ports.RealtimeHub
}

func NewContactMessageService(
	repo ports.ContactMessageRepository,
	leadsRepo ports.LeadRepository,
	users ports.UserRepository,
	collab ports.CollaborationRepository,
	rt ...ports.RealtimeHub,
) *ContactMessageService {
	var hub ports.RealtimeHub
	if len(rt) > 0 {
		hub = rt[0]
	}
	return &ContactMessageService{repo: repo, leads: leadsRepo, users: users, collab: collab, realtime: hub}
}

func (s *ContactMessageService) SubmitPublicContact(ctx context.Context, input contact_messages.SubmitContactMessageInput) (int, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Email = strings.TrimSpace(input.Email)
	input.Phone = strings.TrimSpace(input.Phone)
	input.Service = strings.TrimSpace(input.Service)
	input.Location = strings.TrimSpace(input.Location)
	input.Budget = strings.TrimSpace(input.Budget)
	input.Message = strings.TrimSpace(input.Message)

	if input.Name == "" || (input.Email == "" && input.Phone == "") {
		return 0, domain.NewError(domain.ErrBadRequest, "Name and email or phone are required")
	}

	id, err := s.repo.CreateContactMessage(ctx, input)
	if err != nil {
		return 0, err
	}

	summary := input.Name
	if input.Service != "" {
		summary = fmt.Sprintf("%s (%s)", input.Name, input.Service)
	}
	utils.NotifyAdmins(ctx, s.users, s.collab, "new_contact", id, 1, summary)
	if s.realtime != nil {
		payload := map[string]interface{}{
			"id":      id,
			"name":    input.Name,
			"email":   input.Email,
			"phone":   input.Phone,
			"service": input.Service,
			"summary": summary,
		}
		s.realtime.PublishToAdmins("contact:new", payload)
		s.realtime.PublishToAdmins("notification:new", map[string]interface{}{"type": "new_contact", "type_id": id})
	}
	return id, nil
}

func (s *ContactMessageService) GetContactMessages(ctx context.Context, user *auth.AuthUser, statusFilter, search string) ([]contact_messages.ContactMessage, error) {
	list, _, _, err := s.GetContactMessagesPaged(ctx, user, statusFilter, search, "", "", "", domain.PageQuery{All: true})
	return list, err
}

func (s *ContactMessageService) GetContactMessagesPaged(ctx context.Context, user *auth.AuthUser, statusFilter, search, fromDate, toDate, converted string, pq domain.PageQuery) ([]contact_messages.ContactMessage, int, map[string]int, error) {
	if user != nil {
		s.collab.MarkNotificationsRead(ctx, user.ID, "new_contact", 0)
	}
	return s.repo.ListContactMessagesPaged(ctx, statusFilter, search, fromDate, toDate, converted, pq)
}

func (s *ContactMessageService) UpdateContactMessage(ctx context.Context, id int, status, adminNote string) error {
	if id <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Invalid message ID")
	}
	cur, err := s.repo.GetContactMessageByID(ctx, id)
	if err != nil {
		return domain.NewError(domain.ErrNotFound, "Contact message not found")
	}
	st := strings.ToLower(strings.TrimSpace(status))
	if st == "" {
		st = cur.Status
	}
	switch st {
	case "unread", "read", "replied", "archived":
	default:
		return domain.NewError(domain.ErrBadRequest, "Invalid status; use unread, read, replied, or archived")
	}
	if err := s.repo.UpdateContactMessage(ctx, id, st, strings.TrimSpace(adminNote)); err != nil {
		return err
	}
	if s.realtime != nil {
		s.realtime.PublishToAdmins("contact:updated", map[string]interface{}{"id": id, "status": st})
	}
	return nil
}

func (s *ContactMessageService) ConvertToLead(ctx context.Context, user *auth.AuthUser, id, assigned int) (int, error) {
	if id <= 0 {
		return 0, domain.NewError(domain.ErrBadRequest, "Invalid message ID")
	}
	msg, err := s.repo.GetContactMessageByID(ctx, id)
	if err != nil {
		return 0, domain.NewError(domain.ErrNotFound, "Contact message not found")
	}
	if msg.LeadID != nil && *msg.LeadID > 0 {
		return *msg.LeadID, nil
	}
	if assigned <= 0 {
		assigned = user.ID
	}
	companyParts := []string{msg.Name}
	if len(msg.Scopes) > 0 {
		companyParts = append(companyParts, strings.Join(msg.Scopes, ", "))
	} else if msg.Service != "" {
		companyParts = append(companyParts, msg.Service)
	}
	if msg.Location != "" {
		companyParts = append(companyParts, msg.Location)
	}
	source := "Website Contact"
	if msg.Service != "" {
		source = fmt.Sprintf("Website Contact (%s)", msg.Service)
	}
	val := msg.Budget
	if val == "" {
		val = "0"
	}
	leadID, err := s.leads.CreateLead(ctx, user.ID, assigned, leads.SaveLeadInput{
		Company: strings.Join(companyParts, " — "),
		Value:   val,
		Source:  source,
		Email:   msg.Email,
		Mobile:  msg.Phone,
		Status:  "new",
	})
	if err != nil {
		return 0, err
	}
	_ = s.repo.LinkLeadToContactMessage(ctx, id, leadID)
	if assigned != user.ID {
		s.collab.CreateNotification(ctx, "new_lead", leadID, user.ID, assigned, msg.Name)
	}
	if s.realtime != nil {
		s.realtime.PublishToAdmins("contact:updated", map[string]interface{}{"id": id, "lead_id": leadID})
		if assigned != user.ID {
			s.realtime.PublishToUser(assigned, "notification:new", map[string]interface{}{"type": "new_lead", "type_id": leadID})
		}
	}
	return leadID, nil
}

func (s *ContactMessageService) DeleteContactMessage(ctx context.Context, id int) error {
	if id <= 0 {
		return domain.NewError(domain.ErrBadRequest, "Invalid message ID")
	}
	if err := s.repo.DeleteContactMessage(ctx, id); err != nil {
		return err
	}
	if s.realtime != nil {
		s.realtime.PublishToAdmins("contact:updated", map[string]interface{}{"id": id, "deleted": true})
	}
	return nil
}
