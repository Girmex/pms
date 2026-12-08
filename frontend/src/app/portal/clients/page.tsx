"use client";

import React, { useEffect, useState, useCallback } from "react";
import { AppShell } from "@/components/AppShell";
import { useAuth } from "@/context/AuthContext";
import { useToast } from "@/context/ToastContext";
import { apiFetch, DEFAULT_PAGE_SIZE, type PaginationMeta } from "@/lib/api";
import { Badge, Modal, Pagination, ExportExcelButton } from "@/components/UI";
import { Plus, Edit2, Trash2, LogIn } from "lucide-react";

interface ClientUser {
  id: number;
  email: string;
  active: number;
  first_name: string;
  last_name: string;
  full_name: string;
  short_name: string;
  phone: string;
  company: string;
  projects_count: number;
}

export default function ClientsPage() {
  const { isAdmin, hasPermission, refresh, tr } = useAuth();
  const toast = useToast();
  const canView = isAdmin || hasPermission("client_view");
  const [clients, setClients] = useState<ClientUser[]>([]);
  const [search, setSearch] = useState("");
  const [activeFilter, setActiveFilter] = useState("");
  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(DEFAULT_PAGE_SIZE);
  const [pagination, setPagination] = useState<PaginationMeta | null>(null);
  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<ClientUser | null>(null);
  const [form, setForm] = useState({
    first_name: "",
    last_name: "",
    email: "",
    phone: "",
    company: "",
    password: "",
    password_confirm: "",
  });

  const buildFilterParams = useCallback(() => {
    const qs = new URLSearchParams();
    if (search) qs.set("search", search);
    if (activeFilter) qs.set("active", activeFilter);
    return qs;
  }, [search, activeFilter]);

  const load = useCallback(async () => {
    if (!canView) return;
    const qs = buildFilterParams();
    qs.set("page", String(page));
    qs.set("per_page", String(perPage));
    const res = await apiFetch<ClientUser[]>(`/api/users/clients?${qs.toString()}`);
    setClients(res.data || []);
    setPagination(res.pagination || null);
  }, [canView, buildFilterParams, page, perPage]);

  useEffect(() => {
    load();
  }, [load]);

  const openCreate = () => {
    setEditing(null);
    setForm({ first_name: "", last_name: "", email: "", phone: "", company: "", password: "", password_confirm: "" });
    setModalOpen(true);
  };

  const openEdit = (c: ClientUser) => {
    setEditing(c);
    setForm({
      first_name: c.first_name,
      last_name: c.last_name,
      email: c.email,
      phone: c.phone,
      company: c.company,
      password: "",
      password_confirm: "",
    });
    setModalOpen(true);
  };

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      if (editing) {
        await apiFetch("/api/auth/edit-user", {
          method: "POST",
          body: JSON.stringify({ update_id: editing.id, ...form, groups: 3 }),
        });
        toast.success(tr("Client updated successfully."));
      } else {
        await apiFetch("/api/auth/create-user", {
          method: "POST",
          body: JSON.stringify({ ...form, groups: 3 }),
        });
        toast.success(tr("Client created successfully."));
      }
      setModalOpen(false);
      await load();
    } catch (e: unknown) {
      toast.error(e instanceof Error ? e.message : tr("Action failed"));
    }
  };

  const toggleActive = async (c: ClientUser) => {
    try {
      const ep = c.active === 1 ? `/api/auth/deactivate/${c.id}` : `/api/auth/activate/${c.id}`;
      await apiFetch(ep, { method: "POST" });
      toast.success(c.active === 1 ? tr("Client deactivated.") : tr("Client activated."));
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
    if (!confirm(tr("Delete this client?"))) return;
    try {
      await apiFetch(`/api/auth/users/${id}`, { method: "DELETE" });
      toast.success(tr("Client deleted."));
      await load();
    } catch (e: unknown) {
      toast.error(e instanceof Error ? e.message : tr("Delete failed"));
    }
  };

  return (
    <AppShell title="Clients" permission="client_view">
      <div className="space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex flex-wrap items-center gap-2">
            <input
              className="input w-56"
              placeholder={tr("Search clients...")}
              value={search}
              onChange={(e) => { setSearch(e.target.value); setPage(1); }}
            />
            <select className="input w-40" value={activeFilter} onChange={(e) => { setActiveFilter(e.target.value); setPage(1); }}>
              <option value="">{tr("All Accounts")}</option>
              <option value="1">{tr("Active")}</option>
              <option value="0">{tr("Inactive")}</option>
            </select>
          </div>
          <div className="flex items-center gap-2 shrink-0">
            <ExportExcelButton endpoint="/api/users/clients/export" params={buildFilterParams} />
            {isAdmin && (
              <button onClick={openCreate} className="btn-primary">
                <Plus className="w-4 h-4" /> {tr("Add Client")}
              </button>
            )}
          </div>
        </div>

        <div className="card overflow-x-auto">
          <table className="w-full text-sm text-left">
            <thead className="bg-slate-50 text-xs uppercase text-slate-500 border-b border-slate-200">
              <tr>
                <th className="px-4 py-3">{tr("Name")}</th>
                <th className="px-4 py-3">{tr("Company")}</th>
                <th className="px-4 py-3">{tr("Email / Phone")}</th>
                <th className="px-4 py-3">{tr("Projects")}</th>
                <th className="px-4 py-3">{tr("Status")}</th>
                {isAdmin && <th className="px-4 py-3 text-right">{tr("Actions")}</th>}
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {clients.map((c) => (
                <tr key={c.id} className="hover:bg-slate-50">
                  <td className="px-4 py-3 font-medium flex items-center gap-2.5">
                    <span className="w-8 h-8 rounded-full bg-slate-700 text-white text-xs font-bold flex items-center justify-center">
                      {c.short_name}
                    </span>
                    <span>{c.full_name}</span>
                  </td>
                  <td className="px-4 py-3 text-slate-600">{c.company || "-"}</td>
                  <td className="px-4 py-3 text-xs text-slate-600">
                    <div>{c.email}</div>
                    <div className="text-slate-400">{c.phone || "-"}</div>
                  </td>
                  <td className="px-4 py-3 text-xs">{c.projects_count}</td>
                  <td className="px-4 py-3">
                    <button onClick={() => isAdmin && toggleActive(c)} disabled={!isAdmin}>
                      <Badge variant={c.active === 1 ? "success" : "danger"}>
                        {c.active === 1 ? tr("Active") : tr("Inactive")}
                      </Badge>
                    </button>
                  </td>
                  {isAdmin && (
                    <td className="px-4 py-3 text-right space-x-2">
                      <button onClick={() => loginAs(c.id)} className="text-slate-500 hover:text-primary" title="Login as client">
                        <LogIn className="w-4 h-4 inline" />
                      </button>
                      <button onClick={() => openEdit(c)} className="text-sky-600"><Edit2 className="w-4 h-4 inline" /></button>
                      <button onClick={() => del(c.id)} className="text-rose-600"><Trash2 className="w-4 h-4 inline" /></button>
                    </td>
                  )}
                </tr>
              ))}
            </tbody>
          </table>
          {clients.length === 0 && <div className="p-8 text-center text-sm text-slate-400">{tr("No clients found.")}</div>}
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

      <Modal open={modalOpen} onClose={() => setModalOpen(false)} title={editing ? tr("Edit Client") : tr("Create Client")}>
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
              <label className="label">{tr("Company")}</label>
              <input className="input" value={form.company} onChange={(e) => setForm({ ...form, company: e.target.value })} />
            </div>
            <div>
              <label className="label">{tr("Phone")}</label>
              <input className="input" value={form.phone} onChange={(e) => setForm({ ...form, phone: e.target.value })} />
            </div>
            <div>
              <label className="label">{editing ? tr("New Password (leave blank to keep)") : tr("New Password (min 8 chars)")}</label>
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
