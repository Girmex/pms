package leads

import "time"

type Lead struct {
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

type SaveLeadInput struct {
	UpdateID int    `json:"update_id"`
	Company  string `json:"company"`
	Value    string `json:"value"`
	Source   string `json:"source"`
	Email    string `json:"email"`
	Mobile   string `json:"mobile"`
	Status   string `json:"status"`
	Assigned int    `json:"assigned"`
}