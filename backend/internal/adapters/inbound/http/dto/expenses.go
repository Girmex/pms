package dto

import (
	"time"

	"pms-backend/internal/domain"
)

type SaveExpenseRequest struct {
	UpdateID     int     `json:"update_id"`
	Description  string  `json:"description" validate:"required"`
	Date         string  `json:"date"`
	Amount       float64 `json:"amount" validate:"gt=0"`
	Category     string  `json:"category"`
	Status       int     `json:"status" validate:"gte=0"`
	TeamMemberID int     `json:"team_member_id"`
	ClientID     int     `json:"client_id"`
	ProjectID    int     `json:"project_id"`
	OldReceipt   string  `json:"old_receipt"`
}

func (r SaveExpenseRequest) ToDomainInput() domain.SaveExpenseInput {
	return domain.SaveExpenseInput{
		UpdateID:     r.UpdateID,
		Description:  r.Description,
		Date:         r.Date,
		Amount:       r.Amount,
		Category:     r.Category,
		Status:       r.Status,
		TeamMemberID: r.TeamMemberID,
		ClientID:     r.ClientID,
		ProjectID:    r.ProjectID,
	}
}

type ExpenseResponse struct {
	ID             int       `json:"id"`
	Description    string    `json:"description"`
	Date           string    `json:"date"`
	Amount         float64   `json:"amount"`
	Category       string    `json:"category"`
	Status         int       `json:"status"`
	StatusLabel    string    `json:"status_label"`
	TeamMemberID   *int      `json:"team_member_id"`
	TeamMemberName string    `json:"team_member_name"`
	ClientID       *int      `json:"client_id"`
	ClientName     string    `json:"client_name"`
	ProjectID      *int      `json:"project_id"`
	ProjectTitle   string    `json:"project_title"`
	Receipt        string    `json:"receipt"`
	Created        time.Time `json:"created"`
}

func FromExpenses(src []domain.Expense) []ExpenseResponse {
	out := make([]ExpenseResponse, len(src))
	for i, e := range src {
		out[i] = ExpenseResponse{
			ID: e.ID, Description: e.Description, Date: e.Date, Amount: e.Amount,
			Category: e.Category, Status: e.Status, StatusLabel: e.StatusLabel,
			TeamMemberID: e.TeamMemberID, TeamMemberName: e.TeamMemberName,
			ClientID: e.ClientID, ClientName: e.ClientName,
			ProjectID: e.ProjectID, ProjectTitle: e.ProjectTitle,
			Receipt: e.Receipt, Created: e.Created,
		}
	}
	return out
}
