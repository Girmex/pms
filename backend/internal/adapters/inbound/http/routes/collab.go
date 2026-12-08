package routes

import (
	"pms-backend/internal/adapters/inbound/http/handlers"
	appmw "pms-backend/internal/adapters/inbound/http/middleware"
	"pms-backend/internal/ports"

	"github.com/go-chi/chi/v5"
)

func RegisterCollabRoutes(
	r chi.Router,
	h *handlers.Handlers,
	settings ports.SettingsRepository,
) {
	r.With(appmw.RequirePermission(settings, "todo_view")).Get("/todo", h.GetTodos)
	r.With(appmw.RequirePermission(settings, "todo_view")).Get("/todo/export", h.ExportTodos)
	r.With(appmw.RequirePermission(settings, "todo_view")).Post("/todo", h.CreateTodo)
	r.With(appmw.RequirePermission(settings, "todo_view")).Put("/todo", h.EditTodo)
	r.With(appmw.RequirePermission(settings, "todo_view")).Patch("/todo/status", h.UpdateTodoStatus)
	r.With(appmw.RequirePermission(settings, "todo_view")).Delete("/todo/{id}", h.DeleteTodo)

	r.With(appmw.RequirePermission(settings, "notes_view")).Get("/notes", h.GetNotes)
	r.With(appmw.RequirePermission(settings, "notes_view")).Post("/notes", h.CreateNote)
	r.With(appmw.RequirePermission(settings, "notes_view")).Put("/notes", h.EditNote)
	r.With(appmw.RequirePermission(settings, "notes_view")).Delete("/notes/{id}", h.DeleteNote)
}