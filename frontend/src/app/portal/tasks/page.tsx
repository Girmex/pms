"use client";

import React, { Suspense, useEffect, useState, useCallback } from "react";
import { useSearchParams } from "next/navigation";
import { AppShell } from "@/components/AppShell";
import { useAuth } from "@/context/AuthContext";
import { useToast } from "@/context/ToastContext";
import { apiFetch, DEFAULT_PAGE_SIZE, formatDateTimeStr, type PaginationMeta } from "@/lib/api";
import { Badge, Modal, Pagination, ExportExcelButton } from "@/components/UI";
import { Plus, LayoutGrid, List, Edit2, Trash2, MessageSquare, Paperclip, Timer, Send, Download, GripVertical, Calendar, Folder } from "lucide-react";

interface Task {
  id: number;
  project_id: number;
  project_title: string;
  title: string;
  description: string;
  starting_date: string;
  due_date: string;
  priority: number;
  priority_title: string;
  priority_class: string;
  status: number;
  status_title: string;
  status_class: string;
  users: { id: number; full_name: string; short_name: string }[];
  user_ids: number[];
  comments_count: number;
  files_count: number;
  days_left: number;
  days_status: string;
  timer_running: boolean;
}

interface RefItem { id: number; title: string; class?: string; }

function TasksContent() {
  const searchParams = useSearchParams();
  const initialProject = searchParams.get("project_id") || searchParams.get("project") || "";
  const { isAdmin, isClient, hasPermission, tr } = useAuth();
  const toast = useToast();

  const [tasks, setTasks] = useState<Task[]>([]);
  const [statuses, setStatuses] = useState<RefItem[]>([]);
  const [priorities, setPriorities] = useState<RefItem[]>([]);
  const [projects, setProjects] = useState<{ id: number; title: string }[]>([]);
  const [teamUsers, setTeamUsers] = useState<{ id: number; full_name: string }[]>([]);
  const [viewMode, setViewMode] = useState<"kanban" | "list">("kanban");

  const [projectFilter, setProjectFilter] = useState(initialProject);
  const [statusFilter, setStatusFilter] = useState("");
  const [priorityFilter, setPriorityFilter] = useState("");
  const [userFilter, setUserFilter] = useState("");
  const [upcomingFilter, setUpcomingFilter] = useState("");
  const [search, setSearch] = useState("");
  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(DEFAULT_PAGE_SIZE);
  const [pagination, setPagination] = useState<PaginationMeta | null>(null);

  const [modalOpen, setModalOpen] = useState(false);
  const [editingId, setEditingId] = useState<number | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [draggedTaskId, setDraggedTaskId] = useState<number | null>(null);
  const [dragOverStatus, setDragOverStatus] = useState<number | null>(null);
  const [form, setForm] = useState({
    project_id: 0,
    title: "",
    description: "",
    starting_date: "",
    due_date: "",
    priority: 2,
    status: 1,
    users: [] as number[],
    send_email_notification: false,
  });

  const [detailTask, setDetailTask] = useState<Task | null>(null);
  const [detailTab, setDetailTab] = useState<"comments" | "files">("comments");
  const [comments, setComments] = useState<{ id: number; message: string; full_name: string; created: string; can_delete: boolean }[]>([]);
  const [files, setFiles] = useState<{ id: number; file_name: string; file_size: string; uploader: string }[]>([]);
  const [commentText, setCommentText] = useState("");
  const [attachFile, setAttachFile] = useState<File | null>(null);

  const canView = isAdmin || hasPermission("task_view");
  const canViewProjects = isAdmin || hasPermission("project_view");
  const buildFilterParams = useCallback(() => {
    const qs = new URLSearchParams();
    if (projectFilter) qs.set("project_id", projectFilter);
    if (statusFilter) qs.set("status", statusFilter);
    if (priorityFilter) qs.set("priority", priorityFilter);
    if (userFilter) qs.set("user", userFilter);
    if (upcomingFilter) qs.set("upcoming", upcomingFilter);
    if (search) qs.set("search", search);
    return qs;
  }, [projectFilter, statusFilter, priorityFilter, userFilter, upcomingFilter, search]);

  const load = useCallback(async () => {
    if (!canView) return;
    try {
      const qs = buildFilterParams();
      qs.set("page", String(page));
      qs.set("per_page", String(perPage));

      const [tRes, metaRes, pRes, uRes] = await Promise.all([
        apiFetch<Task[]>(`/api/tasks?${qs.toString()}`),
        apiFetch<{ statuses: RefItem[]; priorities: RefItem[] }>("/api/tasks/meta"),
        canViewProjects ? apiFetch<{ id: number; title: string }[]>("/api/projects?all=1").catch(() => ({ data: [] })) : Promise.resolve({ data: [] }),
        !isClient ? apiFetch<{ id: number; full_name: string }[]>("/api/users/team?all=1").catch(() => ({ data: [] })) : Promise.resolve({ data: [] }),
      ]);
      setTasks(tRes.data || []);
      setPagination(tRes.pagination || null);
      setStatuses(metaRes.data?.statuses || []);
      setPriorities(metaRes.data?.priorities || []);
      setProjects(pRes.data || []);
      setTeamUsers(uRes.data || []);
    } catch (err: unknown) {
      toast.error(err instanceof Error ? err.message : tr("Failed to load tasks"));
    }
  }, [canView, canViewProjects, isClient, buildFilterParams, page, perPage, toast, tr]);

  useEffect(() => {
    load();
  }, [load]);

  const openCreate = () => {
    const today = new Date().toISOString().slice(0, 10);
    setEditingId(null);
    setForm({
      project_id: Number(projectFilter) || projects[0]?.id || 0,
      title: "",
      description: "",
      starting_date: today,
      due_date: today,
      priority: 2,
      status: 1,
      users: [],
      send_email_notification: false,
    });
    setModalOpen(true);
  };

  const openEdit = (tk: Task) => {
    setEditingId(tk.id);
    setForm({
      project_id: tk.project_id,
      title: tk.title,
      description: tk.description,
      starting_date: tk.starting_date,
      due_date: tk.due_date,
      priority: tk.priority,
      status: tk.status,
      users: tk.user_ids || [],
      send_email_notification: false,
    });
    setModalOpen(true);
  };

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault();
    setSubmitting(true);
    try {
      if (editingId) {
        await apiFetch("/api/tasks", { method: "PUT", body: JSON.stringify({ ...form, update_id: editingId }) });
        toast.success(tr("Task updated successfully."));
      } else {
        await apiFetch("/api/tasks", { method: "POST", body: JSON.stringify(form) });
        toast.success(tr("Task created successfully."));
      }
      setModalOpen(false);
      await load();
    } catch (err: unknown) {
      toast.error(err instanceof Error ? err.message : tr("Failed to save task"));
    } finally {
      setSubmitting(false);
    }
  };

  const handleStatusChange = async (taskId: number, statusId: number) => {
    try {
      await apiFetch("/api/tasks/status", {
        method: "PATCH",
        body: JSON.stringify({ id: taskId, status: statusId }),
      });
      toast.success(tr("Task status updated."));
      await load();
    } catch (err: unknown) {
      toast.error(err instanceof Error ? err.message : tr("Failed to update status"));
    }
  };

  const handleDelete = async (id: number) => {
    if (!confirm(tr("Delete this task?"))) return;
    try {
      await apiFetch(`/api/tasks/${id}`, { method: "DELETE" });
      toast.success(tr("Task deleted."));
      await load();
    } catch (err: unknown) {
      toast.error(err instanceof Error ? err.message : tr("Failed to delete task"));
    }
  };

  const openDetail = async (tk: Task) => {
    setDetailTask(tk);
    setDetailTab("comments");
    try {
      const [cRes, fRes] = await Promise.all([
        apiFetch<typeof comments>(`/api/tasks/${tk.id}/comments`),
        apiFetch<typeof files>(`/api/tasks/${tk.id}/files`),
      ]);
      setComments(cRes.data || []);
      setFiles(fRes.data || []);
    } catch (err: unknown) {
      toast.error(err instanceof Error ? err.message : tr("Failed to load task details"));
    }
  };

  const sendComment = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!detailTask || !commentText.trim()) return;
    try {
      await apiFetch(`/api/tasks/${detailTask.id}/comments`, {
        method: "POST",
        body: JSON.stringify({ message: commentText }),
      });
      setCommentText("");
      toast.success(tr("Comment posted."));
      await openDetail(detailTask);
      await load();
    } catch (err: unknown) {
      toast.error(err instanceof Error ? err.message : tr("Failed to post comment"));
    }
  };

  const uploadTaskFile = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!detailTask || !attachFile) return;
    try {
      const fd = new FormData();
      fd.append("file", attachFile);
      await apiFetch(`/api/tasks/${detailTask.id}/files`, { method: "POST", body: fd });
      setAttachFile(null);
      toast.success(tr("Attachment uploaded."));
      await openDetail(detailTask);
      await load();
    } catch (err: unknown) {
      toast.error(err instanceof Error ? err.message : tr("File upload failed"));
    }
  };

  const canCreate = isAdmin || hasPermission("task_create");
  const canEdit = isAdmin || hasPermission("task_edit");
  const canDelete = isAdmin || hasPermission("task_delete");
  const canStatus = isAdmin || hasPermission("task_status");

  return (
    <AppShell title="Tasks" permission="task_view">
      <div className="space-y-5">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex flex-wrap items-center gap-2">
            <input className="input w-48" placeholder={tr("Search tasks...")} value={search} onChange={(e) => { setSearch(e.target.value); setPage(1); }} />
            <select className="input w-40" value={projectFilter} onChange={(e) => { setProjectFilter(e.target.value); setPage(1); }}>
              <option value="">{tr("All Projects")}</option>
              {projects.map((p) => (
                <option key={p.id} value={p.id}>{p.title}</option>
              ))}
            </select>
            <select className="input w-36" value={statusFilter} onChange={(e) => { setStatusFilter(e.target.value); setPage(1); }}>
              <option value="">{tr("All Statuses")}</option>
              {statuses.map((st) => (
                <option key={st.id} value={st.id}>{tr(st.title)}</option>
              ))}
            </select>
            <select className="input w-36" value={priorityFilter} onChange={(e) => { setPriorityFilter(e.target.value); setPage(1); }}>
              <option value="">{tr("All Priorities")}</option>
              {priorities.map((pr) => (
                <option key={pr.id} value={pr.id}>{tr(pr.title)}</option>
              ))}
            </select>
            {!isClient && (
              <select className="input w-36" value={userFilter} onChange={(e) => { setUserFilter(e.target.value); setPage(1); }}>
                <option value="">{tr("All Members")}</option>
                {teamUsers.map((u) => (
                  <option key={u.id} value={u.id}>{u.full_name}</option>
                ))}
              </select>
            )}
            <select className="input w-36" value={upcomingFilter} onChange={(e) => { setUpcomingFilter(e.target.value); setPage(1); }}>
              <option value="">{tr("Any Time")}</option>
              <option value="1">{tr("Today")}</option>
              <option value="7">{tr("Next 7 Days")}</option>
              <option value="30">{tr("Next 30 Days")}</option>
            </select>
          </div>

          <div className="flex items-center gap-2">
            <div className="inline-flex rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:!bg-slate-800 p-0.5">
              <button
                onClick={() => setViewMode("kanban")}
                className={`p-1.5 rounded-md transition ${viewMode === "kanban" ? "bg-slate-100 dark:!bg-slate-700 text-primary" : "text-slate-500 dark:text-slate-400 hover:text-slate-700 dark:hover:text-slate-200"}`}
                title={tr("Grid view")}
              >
                <LayoutGrid className="w-4 h-4" />
              </button>
              <button
                onClick={() => setViewMode("list")}
                className={`p-1.5 rounded-md transition ${viewMode === "list" ? "bg-slate-100 dark:!bg-slate-700 text-primary" : "text-slate-500 dark:text-slate-400 hover:text-slate-700 dark:hover:text-slate-200"}`}
                title={tr("List view")}
              >
                <List className="w-4 h-4" />
              </button>
            </div>
            <ExportExcelButton endpoint="/api/tasks/export" params={buildFilterParams} />
            {canCreate && (
              <button onClick={openCreate} className="btn-primary">
                <Plus className="w-4 h-4" /> {tr("New Task")}
              </button>
            )}
          </div>
        </div>

        {viewMode === "kanban" ? (
          <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-4 gap-4 items-start">
            {statuses.map((st) => {
              const colTasks = tasks.filter((t) => t.status === st.id);
              const accentDot =
                st.class === "danger"
                  ? "bg-rose-500"
                  : st.class === "warning"
                  ? "bg-amber-500"
                  : st.class === "success"
                  ? "bg-emerald-500"
                  : st.class === "primary"
                  ? "bg-primary"
                  : "bg-sky-500";
              const isDropTarget = dragOverStatus === st.id;
              return (
                <div
                  key={st.id}
                  onDragOver={(e) => {
                    if (!canStatus || draggedTaskId === null) return;
                    e.preventDefault();
                    if (dragOverStatus !== st.id) setDragOverStatus(st.id);
                  }}
                  onDragLeave={() => {
                    if (dragOverStatus === st.id) setDragOverStatus(null);
                  }}
                  onDrop={(e) => {
                    e.preventDefault();
                    setDragOverStatus(null);
                    if (!canStatus || draggedTaskId === null) return;
                    const task = tasks.find((x) => x.id === draggedTaskId);
                    setDraggedTaskId(null);
                    if (task && task.status !== st.id) {
                      handleStatusChange(task.id, st.id);
                    }
                  }}
                  className={`rounded-xl p-3.5 space-y-3 border transition-all min-h-[220px] ${
                    isDropTarget
                      ? "theme-tint dark:!bg-slate-800/90 border-primary/60 ring-2 ring-primary/30"
                      : "bg-slate-100/90 dark:!bg-slate-900/90 border-slate-200 dark:border-slate-800"
                  }`}
                >
                  <div className="flex items-center justify-between px-1 pb-1 border-b border-slate-200/80 dark:border-slate-800">
                    <div className="flex items-center gap-2">
                      <span className={`w-2 h-2 rounded-full ${accentDot}`} />
                      <span className="text-xs font-bold uppercase tracking-wider text-slate-700 dark:text-slate-200">
                        {tr(st.title)}
                      </span>
                    </div>
                    <Badge variant={st.class}>{colTasks.length}</Badge>
                  </div>
                  <div className="space-y-3">
                    {colTasks.map((tk) => (
                      <div
                        key={tk.id}
                        draggable={canStatus}
                        onDragStart={() => setDraggedTaskId(tk.id)}
                        onDragEnd={() => {
                          setDraggedTaskId(null);
                          setDragOverStatus(null);
                        }}
                        className={`bg-white dark:!bg-slate-800/95 hover:dark:!bg-slate-800 rounded-xl p-3.5 border border-slate-200 dark:border-slate-700/80 hover:border-slate-300 dark:hover:border-slate-600 shadow-sm hover:shadow-md transition-all space-y-2.5 ${
                          canStatus ? "cursor-grab active:cursor-grabbing" : ""
                        } ${draggedTaskId === tk.id ? "opacity-60 scale-[0.98]" : ""}`}
                      >
                        <div className="flex items-start justify-between gap-2">
                          <div className="flex items-start gap-1.5 min-w-0">
                            {canStatus && <GripVertical className="w-3.5 h-3.5 text-slate-400 dark:text-slate-500 shrink-0 mt-0.5" />}
                            <button onClick={() => openDetail(tk)} className="text-left font-semibold text-sm text-slate-900 dark:text-slate-100 hover:text-primary leading-snug break-words">
                              {tk.title}
                            </button>
                          </div>
                          <Badge variant={tk.priority_class}>{tr(tk.priority_title)}</Badge>
                        </div>

                        {tk.description ? (
                          <p className="text-xs text-slate-500 dark:text-slate-400 line-clamp-2 leading-relaxed">
                            {tk.description}
                          </p>
                        ) : null}

                        <div className="flex items-center justify-between gap-2 text-xs text-slate-500 dark:text-slate-400">
                          <span className="inline-flex items-center gap-1.5 truncate max-w-[65%] px-2 py-0.5 rounded-md bg-slate-100 dark:!bg-slate-900/70 text-slate-600 dark:text-slate-300 font-medium">
                            <Folder className="w-3 h-3 text-slate-400 shrink-0" />
                            <span className="truncate">{tk.project_title || "-"}</span>
                          </span>
                          {tk.days_status ? (
                            <span
                              className={`text-[11px] font-semibold shrink-0 ${
                                tk.days_status === "Overdue" && st.id !== 4
                                  ? "text-rose-600 dark:text-rose-400"
                                  : "text-slate-500 dark:text-slate-400"
                              }`}
                            >
                              {tk.days_left} {tr("days")} {tr(tk.days_status)}
                            </span>
                          ) : null}
                        </div>

                        <div className="flex items-center justify-between text-[11px] text-slate-500 dark:text-slate-400">
                          <span className="inline-flex items-center gap-1">
                            <Calendar className="w-3 h-3" />
                            {tk.due_date}
                          </span>
                          {tk.timer_running && (
                            <span className="flex items-center gap-1 text-rose-600 dark:text-rose-400 font-semibold">
                              <Timer className="w-3 h-3 animate-pulse" /> {tr("Running")}
                            </span>
                          )}
                        </div>

                        {canStatus && (
                          <select
                            className="input py-1 text-xs dark:!bg-slate-900/80"
                            value={tk.status}
                            onChange={(e) => handleStatusChange(tk.id, Number(e.target.value))}
                          >
                            {statuses.map((opt) => (
                              <option key={opt.id} value={opt.id}>{tr(opt.title)}</option>
                            ))}
                          </select>
                        )}

                        <div className="flex items-center justify-between pt-2 border-t border-slate-100 dark:border-slate-700/70">
                          <div className="flex items-center gap-3 text-xs text-slate-400 dark:text-slate-400">
                            <button onClick={() => openDetail(tk)} className="flex items-center gap-1 hover:text-primary transition-colors" title={tr("Comments")}>
                              <MessageSquare className="w-3.5 h-3.5" /> {tk.comments_count}
                            </button>
                            <button onClick={() => openDetail(tk)} className="flex items-center gap-1 hover:text-primary transition-colors" title={tr("Attachments")}>
                              <Paperclip className="w-3.5 h-3.5" /> {tk.files_count}
                            </button>
                          </div>
                          <div className="flex items-center gap-2">
                            {tk.users && tk.users.length > 0 && (
                              <div className="flex -space-x-1.5">
                                {tk.users.slice(0, 3).map((usr) => (
                                  <span
                                    key={usr.id}
                                    title={usr.full_name}
                                    className="w-6 h-6 rounded-full bg-slate-700 dark:bg-slate-600 text-white text-[10px] font-bold flex items-center justify-center ring-2 ring-white dark:ring-slate-800"
                                  >
                                    {usr.short_name}
                                  </span>
                                ))}
                                {tk.users.length > 3 && (
                                  <span className="w-6 h-6 rounded-full bg-slate-200 dark:bg-slate-700 text-slate-700 dark:text-slate-200 text-[10px] font-bold flex items-center justify-center ring-2 ring-white dark:ring-slate-800">
                                    +{tk.users.length - 3}
                                  </span>
                                )}
                              </div>
                            )}
                            <div className="flex items-center gap-1">
                              {canEdit && (
                                <button onClick={() => openEdit(tk)} className="p-1 text-slate-400 hover:text-sky-600 dark:hover:text-sky-400 transition-colors" title={tr("Edit")}>
                                  <Edit2 className="w-3.5 h-3.5" />
                                </button>
                              )}
                              {canDelete && (
                                <button onClick={() => handleDelete(tk.id)} className="p-1 text-slate-400 hover:text-rose-600 dark:hover:text-rose-400 transition-colors" title={tr("Delete")}>
                                  <Trash2 className="w-3.5 h-3.5" />
                                </button>
                              )}
                            </div>
                          </div>
                        </div>
                      </div>
                    ))}
                    {colTasks.length === 0 && (
                      <div className="text-center py-8 text-xs text-slate-400 dark:text-slate-500 border border-dashed border-slate-300/80 dark:border-slate-700/70 rounded-xl bg-white/40 dark:!bg-slate-900/40">
                        {tr("No tasks")}
                      </div>
                    )}
                  </div>
                </div>
              );
            })}
          </div>
        ) : (
          <div className="card overflow-x-auto">
            <table className="w-full text-sm text-left">
              <thead className="bg-slate-50 text-xs uppercase text-slate-500 border-b border-slate-200">
                <tr>
                  <th className="px-4 py-3">{tr("Task")}</th>
                  <th className="px-4 py-3">{tr("Project")}</th>
                  <th className="px-4 py-3">{tr("Due Date")}</th>
                  <th className="px-4 py-3">{tr("Priority")}</th>
                  <th className="px-4 py-3">{tr("Status")}</th>
                  <th className="px-4 py-3 text-right">{tr("Actions")}</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {tasks.map((tk) => (
                  <tr key={tk.id} className="hover:bg-slate-50">
                    <td className="px-4 py-3 font-medium">
                      <button onClick={() => openDetail(tk)} className="hover:text-primary">{tk.title}</button>
                    </td>
                    <td className="px-4 py-3 text-slate-600">{tk.project_title}</td>
                    <td className="px-4 py-3 text-xs text-slate-500">{tk.due_date}</td>
                    <td className="px-4 py-3"><Badge variant={tk.priority_class}>{tr(tk.priority_title)}</Badge></td>
                    <td className="px-4 py-3">
                      {canStatus ? (
                        <select
                          className="input py-1 text-xs w-32"
                          value={tk.status}
                          onChange={(e) => handleStatusChange(tk.id, Number(e.target.value))}
                        >
                          {statuses.map((opt) => (
                            <option key={opt.id} value={opt.id}>{tr(opt.title)}</option>
                          ))}
                        </select>
                      ) : (
                        <Badge variant={tk.status_class}>{tr(tk.status_title)}</Badge>
                      )}
                    </td>
                    <td className="px-4 py-3 text-right space-x-2">
                      {canEdit && <button onClick={() => openEdit(tk)} className="text-sky-600 text-xs hover:underline">{tr("Edit")}</button>}
                      {canDelete && <button onClick={() => handleDelete(tk.id)} className="text-rose-600 text-xs hover:underline">{tr("Delete")}</button>}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}

        <Pagination
          page={page}
          perPage={perPage}
          pagination={pagination}
          onPageChange={setPage}
          onPerPageChange={(next) => { setPerPage(next); setPage(1); }}
          tr={tr}
        />
      </div>

      {/* Create / Edit Task Modal */}
      <Modal open={modalOpen} onClose={() => setModalOpen(false)} title={editingId ? tr("Edit Task") : tr("Create Task")}>
        <form onSubmit={handleSave} className="space-y-4">
          <div>
            <label className="label">{tr("Project")}</label>
            <select className="input" required value={form.project_id} onChange={(e) => setForm({ ...form, project_id: Number(e.target.value) })}>
              <option value={0}>{tr("Select Project")}</option>
              {projects.map((p) => (
                <option key={p.id} value={p.id}>{p.title}</option>
              ))}
            </select>
          </div>
          <div>
            <label className="label">{tr("Title")}</label>
            <input className="input" required value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} />
          </div>
          <div>
            <label className="label">{tr("Description")}</label>
            <textarea className="input" rows={3} value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} />
          </div>
          <div className="grid grid-cols-2 gap-3">
            <div>
              <label className="label">{tr("Starting Date")}</label>
              <input type="date" className="input" value={form.starting_date} onChange={(e) => setForm({ ...form, starting_date: e.target.value })} />
            </div>
            <div>
              <label className="label">{tr("Due Date")}</label>
              <input type="date" className="input" required value={form.due_date} onChange={(e) => setForm({ ...form, due_date: e.target.value })} />
            </div>
            <div>
              <label className="label">{tr("Priority")}</label>
              <select className="input" value={form.priority} onChange={(e) => setForm({ ...form, priority: Number(e.target.value) })}>
                {priorities.map((pr) => (
                  <option key={pr.id} value={pr.id}>{tr(pr.title)}</option>
                ))}
              </select>
            </div>
            <div>
              <label className="label">{tr("Status")}</label>
              <select className="input" value={form.status} onChange={(e) => setForm({ ...form, status: Number(e.target.value) })}>
                {statuses.map((st) => (
                  <option key={st.id} value={st.id}>{tr(st.title)}</option>
                ))}
              </select>
            </div>
          </div>
          <div>
            <label className="label">{tr("Assign Users")}</label>
            <div className="max-h-32 overflow-y-auto border border-slate-200 rounded-lg p-2 grid grid-cols-2 gap-1.5">
              {teamUsers.map((u) => (
                <label key={u.id} className="flex items-center gap-2 text-xs">
                  <input
                    type="checkbox"
                    checked={form.users.includes(u.id)}
                    onChange={() =>
                      setForm((prev) => ({
                        ...prev,
                        users: prev.users.includes(u.id) ? prev.users.filter((x) => x !== u.id) : [...prev.users, u.id],
                      }))
                    }
                  />
                  <span>{u.full_name}</span>
                </label>
              ))}
            </div>
          </div>
          <div className="flex justify-end gap-2">
            <button type="button" onClick={() => setModalOpen(false)} className="btn-secondary">{tr("Cancel")}</button>
            <button type="submit" disabled={submitting} className="btn-primary">{submitting ? tr("Saving...") : editingId ? tr("Update") : tr("Create")}</button>
          </div>
        </form>
      </Modal>

      {/* Task Detail Modal (Comments & Attachments) */}
      <Modal open={Boolean(detailTask)} onClose={() => setDetailTask(null)} title={detailTask?.title || tr("Task Details")} maxWidth="max-w-2xl">
        {detailTask && (
          <div className="space-y-4">
            <div className="flex flex-wrap items-center justify-between gap-2 text-xs text-slate-600">
              <span>{tr("Project")}: <strong>{detailTask.project_title}</strong></span>
              <div className="flex gap-2">
                <Badge variant={detailTask.priority_class}>{tr(detailTask.priority_title)}</Badge>
                <Badge variant={detailTask.status_class}>{tr(detailTask.status_title)}</Badge>
              </div>
            </div>
            <p className="text-sm text-slate-700 bg-slate-50 p-3 rounded-lg">{detailTask.description || tr("No description")}</p>

            <div className="flex gap-2 border-b border-slate-200">
              <button
                onClick={() => setDetailTab("comments")}
                className={`px-3 py-2 text-xs font-semibold border-b-2 ${detailTab === "comments" ? "border-primary text-primary" : "border-transparent text-slate-500"}`}
              >
                {tr("Comments")} ({comments.length})
              </button>
              <button
                onClick={() => setDetailTab("files")}
                className={`px-3 py-2 text-xs font-semibold border-b-2 ${detailTab === "files" ? "border-primary text-primary" : "border-transparent text-slate-500"}`}
              >
                {tr("Attachments")} ({files.length})
              </button>
            </div>

            {detailTab === "comments" ? (
              <div className="space-y-3">
                <form onSubmit={sendComment} className="flex gap-2">
                  <input className="input" placeholder={tr("Write a comment...")} value={commentText} onChange={(e) => setCommentText(e.target.value)} />
                  <button type="submit" className="btn-primary shrink-0"><Send className="w-4 h-4" /></button>
                </form>
                <div className="space-y-2 max-h-56 overflow-y-auto">
                  {comments.map((c) => (
                    <div key={c.id} className="p-2.5 bg-slate-50 rounded-lg text-xs flex justify-between">
                      <div>
                        <span className="font-semibold">{c.full_name}</span>
                        <span className="text-slate-400 ml-2">{formatDateTimeStr(c.created)}</span>
                        <p className="text-sm text-slate-700 mt-0.5">{c.message}</p>
                      </div>
                    </div>
                  ))}
                </div>
              </div>
            ) : (
              <div className="space-y-3">
                <form onSubmit={uploadTaskFile} className="flex gap-2">
                  <input type="file" className="input" onChange={(e) => setAttachFile(e.target.files?.[0] || null)} />
                  <button type="submit" className="btn-primary shrink-0">{tr("Upload")}</button>
                </form>
                <div className="divide-y divide-slate-100">
                  {files.map((f) => (
                    <div key={f.id} className="py-2 flex items-center justify-between text-xs">
                      <span>{f.file_name} ({f.uploader})</span>
                      <a href={`/uploads/tasks/${f.file_name}`} target="_blank" rel="noreferrer" className="text-primary">
                        <Download className="w-4 h-4" />
                      </a>
                    </div>
                  ))}
                </div>
              </div>
            )}
          </div>
        )}
      </Modal>
    </AppShell>
  );
}

export default function TasksPage() {
  return (
    <Suspense fallback={<div className="p-8 text-center">Loading tasks...</div>}>
      <TasksContent />
    </Suspense>
  );
}
