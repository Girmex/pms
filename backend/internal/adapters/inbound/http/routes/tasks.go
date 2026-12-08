package routes

import (
	"pms-backend/internal/adapters/inbound/http/handlers"
	appmw "pms-backend/internal/adapters/inbound/http/middleware"
	"pms-backend/internal/ports"

	"github.com/go-chi/chi/v5"
)

func RegisterTaskRoutes(
	r chi.Router,
	h *handlers.Handlers,
	settings ports.SettingsRepository,
) {
	r.Get("/tasks/meta", h.GetTaskStatusesAndPriorities)
	r.With(appmw.RequirePermission(settings, "task_view")).Get("/tasks", h.GetTasks)
	r.With(appmw.RequirePermission(settings, "task_view")).Get("/tasks/export", h.ExportTasks)
	r.With(appmw.RequirePermission(settings, "task_view")).Get("/tasks/{id}", h.GetTaskByID)
	r.With(appmw.RequirePermission(settings, "task_create")).Post("/tasks", h.CreateTask)
	r.With(appmw.RequirePermission(settings, "task_edit")).Put("/tasks", h.EditTask)
	r.With(appmw.RequirePermission(settings, "task_status")).Patch("/tasks/status", h.UpdateTaskStatus)
	r.With(appmw.RequirePermission(settings, "task_delete")).Delete("/tasks/{id}", h.DeleteTask)
	r.With(appmw.RequirePermission(settings, "task_view")).Get("/tasks/{id}/comments", h.GetTaskComments)
	r.With(appmw.RequirePermission(settings, "task_view")).Post("/tasks/{id}/comments", h.CreateTaskComment)
	r.Delete("/comments/{commentId}", h.DeleteComment)
	r.With(appmw.RequirePermission(settings, "task_view")).Get("/tasks/{id}/files", h.GetTaskFiles)
	r.With(appmw.RequirePermission(settings, "task_view")).Post("/tasks/{id}/files", h.UploadTaskFile)
	r.With(appmw.RequirePermission(settings, "task_edit")).Delete("/tasks/files/{fileId}", h.DeleteTaskFile)
}