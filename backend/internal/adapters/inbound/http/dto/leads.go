package dto

import (
	"time"

	"pms-backend/internal/domain"
)

type SaveLeadRequest struct {
	UpdateID int    `json:"update_id"`
	Company  string `json:"company" validate:"required"`
	Value    string `json:"value"`
	Source   string `json:"source"`
	Email    string `json:"email" validate:"omitempty,email"`
	Mobile   string `json:"mobile"`
	Status   string `json:"status" validate:"omitempty,oneof=new qualified discussion won lost"`
	Assigned int    `json:"assigned"`
}

func (r SaveLeadRequest) ToDomainInput() domain.SaveLeadInput {
	return domain.SaveLeadInput{
		UpdateID: r.UpdateID,
		Company:  r.Company,
		Value:    r.Value,
		Source:   r.Source,
		Email:    r.Email,
		Mobile:   r.Mobile,
		Status:   r.Status,
		Assigned: r.Assigned,
	}
}

type LeadResponse struct {
	ID           int       `json:"id"`
	CreatedBy    int       `json:"created_by"`
	Company      string    `json:"company"`
	Value        string    `json:"value"`
	Source       string    `json:"source"`
	Email        string    `json:"email"`
	Mobile       string    `json:"mobile"`
	Assigned     int       `json:"assigned"`
	AssignedName string    `json:"assigned_name"`
	Status       string    `json:"status"`
	Created      time.Time `json:"created"`
}

func FromLeads(src []domain.Lead) []LeadResponse {
	out := make([]LeadResponse, len(src))
	for i, l := range src {
		out[i] = LeadResponse{
			ID: l.ID, CreatedBy: l.CreatedBy, Company: l.Company, Value: l.Value,
			Source: l.Source, Email: l.Email, Mobile: l.Mobile,
			Assigned: l.Assigned, AssignedName: l.AssignedName, Status: l.Status, Created: l.Created,
		}
	}
	return out
}
