package dto

import (
	"time"

	"pms-backend/internal/domain"
)

type SubmitContactRequest struct {
	Name     string   `json:"name" validate:"required"`
	Email    string   `json:"email" validate:"required_without=Phone,omitempty,email"`
	Phone    string   `json:"phone" validate:"required_without=Email"`
	Service  string   `json:"service"`
	Scopes   []string `json:"scopes"`
	Location string   `json:"location"`
	Budget   string   `json:"budget"`
	Message  string   `json:"message"`
}

func (r SubmitContactRequest) ToDomainInput() domain.SubmitContactMessageInput {
	return domain.SubmitContactMessageInput{
		Name:     r.Name,
		Email:    r.Email,
		Phone:    r.Phone,
		Service:  r.Service,
		Scopes:   r.Scopes,
		Location: r.Location,
		Budget:   r.Budget,
		Message:  r.Message,
	}
}

type UpdateContactMessageRequest struct {
	Status    string `json:"status" validate:"omitempty,oneof=unread read replied archived"`
	AdminNote string `json:"admin_note"`
}

type ConvertContactToLeadRequest struct {
	Assigned int `json:"assigned"`
}

type ConvertContactToLeadResponse struct {
	LeadID int `json:"lead_id"`
}

type ContactMessageResponse struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	Service   string    `json:"service"`
	Scopes    []string  `json:"scopes"`
	Location  string    `json:"location"`
	Budget    string    `json:"budget"`
	Message   string    `json:"message"`
	Status    string    `json:"status"`
	AdminNote string    `json:"admin_note"`
	LeadID    *int      `json:"lead_id"`
	Created   time.Time `json:"created"`
}

func FromContactMessages(src []domain.ContactMessage) []ContactMessageResponse {
	out := make([]ContactMessageResponse, len(src))
	for i, m := range src {
		out[i] = ContactMessageResponse{
			ID: m.ID, Name: m.Name, Email: m.Email, Phone: m.Phone, Service: m.Service,
			Scopes: m.Scopes, Location: m.Location, Budget: m.Budget, Message: m.Message,
			Status: m.Status, AdminNote: m.AdminNote, LeadID: m.LeadID, Created: m.Created,
		}
	}
	return out
}
