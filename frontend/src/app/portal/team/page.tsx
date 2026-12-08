"use client";

import React, { useEffect, useState, useCallback } from "react";
import { AppShell } from "@/components/AppShell";
import { useAuth } from "@/context/AuthContext";
import { useToast } from "@/context/ToastContext";
import { apiFetch, DEFAULT_PAGE_SIZE, type PaginationMeta } from "@/lib/api";
import { Badge, Modal, Pagination, ExportExcelButton } from "@/components/UI";
import { Plus, Edit2, Trash2, LogIn } from "lucide-react";

interface TeamUser {
  id: number;
  email: string;
  active: number;
  first_name: string;
  last_name: string;
  full_name: string;
  short_name: string;
  phone: string;
  group_id: number;
  role: string;
  projects_count: number;
  tasks_count: number;
}

interface RoleItem {
  id: number;
  name: string;
  description: string;
  is_admin: boolean;
  is_system: boolean;
}

export default function TeamPage() {
  const { isAdmin, hasPermission, refresh, tr } = useAuth();
  const toast = useToast();
  const canView = isAdmin || hasPermission("user_view");
  const [users, setUsers] = useState<TeamUser[]>([]);
  const [roles, setRoles] = useState<RoleItem[]>([
    { id: 1, name: "admin", description: "Super Admin", is_admin: true, is_system: true },
    { id: 2, name: "members", description: "Team Member", is_admin: false, is_system: true },
  ]);
  const [roleFilter, setRoleFilter] = useState("");
  const [search, setSearch] = useState("");
  const [activeFilter, setActiveFilter] = useState("");
  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(DEFAULT_PAGE_SIZE);
  const [pagination, setPagination] = useState<PaginationMeta | null>(null);
  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<TeamUser | null>(null);
  const [form, setForm] = useState({
    first_name: "",
    last_name: "",
    email: "",
    phone: "",
    password: "",
    password_confirm: "",
    groups: 2,
  });

  const buildFilterParams = useCallback(() => {
    const qs = new URLSearchParams();
    if (search) qs.set("search", search);
    if (roleFilter) qs.set("group_id", roleFilter);
    if (activeFilter) qs.set("active", activeFilter);
    return qs;
  }, [search, roleFilter, activeFilter]);

  const load = useCallback(async () => {
    if (!canView) return;
    const qs = buildFilterParams();
    qs.set("page", String(page));
    qs.set("per_page", String(perPage));
    const [uRes, rRes] = await Promise.all([
      apiFetch<TeamUser[]>(`/api/users/team?${qs.toString()}`),
      apiFetch<RoleItem[]>("/api/roles").catch(() => ({ data: [] as RoleItem[] })),
    ]);
    setUsers(uRes.data || []);
    setPagination(uRes.pagination || null);
    const internal = (rRes.data || []).filter((r) => r.id !== 3);
    if (internal.length > 0) setRoles(internal);
  }, [canView, buildFilterParams, page, perPage]);

  useEffect(() => {
    load();
  }, [load]);

  const openCreate = () => {
    setEditing(null);
    setForm({ first_name: "", last_name: "", email: "", phone: "", password: "", password_confirm: "", groups: 2 });
    setModalOpen(true);
  };

  const openEdit = (u: TeamUser) => {
    setEditing(u);
    setForm({
      first_name: u.first_name,
      last_name: u.last_name,
      email: u.email,
      phone: u.phone,
      password: "",
      password_confirm: "",
      groups: u.group_id,
    });
    setModalOpen(true);
  };

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      if (editing) {
        await apiFetch("/api/auth/edit-user", {
          method: "POST",
          body: JSON.stringify({ update_id: editing.id, ...form }),
        });
        toast.success(tr("Team member updated successfully."));
      } else {
        await apiFetch("/api/auth/create-user", {
          method: "POST",
          body: JSON.stringify(form),
        });
        toast.success(tr("Team member created successfully."));
      }
      setModalOpen(false);
      await load();
    } catch (e: unknown) {
      toast.error(e instanceof Error ? e.message : tr("Action failed"));
    }
  };

  const toggleActive = async (u: TeamUser) => {
    try {
      const ep = u.active === 1 ? `/api/auth/deactivate/${u.id}` : `/api/auth/activate/${u.id}`;
      await apiFetch(ep, { method: "POST" });
      toast.success(u.active === 1 ? tr("User deactivated.") : tr("User activated."));
      await load();
    } catch (e: unknown) {
      toast.error(e instanceof Error ? e.message : tr("Action failed"));
    }
  };

  const loginAs = async (id: number) => {
    try {
      await apiFetch("/api/auth/login-as-admin", { method: "POST", body: JSON.stringify({ user_id: id }) });
      await refresh();
      window.location.href = "/portal";
    } catch (e: unknown) {
      toast.error(e instanceof Error ? e.message : tr("Login switch failed"));
    }
  };

  const del = async (id: number) => {
    if (!confirm(tr("Delete this team member?"))) return;
    try {
      await apiFetch(`/api/auth/users/${id}`, { method: "DELETE" });
      toast.success(tr("Team member deleted."));
      await load();
    } catch (e: unknown) {
      toast.error(e instanceof Error ? e.message : tr("Delete failed"));
    }
  };

  return (
    <AppShell title="Team Members" permission="user_view">
      <div className="space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex flex-wrap items-center gap-2">
            <input
              className="input w-52"
              placeholder={tr("Search team...")}
              value={search}
              onChange={(e) => { setSearch(e.target.value); setPage(1); }}
            />
            <select className="input w-44" value={roleFilter} onChange={(e) => { setRoleFilter(e.target.value); setPage(1); }}>
              <option value="">{tr("All Roles")}</option>
              {roles.map((r) => (
                <option key={r.id} value={r.id}>{tr(r.description)}</option>
              ))}
            </select>
            <select className="input w-36" value={activeFilter} onChange={(e) => { setActiveFilter(e.target.value); setPage(1); }}>
              <option value="">{tr("All Accounts")}</option>
              <option value="1">{tr("Active")}</option>
              <option value="0">{tr("Inactive")}</option>
            </select>
          </div>
          <div className="flex items-center gap-2 shrink-0">
            <ExportExcelButton endpoint="/api/users/team/export" params={buildFilterParams} />
            {isAdmin && (
              <button onClick={openCreate} className="btn-primary">
                <Plus className="w-4 h-4" /> {tr("Add Team Member")}
              </button>
            )}
          </div>
        </div>

        <div className="card overflow-x-auto">
          <table className="w-full text-sm text-left">
            <thead className="bg-slate-50 text-xs uppercase text-slate-500 border-b border-slate-200">
              <tr>
                <th className="px-4 py-3">{tr("Name")}</th>
                <th className="px-4 py-3">{tr("Email / Phone")}</th>
                <th className="px-4 py-3">{tr("Role")}</th>
                <th className="px-4 py-3">{tr("Projects / Tasks")}</th>
                <th className="px-4 py-3">{tr("Status")}</th>
                {isAdmin && <th className="px-4 py-3 text-right">{tr("Actions")}</th>}
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {users.map((u) => (
                <tr key={u.id} className="hover:bg-slate-50">
                  <td className="px-4 py-3 font-medium flex items-center gap-2.5">
                    <span className="w-8 h-8 rounded-full bg-slate-700 text-white text-xs font-bold flex items-center justify-center">
                      {u.short_name}
                    </span>
                    <span>{u.full_name}</span>
                  </td>
                  <td className="px-4 py-3 text-xs text-slate-600">
                    <div>{u.email}</div>
                    <div className="text-slate-400">{u.phone || "-"}</div>
                  </td>
                  <td className="px-4 py-3"><Badge variant={u.group_id === 1 ? "primary" : "info"}>{tr(u.role)}</Badge></td>
                  <td className="px-4 py-3 text-xs">{u.projects_count} {tr("Projects")} · {u.tasks_count} {tr("Tasks")}</td>
                  <td className="px-4 py-3">
                    <button onClick={() => isAdmin && toggleActive(u)} disabled={!isAdmin}>
                      <Badge variant={u.active === 1 ? "success" : "danger"}>
                        {u.active === 1 ? tr("Active") : tr("Inactive")}
                      </Badge>
                    </button>
                  </td>
                  {isAdmin && (
                    <td className="px-4 py-3 text-right space-x-2">
                      <button onClick={() => loginAs(u.id)} className="text-slate-500 hover:text-primary" title={tr("Login as user")}>
                        <LogIn className="w-4 h-4 inline" />
                      </button>
                      <button onClick={() => openEdit(u)} className="text-sky-600"><Edit2 className="w-4 h-4 inline" /></button>
                      <button onClick={() => del(u.id)} className="text-rose-600"><Trash2 className="w-4 h-4 inline" /></button>
                    </td>
                  )}
                </tr>
              ))}
            </tbody>
          </table>
          {users.length === 0 && <div className="p-8 text-center text-sm text-slate-400">{tr("No records found.")}</div>}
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

      <Modal open={modalOpen} onClose={() => setModalOpen(false)} title={editing ? tr("Edit Member") : tr("Create Team Member")}>
        <form onSubmit={submit} className="space-y-4">
          <div className="grid grid-cols-2 gap-3">
            <div>
              <label className="label">{tr("First Name")}</label>
              <input className="input" required value={form.first_name} onChange={(e) => setForm({ ...form, first_name: e.target.value })} />
            </div>
            <div>
              <label className="label">{tr("Last Name")}</label>
              <input className="input" required value={form.last_name} onChange={(e) => setForm({ ...form, last_name: e.target.value })} />
            </div>
            {!editing && (
              <div>
                <label className="label">{tr("Email")}</label>
                <input type="email" className="input" required value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} />
              </div>
            )}
            <div>
              <label className="label">{tr("Phone")}</label>
              <input className="input" value={form.phone} onChange={(e) => setForm({ ...form, phone: e.target.value })} />
            </div>
            <div>
              <label className="label">{tr("Role")}</label>
              <select className="input" value={form.groups} onChange={(e) => setForm({ ...form, groups: Number(e.target.value) })}>
                {roles.map((r) => (
                  <option key={r.id} value={r.id}>{tr(r.description)}</option>
                ))}
              </select>
            </div>
            <div>
              <label className="label">{editing ? tr("New Password (optional)") : tr("Password (min 8)")}</label>
              <input type="password" required={!editing} minLength={8} className="input" value={form.password} onChange={(e) => setForm({ ...form, password: e.target.value })} />
            </div>
            <div>
              <label className="label">{tr("Confirm Password")}</label>
              <input type="password" required={!editing || Boolean(form.password)} minLength={8} className="input" value={form.password_confirm} onChange={(e) => setForm({ ...form, password_confirm: e.target.value })} />
            </div>
          </div>
          <div className="flex justify-end gap-2">
            <button type="button" onClick={() => setModalOpen(false)} className="btn-secondary">{tr("Cancel")}</button>
            <button type="submit" className="btn-primary">{editing ? tr("Update") : tr("Create")}</button>
          </div>
        </form>
      </Modal>
    </AppShell>
  );
}
