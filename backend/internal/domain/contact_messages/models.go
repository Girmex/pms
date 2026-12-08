package contact_messages

import "time"

type ContactMessage struct {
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

type SubmitContactMessageInput struct {
	Name     string
	Email    string
	Phone    string
	Service  string
	Scopes   []string
	Location string
	Budget   string
	Message  string
}
