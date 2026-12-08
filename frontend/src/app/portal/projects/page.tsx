"use client";

import React, { useEffect, useState, useCallback } from "react";
import Link from "next/link";
import { AppShell } from "@/components/AppShell";
import { useAuth } from "@/context/AuthContext";
import { useToast } from "@/context/ToastContext";
import { apiFetch, DEFAULT_PAGE_SIZE, formatCurrency, type PaginationMeta } from "@/lib/api";
import { Badge, Modal, NumberInput, Pagination, ExportExcelButton } from "@/components/UI";
import { Plus, LayoutGrid, List, Edit2, Trash2, ExternalLink } from "lucide-react";

interface UserRef {
  id: number;
  full_name: string;
  short_name: string;
}

interface Project {
  id: number;
  client_id: number | null;
  title: string;
  description: string;
  starting_date: string;
  ending_date: string;
  status: number;
  status_title: string;
  status_class: string;
  budget: number;
  client_name: string;
  users: UserRef[];
  user_ids: number[];
  total_tasks: number;
  completed_tasks: number;
  days_left: number;
  days_status: string;
}

interface StatusItem {
  id: number;
  title: string;
  class: string;
}

export default function ProjectsPage() {
  const { isAdmin, isClient, hasPermission, general, tr } = useAuth();
  const toast = useToast();
  const [projects, setProjects] = useState<Project[]>([]);
  const [statuses, setStatuses] = useState<StatusItem[]>([]);
  const [teamUsers, setTeamUsers] = useState<UserRef[]>([]);
  const [clients, setClients] = useState<UserRef[]>([]);
  const [viewMode, setViewMode] = useState<"grid" | "list">("grid");

  const [statusFilter, setStatusFilter] = useState("");
  const [userFilter, setUserFilter] = useState("");
  const [clientFilter, setClientFilter] = useState("");
  const [sortBy, setSortBy] = useState("latest");
  const [search, setSearch] = useState("");
  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(DEFAULT_PAGE_SIZE);
  const [pagination, setPagination] = useState<PaginationMeta | null>(null);

  const [modalOpen, setModalOpen] = useState(false);
  const [editingId, setEditingId] = useState<number | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [form, setForm] = useState({
    title: "",
    description: "",
    starting_date: "",
    ending_date: "",
    status: 1,
    client_id: 0,
    budget: 0,
    users: [] as number[],
    send_email_notification: false,
  });

  const canView = isAdmin || hasPermission("project_view");
  const buildFilterParams = useCallback(() => {
    const qs = new URLSearchParams();
    if (statusFilter) qs.set("status", statusFilter);
    if (userFilter) qs.set("user", userFilter);
    if (clientFilter) qs.set("client", clientFilter);
    if (sortBy) qs.set("sort", sortBy);
    if (search) qs.set("search", search);
    return qs;
  }, [statusFilter, userFilter, clientFilter, sortBy, search]);

  const load = useCallback(async () => {
    if (!canView) return;
    try {
      const qs = buildFilterParams();
      qs.set("page", String(page));
      qs.set("per_page", String(perPage));

      const [pRes, sRes, tRes, cRes] = await Promise.all([
        apiFetch<Project[]>(`/api/projects?${qs.toString()}`),
        apiFetch<StatusItem[]>("/api/projects/statuses"),
        !isClient ? apiFetch<UserRef[]>("/api/users/team?all=1").catch(() => ({ data: [] })) : Promise.resolve({ data: [] }),
        !isClient ? apiFetch<UserRef[]>("/api/users/clients?all=1").catch(() => ({ data: [] })) : Promise.resolve({ data: [] }),
      ]);
      setProjects(pRes.data || []);
      setPagination(pRes.pagination || null);
      setStatuses(sRes.data || []);
      setTeamUsers(tRes.data || []);
      setClients(cRes.data || []);
    } catch (err: unknown) {
      toast.error(err instanceof Error ? err.message : tr("Failed to load projects"));
    }
  }, [canView, isClient, buildFilterParams, page, perPage, toast, tr]);

  useEffect(() => {
    load();
  }, [load]);

  const openCreate = () => {
    const today = new Date().toISOString().slice(0, 10);
    setEditingId(null);
    setForm({
      title: "",
      description: "",
      starting_date: today,
      ending_date: today,
      status: 1,
      client_id: 0,
      budget: 0,
      users: [],
      send_email_notification: false,
    });
    setModalOpen(true);
  };

  const openEdit = (p: Project) => {
    setEditingId(p.id);
    setForm({
      title: p.title,
      description: p.description,
      starting_date: p.starting_date,
      ending_date: p.ending_date,
      status: p.status,
      client_id: p.client_id || 0,
      budget: p.budget || 0,
      users: p.user_ids || [],
      send_email_notification: false,
    });
    setModalOpen(true);
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setSubmitting(true);
    try {
      const payload = {
        ...form,
        client_id: form.client_id > 0 ? form.client_id : null,
      };
      if (editingId) {
        await apiFetch("/api/projects", {
          method: "PUT",
          body: JSON.stringify({ ...payload, update_id: editingId }),
        });
        toast.success(tr("Project updated successfully."));
      } else {
        await apiFetch("/api/projects", {
          method: "POST",
          body: JSON.stringify(payload),
        });
        toast.success(tr("Project created successfully."));
      }
      setModalOpen(false);
      await load();
    } catch (err: unknown) {
      toast.error(err instanceof Error ? err.message : tr("Save failed"));
    } finally {
      setSubmitting(false);
    }
  };

  const handleDelete = async (id: number) => {
    if (!confirm("Delete this project and all its tasks/files?")) return;
    try {
      await apiFetch(`/api/projects/${id}`, { method: "DELETE" });
      toast.success(tr("Project deleted."));
      await load();
    } catch (err: unknown) {
      toast.error(err instanceof Error ? err.message : tr("Delete failed"));
    }
  };

  const toggleUser = (uid: number) => {
    setForm((prev) => ({
      ...prev,
      users: prev.users.includes(uid)
        ? prev.users.filter((x) => x !== uid)
        : [...prev.users, uid],
    }));
  };

  const sym = general.currency_symbol || "Br ";
  const canCreate = isAdmin || hasPermission("project_create");
  const canEdit = isAdmin || hasPermission("project_edit");
  const canDelete = isAdmin || hasPermission("project_delete");
  const showBudget = isAdmin || hasPermission("project_budget");

  return (
    <AppShell title="Projects" permission="project_view">
      <div className="space-y-5">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex flex-wrap items-center gap-2">
            <input
              className="input w-52"
              placeholder={tr("Search projects...")}
              value={search}
              onChange={(e) => { setSearch(e.target.value); setPage(1); }}
            />
            <select className="input w-40" value={statusFilter} onChange={(e) => { setStatusFilter(e.target.value); setPage(1); }}>
              <option value="">{tr("All Statuses")}</option>
              {statuses.map((s) => (
                <option key={s.id} value={s.id}>{tr(s.title)}</option>
              ))}
            </select>
            {!isClient && (
              <>
                <select className="input w-40" value={userFilter} onChange={(e) => { setUserFilter(e.target.value); setPage(1); }}>
                  <option value="">{tr("All Members")}</option>
                  {teamUsers.map((u) => (
                    <option key={u.id} value={u.id}>{u.full_name}</option>
                  ))}
                </select>
                <select className="input w-40" value={clientFilter} onChange={(e) => { setClientFilter(e.target.value); setPage(1); }}>
                  <option value="">{tr("All Clients")}</option>
                  {clients.map((c) => (
                    <option key={c.id} value={c.id}>{c.full_name}</option>
                  ))}
                </select>
              </>
            )}
            <select className="input w-36" value={sortBy} onChange={(e) => { setSortBy(e.target.value); setPage(1); }}>
              <option value="latest">{tr("Latest")}</option>
              <option value="old">{tr("Oldest")}</option>
              <option value="name">{tr("Name")}</option>
            </select>
          </div>

          <div className="flex items-center gap-2">
            <div className="inline-flex rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:!bg-slate-800 p-0.5">
              <button
                onClick={() => setViewMode("grid")}
                className={`p-1.5 rounded-md ${viewMode === "grid" ? "bg-slate-100 dark:!bg-slate-700 text-primary" : "text-slate-500 dark:text-slate-400"}`}
                title={tr("Grid view")}
              >
                <LayoutGrid className="w-4 h-4" />
              </button>
              <button
                onClick={() => setViewMode("list")}
                className={`p-1.5 rounded-md ${viewMode === "list" ? "bg-slate-100 dark:!bg-slate-700 text-primary" : "text-slate-500 dark:text-slate-400"}`}
                title={tr("List view")}
              >
                <List className="w-4 h-4" />
              </button>
            </div>
            <ExportExcelButton endpoint="/api/projects/export" params={buildFilterParams} />
            {canCreate && (
              <button onClick={openCreate} className="btn-primary">
                <Plus className="w-4 h-4" /> {tr("New Project")}
              </button>
            )}
          </div>
        </div>

        {viewMode === "grid" ? (
          <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
            {projects.map((p) => (
              <div key={p.id} className="card p-5 flex flex-col justify-between space-y-4">
                <div className="space-y-2">
                  <div className="flex items-start justify-between gap-2">
                    <Link href={`/portal/projects/${p.id}`} className="font-semibold text-slate-900 hover:text-primary">
                      {p.title}
                    </Link>
                    <Badge variant={p.status_class}>{tr(p.status_title)}</Badge>
                  </div>
                  <p className="text-xs text-slate-500 line-clamp-2">{p.description || tr("No description")}</p>
                </div>

                <div className="space-y-2 text-xs text-slate-600">
                  <div className="flex justify-between">
                    <span>{tr("Tasks")}: {p.completed_tasks}/{p.total_tasks}</span>
                    <span className={p.days_status === "Overdue" ? "text-rose-600 font-semibold" : ""}>
                      {p.days_left} {tr("days")} {tr(p.days_status)}
                    </span>
                  </div>
                  <div className="w-full h-2 bg-slate-100 rounded-full overflow-hidden">
                    <div
                      className="h-full rounded-full"
                      style={{
                        width: `${p.total_tasks > 0 ? Math.round((p.completed_tasks / p.total_tasks) * 100) : 0}%`,
                        backgroundColor: "var(--theme-color)",
                      }}
                    />
                  </div>
                  <div className="flex justify-between pt-1">
                    <span>{p.starting_date} → {p.ending_date}</span>
                    {showBudget && <span className="font-semibold">{formatCurrency(p.budget, sym)}</span>}
                  </div>
                </div>

                <div className="flex items-center justify-between pt-3 border-t border-slate-100">
                  <div className="flex -space-x-2">
                    {p.users?.slice(0, 4).map((usr) => (
                      <span
                        key={usr.id}
                        title={usr.full_name}
                        className="w-7 h-7 rounded-full bg-slate-700 text-white text-[10px] font-bold flex items-center justify-center ring-2 ring-white dark:ring-slate-900"
                      >
                        {usr.short_name}
                      </span>
                    ))}
                  </div>
                  <div className="flex items-center gap-1">
                    <Link href={`/portal/projects/${p.id}`} className="p-1.5 text-slate-500 hover:text-primary" title={tr("Details")}>
                      <ExternalLink className="w-4 h-4" />
                    </Link>
                    {canEdit && (
                      <button onClick={() => openEdit(p)} className="p-1.5 text-slate-500 hover:text-sky-600" title={tr("Edit")}>
                        <Edit2 className="w-4 h-4" />
                      </button>
                    )}
                    {canDelete && (
                      <button onClick={() => handleDelete(p.id)} className="p-1.5 text-slate-500 hover:text-rose-600" title={tr("Delete")}>
                        <Trash2 className="w-4 h-4" />
                      </button>
                    )}
                  </div>
                </div>
              </div>
            ))}
          </div>
        ) : (
          <div className="card overflow-x-auto">
            <table className="w-full text-sm text-left">
              <thead className="bg-slate-50 text-xs uppercase text-slate-500 border-b border-slate-200">
                <tr>
                  <th className="px-4 py-3">{tr("Title")}</th>
                  <th className="px-4 py-3">{tr("Client")}</th>
                  <th className="px-4 py-3">{tr("Timeline")}</th>
                  <th className="px-4 py-3">{tr("Tasks")}</th>
                  {showBudget && <th className="px-4 py-3">{tr("Budget")}</th>}
                  <th className="px-4 py-3">{tr("Status")}</th>
                  <th className="px-4 py-3 text-right">{tr("Actions")}</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {projects.map((p) => (
                  <tr key={p.id} className="hover:bg-slate-50">
                    <td className="px-4 py-3 font-medium">
                      <Link href={`/portal/projects/${p.id}`} className="text-slate-900 hover:text-primary">
                        {p.title}
                      </Link>
                    </td>
                    <td className="px-4 py-3 text-slate-600">{p.client_name || "-"}</td>
                    <td className="px-4 py-3 text-xs text-slate-500">{p.starting_date} → {p.ending_date}</td>
                    <td className="px-4 py-3 text-xs">{p.completed_tasks}/{p.total_tasks}</td>
                    {showBudget && <td className="px-4 py-3">{formatCurrency(p.budget, sym)}</td>}
                    <td className="px-4 py-3"><Badge variant={p.status_class}>{tr(p.status_title)}</Badge></td>
                    <td className="px-4 py-3 text-right space-x-2">
                      {canEdit && (
                        <button onClick={() => openEdit(p)} className="text-sky-600 hover:underline text-xs">{tr("Edit")}</button>
                      )}
                      {canDelete && (
                        <button onClick={() => handleDelete(p.id)} className="text-rose-600 hover:underline text-xs">{tr("Delete")}</button>
                      )}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        )}

        {projects.length === 0 && (
          <div className="card p-10 text-center text-sm text-slate-500">{tr("No projects found.")}</div>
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

      <Modal open={modalOpen} onClose={() => setModalOpen(false)} title={editingId ? tr("Edit Project") : tr("Create Project")}>
        <form onSubmit={handleSubmit} className="space-y-4">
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
              <input type="date" className="input" required value={form.starting_date} onChange={(e) => setForm({ ...form, starting_date: e.target.value })} />
            </div>
            <div>
              <label className="label">{tr("Ending Date")}</label>
              <input type="date" className="input" required value={form.ending_date} onChange={(e) => setForm({ ...form, ending_date: e.target.value })} />
            </div>
            <div>
              <label className="label">{tr("Status")}</label>
              <select className="input" value={form.status} onChange={(e) => setForm({ ...form, status: Number(e.target.value) })}>
                {statuses.map((s) => (
                  <option key={s.id} value={s.id}>{tr(s.title)}</option>
                ))}
              </select>
            </div>
            <div>
              <label className="label">{tr("Budget")} ({sym})</label>
              <NumberInput min="0" step="0.01" className="input" value={form.budget} onValueChange={(val) => setForm({ ...form, budget: val })} />
            </div>
          </div>
          <div>
            <label className="label">{tr("Client")}</label>
            <select className="input" value={form.client_id} onChange={(e) => setForm({ ...form, client_id: Number(e.target.value) })}>
              <option value={0}>{tr("No Client")}</option>
              {clients.map((c) => (
                <option key={c.id} value={c.id}>{c.full_name}</option>
              ))}
            </select>
          </div>
          <div>
            <label className="label">{tr("Assign Team Members")}</label>
            <div className="max-h-36 overflow-y-auto border border-slate-200 rounded-lg p-2 grid grid-cols-2 gap-1.5">
              {teamUsers.map((u) => (
                <label key={u.id} className="flex items-center gap-2 text-xs text-slate-700 cursor-pointer">
                  <input type="checkbox" checked={form.users.includes(u.id)} onChange={() => toggleUser(u.id)} />
                  <span className="truncate">{u.full_name}</span>
                </label>
              ))}
            </div>
          </div>
          {!editingId && (
            <label className="flex items-center gap-2 text-xs text-slate-600">
              <input
                type="checkbox"
                checked={form.send_email_notification}
                onChange={(e) => setForm({ ...form, send_email_notification: e.target.checked })}
              />
              {tr("Send email notification to assigned members & client")}
            </label>
          )}
          <div className="flex justify-end gap-2 pt-2">
            <button type="button" onClick={() => setModalOpen(false)} className="btn-secondary">{tr("Cancel")}</button>
            <button type="submit" disabled={submitting} className="btn-primary">{submitting ? tr("Saving...") : editingId ? tr("Update") : tr("Create")}</button>
          </div>
        </form>
      </Modal>
    </AppShell>
  );
}
