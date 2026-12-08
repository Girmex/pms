"use client";

import React, { useEffect, useState, useCallback } from "react";
import { AppShell } from "@/components/AppShell";
import { useAuth } from "@/context/AuthContext";
import { apiFetch, DEFAULT_PAGE_SIZE, formatDateTimeStr, type PaginationMeta } from "@/lib/api";
import { Badge, Modal, Pagination, ExportExcelButton } from "@/components/UI";
import { Plus, Square, Trash2, Edit2 } from "lucide-react";

interface TimesheetEntry {
  id: number;
  project_id: number;
  project_title: string;
  task_id: number;
  task_title: string;
  user_id: number;
  user_name: string;
  note: string;
  starting_time: string;
  ending_time: string | null;
  total_time: string;
  is_running: boolean;
}

export default function TimesheetPage() {
  const { isAdmin, isClient, tr } = useAuth();
  const [entries, setEntries] = useState<TimesheetEntry[]>([]);
  const [projects, setProjects] = useState<{ id: number; title: string }[]>([]);
  const [tasks, setTasks] = useState<{ id: number; project_id: number; title: string }[]>([]);
  const [users, setUsers] = useState<{ id: number; full_name: string }[]>([]);

  const [userFilter, setUserFilter] = useState("");
  const [projectFilter, setProjectFilter] = useState("");
  const [fromDate, setFromDate] = useState("");
  const [toDate, setToDate] = useState("");
  const [search, setSearch] = useState("");
  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(DEFAULT_PAGE_SIZE);
  const [pagination, setPagination] = useState<PaginationMeta | null>(null);
  const [modalOpen, setModalOpen] = useState(false);
  const [editingId, setEditingId] = useState<number | null>(null);
  const [form, setForm] = useState({
    project_id: 0,
    task_id: 0,
    user_id: 0,
    starting_time: "",
    ending_time: "",
    note: "",
  });

  const buildFilterParams = useCallback(() => {
    const qs = new URLSearchParams();
    if (userFilter) qs.set("user_id", userFilter);
    if (projectFilter) qs.set("project_id", projectFilter);
    if (fromDate) qs.set("from", fromDate);
    if (toDate) qs.set("to", toDate);
    if (search) qs.set("search", search);
    return qs;
  }, [userFilter, projectFilter, fromDate, toDate, search]);

  const load = useCallback(async () => {
    if (isClient) return;
    const qs = buildFilterParams();
    qs.set("page", String(page));
    qs.set("per_page", String(perPage));

    const [tsRes, pRes, tRes, uRes] = await Promise.all([
      apiFetch<TimesheetEntry[]>(`/api/timesheet?${qs.toString()}`),
      apiFetch<{ id: number; title: string }[]>("/api/projects?all=1").catch(() => ({ data: [] })),
      apiFetch<{ id: number; project_id: number; title: string }[]>("/api/tasks?all=1").catch(() => ({ data: [] })),
      isAdmin ? apiFetch<{ id: number; full_name: string }[]>("/api/users/team?all=1").catch(() => ({ data: [] })) : Promise.resolve({ data: [] }),
    ]);
    setEntries(tsRes.data || []);
    setPagination(tsRes.pagination || null);
    setProjects(pRes.data || []);
    setTasks(tRes.data || []);
    setUsers(uRes.data || []);
  }, [isAdmin, isClient, buildFilterParams, page, perPage]);

  useEffect(() => {
    load();
  }, [load]);

  const openCreate = () => {
    setEditingId(null);
    const firstProj = projects[0]?.id || 0;
    const firstTask = tasks.find((t) => t.project_id === firstProj)?.id || 0;
    setForm({ project_id: firstProj, task_id: firstTask, user_id: 0, starting_time: "", ending_time: "", note: "" });
    setModalOpen(true);
  };

  const openEdit = (row: TimesheetEntry) => {
    setEditingId(row.id);
    setForm({
      project_id: row.project_id,
      task_id: row.task_id,
      user_id: row.user_id,
      starting_time: row.starting_time ? row.starting_time.slice(0, 16) : "",
      ending_time: row.ending_time ? row.ending_time.slice(0, 16) : "",
      note: row.note,
    });
    setModalOpen(true);
  };

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault();
    if (editingId) {
      await apiFetch("/api/timesheet", { method: "PUT", body: JSON.stringify({ ...form, update_id: editingId }) });
    } else {
      await apiFetch("/api/timesheet", { method: "POST", body: JSON.stringify(form) });
    }
    setModalOpen(false);
    await load();
  };

  const stopTimer = async (id: number) => {
    await apiFetch("/api/timesheet/stop", { method: "POST", body: JSON.stringify({ id }) });
    await load();
  };

  const handleDelete = async (id: number) => {
    if (!confirm("Delete timesheet entry?")) return;
    await apiFetch(`/api/timesheet/${id}`, { method: "DELETE" });
    await load();
  };

  const filteredTasks = tasks.filter((t) => !form.project_id || t.project_id === form.project_id);

  return (
    <AppShell title="Timesheet" nonClientOnly>
      <div className="space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex flex-wrap items-center gap-2">
            <input className="input w-44" placeholder={tr("Search timesheet...")} value={search} onChange={(e) => { setSearch(e.target.value); setPage(1); }} />
            <select className="input w-44" value={projectFilter} onChange={(e) => { setProjectFilter(e.target.value); setPage(1); }}>
              <option value="">{tr("All Projects")}</option>
              {projects.map((p) => (
                <option key={p.id} value={p.id}>{p.title}</option>
              ))}
            </select>
            {isAdmin && (
              <select className="input w-44" value={userFilter} onChange={(e) => { setUserFilter(e.target.value); setPage(1); }}>
                <option value="">{tr("All Users")}</option>
                {users.map((u) => (
                  <option key={u.id} value={u.id}>{u.full_name}</option>
                ))}
              </select>
            )}
            <input type="date" className="input w-36" value={fromDate} onChange={(e) => { setFromDate(e.target.value); setPage(1); }} title={tr("From")} />
            <input type="date" className="input w-36" value={toDate} onChange={(e) => { setToDate(e.target.value); setPage(1); }} title={tr("To")} />
          </div>
          <div className="flex items-center gap-2 shrink-0">
            <ExportExcelButton endpoint="/api/timesheet/export" params={buildFilterParams} />
            <button onClick={openCreate} className="btn-primary">
              <Plus className="w-4 h-4" /> Start / Add Entry
            </button>
          </div>
        </div>

        <div className="card overflow-x-auto">
          <table className="w-full text-sm text-left">
            <thead className="bg-slate-50 text-xs uppercase text-slate-500 border-b border-slate-200">
              <tr>
                <th className="px-4 py-3">User</th>
                <th className="px-4 py-3">Project / Task</th>
                <th className="px-4 py-3">Start</th>
                <th className="px-4 py-3">End</th>
                <th className="px-4 py-3">Duration</th>
                <th className="px-4 py-3">Note</th>
                <th className="px-4 py-3 text-right">Actions</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {entries.map((e) => (
                <tr key={e.id} className="hover:bg-slate-50">
                  <td className="px-4 py-3 font-medium">{e.user_name}</td>
                  <td className="px-4 py-3">
                    <div className="font-medium text-slate-900">{e.project_title}</div>
                    <div className="text-xs text-slate-500">{e.task_title}</div>
                  </td>
                  <td className="px-4 py-3 text-xs">{formatDateTimeStr(e.starting_time)}</td>
                  <td className="px-4 py-3 text-xs">{e.ending_time ? formatDateTimeStr(e.ending_time) : "-"}</td>
                  <td className="px-4 py-3">
                    <Badge variant={e.is_running ? "danger" : "info"}>{e.total_time}</Badge>
                  </td>
                  <td className="px-4 py-3 text-xs text-slate-600">{e.note || "-"}</td>
                  <td className="px-4 py-3 text-right space-x-2">
                    {e.is_running && (
                      <button onClick={() => stopTimer(e.id)} className="inline-flex items-center gap-1 text-rose-600 text-xs font-semibold">
                        <Square className="w-3 h-3" /> Stop
                      </button>
                    )}
                    <button onClick={() => openEdit(e)} className="text-sky-600"><Edit2 className="w-4 h-4 inline" /></button>
                    <button onClick={() => handleDelete(e.id)} className="text-rose-600"><Trash2 className="w-4 h-4 inline" /></button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          {entries.length === 0 && <div className="p-8 text-center text-sm text-slate-400">No timesheet entries found.</div>}
        </div>

        <Pagination
          page={page}
          perPage={perPage}
          pagination={pagination}
          onPageChange={setPage}
          onPerPageChange={(next) => { setPerPage(next); setPage(1); }}
          tr={tr}
        />
      </div>

      <Modal open={modalOpen} onClose={() => setModalOpen(false)} title={editingId ? "Edit Timesheet" : "New Timesheet Entry"}>
        <form onSubmit={handleSave} className="space-y-4">
          <div>
            <label className="label">Project</label>
            <select className="input" required value={form.project_id} onChange={(e) => setForm({ ...form, project_id: Number(e.target.value), task_id: 0 })}>
              <option value={0}>Select Project</option>
              {projects.map((p) => (
                <option key={p.id} value={p.id}>{p.title}</option>
              ))}
            </select>
          </div>
          <div>
            <label className="label">Task</label>
            <select className="input" required value={form.task_id} onChange={(e) => setForm({ ...form, task_id: Number(e.target.value) })}>
              <option value={0}>Select Task</option>
              {filteredTasks.map((t) => (
                <option key={t.id} value={t.id}>{t.title}</option>
              ))}
            </select>
          </div>
          {isAdmin && (
            <div>
              <label className="label">User</label>
              <select className="input" value={form.user_id} onChange={(e) => setForm({ ...form, user_id: Number(e.target.value) })}>
                <option value={0}>Current User</option>
                {users.map((u) => (
                  <option key={u.id} value={u.id}>{u.full_name}</option>
                ))}
              </select>
            </div>
          )}
          <div className="grid grid-cols-2 gap-3">
            <div>
              <label className="label">Starting Time (blank = now)</label>
              <input type="datetime-local" className="input" value={form.starting_time} onChange={(e) => setForm({ ...form, starting_time: e.target.value })} />
            </div>
            <div>
              <label className="label">Ending Time (blank = start timer)</label>
              <input type="datetime-local" className="input" value={form.ending_time} onChange={(e) => setForm({ ...form, ending_time: e.target.value })} />
            </div>
          </div>
          <div>
            <label className="label">Note</label>
            <textarea className="input" rows={2} value={form.note} onChange={(e) => setForm({ ...form, note: e.target.value })} />
          </div>
          <div className="flex justify-end gap-2">
            <button type="button" onClick={() => setModalOpen(false)} className="btn-secondary">Cancel</button>
            <button type="submit" className="btn-primary">{editingId ? "Update" : "Start / Save"}</button>
          </div>
        </form>
      </Modal>
    </AppShell>
  );
}
