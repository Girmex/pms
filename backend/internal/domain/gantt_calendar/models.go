package gantt_calendar

type GanttItem struct {
	ID           string `json:"id"`
	RawID        int    `json:"raw_id"`
	ProjectID    int    `json:"project_id,omitempty"`
	Name         string `json:"name"`
	Start        string `json:"start"`
	End          string `json:"end"`
	Progress     int    `json:"progress"`
	IsProject    bool   `json:"is_project"`
	Dependencies string `json:"dependencies"`
	Status       int    `json:"status"`
}

type CalendarEvent struct {
	ID        int    `json:"id"`
	ProjectID int    `json:"project_id,omitempty"`
	IsProject bool   `json:"is_project"`
	Title     string `json:"title"`
	Start     string `json:"start"`
	End       string `json:"end"`
	Class     string `json:"class"`
}