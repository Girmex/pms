package expenses

import "time"

type Expense struct {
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

type SaveExpenseInput struct {
	UpdateID     int
	Description  string
	Date         string
	Amount       float64
	Category     string
	Status       int
	TeamMemberID int
	ClientID     int
	ProjectID    int
	Receipt      string
}