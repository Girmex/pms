package routes

import (
	"pms-backend/internal/adapters/inbound/http/handlers"
	appmw "pms-backend/internal/adapters/inbound/http/middleware"
	"pms-backend/internal/ports"

	"github.com/go-chi/chi/v5"
)

func RegisterProjectRoutes(
	r chi.Router,
	h *handlers.Handlers,
	settings ports.SettingsRepository,
) {
	r.Get("/projects/statuses", h.GetProjectStatuses)
	r.With(appmw.RequirePermission(settings, "project_view")).Get("/projects", h.GetProjects)
	r.With(appmw.RequirePermission(settings, "project_view")).Get("/projects/export", h.ExportProjects)
	r.With(appmw.RequirePermission(settings, "project_view")).Get("/projects/{id}", h.GetProjectDetail)
	r.With(appmw.RequirePermission(settings, "project_budget")).Get("/projects/{id}/costing", h.GetProjectCostSummary)
	r.With(appmw.RequirePermission(settings, "project_create")).Post("/projects", h.CreateProject)
	r.With(appmw.RequirePermission(settings, "project_edit")).Put("/projects", h.EditProject)
	r.With(appmw.RequirePermission(settings, "project_delete")).Delete("/projects/{id}", h.DeleteProject)
	r.With(appmw.RequirePermission(settings, "project_view")).Get("/projects/{id}/comments", h.GetProjectComments)
	r.With(appmw.RequirePermission(settings, "project_view")).Post("/projects/{id}/comments", h.CreateProjectComment)
	r.With(appmw.RequirePermission(settings, "project_view")).Get("/projects/{id}/files", h.GetProjectFiles)
	r.With(appmw.RequirePermission(settings, "project_view")).Post("/projects/{id}/files", h.UploadProjectFile)
	r.With(appmw.RequirePermission(settings, "project_edit")).Delete("/projects/files/{fileId}", h.DeleteProjectFile)
}