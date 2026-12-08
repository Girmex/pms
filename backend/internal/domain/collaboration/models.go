package collaboration

import "time"

type TodoItem struct {
	ID         int       `json:"id"`
	Todo       string    `json:"todo"`
	DueDate    string    `json:"due_date"`
	Done       int       `json:"done"`
	DaysCount  int       `json:"days_count"`
	DaysStatus string    `json:"days_status"`
	Created    time.Time `json:"created"`
}

type Note struct {
	ID          int       `json:"id"`
	Description string    `json:"description"`
	Created     time.Time `json:"created"`
}

type Notification struct {
	ID           int       `json:"id"`
	Notification string    `json:"notification"`
	Type         string    `json:"type"`
	TypeID       int       `json:"type_id"`
	FromID       int       `json:"from_id"`
	FromName     string    `json:"from_name"`
	Profile      string    `json:"profile,omitempty"`
	IsRead       int       `json:"is_read"`
	Created      time.Time `json:"created"`
}

type Broadcast struct {
	ID       int       `json:"id"`
	FromID   int       `json:"from_id"`
	FromUser string    `json:"from_user"`
	ToWhom   []string  `json:"to_whom"`
	Subject  string    `json:"subject"`
	Msg      string    `json:"msg"`
	Created  time.Time `json:"created"`
}