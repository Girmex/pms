package dto

import "pms-backend/internal/domain"

type EditGanttRequest struct {
	UpdateID     string `json:"update_id" validate:"required"`
	IsProject    bool   `json:"is_project"`
	StartingDate string `json:"starting_date" validate:"required"`
	EndingDate   string `json:"ending_date" validate:"required"`
}

type GanttItemDTO struct {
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

func FromGanttItems(src []domain.GanttItem) []GanttItemDTO {
	out := make([]GanttItemDTO, len(src))
	for i, g := range src {
		out[i] = GanttItemDTO{
			ID: g.ID, RawID: g.RawID, ProjectID: g.ProjectID, Name: g.Name,
			Start: g.Start, End: g.End, Progress: g.Progress, IsProject: g.IsProject,
			Dependencies: g.Dependencies, Status: g.Status,
		}
	}
	return out
}

type CalendarEventDTO struct {
	ID        int    `json:"id"`
	ProjectID int    `json:"project_id,omitempty"`
	IsProject bool   `json:"is_project"`
	Title     string `json:"title"`
	Start     string `json:"start"`
	End       string `json:"end"`
	Class     string `json:"class"`
}

func FromCalendarEvents(src []domain.CalendarEvent) []CalendarEventDTO {
	out := make([]CalendarEventDTO, len(src))
	for i, ev := range src {
		out[i] = CalendarEventDTO{
			ID: ev.ID, ProjectID: ev.ProjectID, IsProject: ev.IsProject,
			Title: ev.Title, Start: ev.Start, End: ev.End, Class: ev.Class,
		}
	}
	return out
}
