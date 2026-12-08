"use client";

import React, { useEffect, useState, useCallback } from "react";
import { AppShell } from "@/components/AppShell";
import { useAuth } from "@/context/AuthContext";
import { apiFetch, DEFAULT_PAGE_SIZE, formatCurrency, type PaginationMeta } from "@/lib/api";
import { Badge, Modal, NumberInput, Pagination, ExportExcelButton } from "@/components/UI";
import { Plus, Edit2, Trash2, ExternalLink, Check, X } from "lucide-react";

interface Expense {
  id: number;
  description: string;
  date: string;
  amount: number;
  category: string;
  status: number;
  status_label: string;
  team_member_id: number | null;
  team_member_name: string;
  client_id: number | null;
  client_name: string;
  project_id: number | null;
  project_title: string;
  receipt: string;
}

const EXPENSE_CATEGORIES = ["Material", "Labor", "Equipment", "Subcontractor", "Transport", "Permit", "Other"];

export default function ExpensesPage() {
  const { isAdmin, hasPermission, general, tr } = useAuth();
  const canView = isAdmin || hasPermission("expense_view");
  const canCreate = isAdmin || hasPermission("expense_create");
  const canEdit = isAdmin || hasPermission("expense_edit");
  const canDelete = isAdmin || hasPermission("expense_delete");

  const [expenses, setExpenses] = useState<Expense[]>([]);
  const [team, setTeam] = useState<{ id: number; full_name: string }[]>([]);
  const [clients, setClients] = useState<{ id: number; full_name: string }[]>([]);
  const [projects, setProjects] = useState<{ id: number; title: string }[]>([]);

  const [search, setSearch] = useState("");
  const [categoryFilter, setCategoryFilter] = useState("");
  const [projectFilter, setProjectFilter] = useState("");
  const [clientFilter, setClientFilter] = useState("");
  const [teamFilter, setTeamFilter] = useState("");
  const [fromDate, setFromDate] = useState("");
  const [toDate, setToDate] = useState("");
  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(DEFAULT_PAGE_SIZE);
  const [pagination, setPagination] = useState<PaginationMeta | null>(null);

  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<Expense | null>(null);
  const [form, setForm] = useState({
    description: "",
    date: new Date().toISOString().slice(0, 10),
    amount: 0,
    category: "Material",
    team_member_id: 0,
    client_id: 0,
    project_id: 0,
  });
  const [receiptFile, setReceiptFile] = useState<File | null>(null);

  const buildFilterParams = useCallback(() => {
    const qs = new URLSearchParams();
    if (search) qs.set("search", search);
    if (categoryFilter) qs.set("category", categoryFilter);
    if (projectFilter) qs.set("project_id", projectFilter);
    if (clientFilter) qs.set("client_id", clientFilter);
    if (teamFilter) qs.set("team_member_id", teamFilter);
    if (fromDate) qs.set("from", fromDate);
    if (toDate) qs.set("to", toDate);
    return qs;
  }, [search, categoryFilter, projectFilter, clientFilter, teamFilter, fromDate, toDate]);

  const load = useCallback(async () => {
    if (!canView) return;
    const qs = buildFilterParams();
    qs.set("page", String(page));
    qs.set("per_page", String(perPage));

    const [eRes, uRes, cRes, pRes] = await Promise.all([
      apiFetch<Expense[]>(`/api/expenses?${qs.toString()}`),
      apiFetch<{ id: number; full_name: string }[]>("/api/users/team?all=1").catch(() => ({ data: [] })),
      apiFetch<{ id: number; full_name: string }[]>("/api/users/clients?all=1").catch(() => ({ data: [] })),
      apiFetch<{ id: number; title: string }[]>("/api/projects?all=1").catch(() => ({ data: [] })),
    ]);
    setExpenses(eRes.data || []);
    setPagination(eRes.pagination || null);
    setTeam(uRes.data || []);
    setClients(cRes.data || []);
    setProjects(pRes.data || []);
  }, [canView, buildFilterParams, page, perPage]);

  useEffect(() => {
    load();
  }, [load]);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    const fd = new FormData();
    fd.append("description", form.description);
    fd.append("date", form.date);
    fd.append("amount", String(form.amount));
    fd.append("category", form.category);
    fd.append("team_member_id", String(form.team_member_id));
    fd.append("client_id", String(form.client_id));
    fd.append("project_id", String(form.project_id));
    if (receiptFile) fd.append("receipt", receiptFile);
    if (editing) {
      fd.append("update_id", String(editing.id));
      fd.append("old_receipt", editing.receipt || "");
      await apiFetch("/api/expenses", { method: "PUT", body: fd });
    } else {
      await apiFetch("/api/expenses", { method: "POST", body: fd });
    }
    setModalOpen(false);
    await load();
  };

  const setStatus = async (id: number, action: "approve" | "reject") => {
    await apiFetch(`/api/expenses/${id}/${action}`, { method: "POST" });
    await load();
  };

  const del = async (id: number) => {
    if (!confirm("Delete this expense?")) return;
    await apiFetch(`/api/expenses/${id}`, { method: "DELETE" });
    await load();
  };

  const sym = general.currency_symbol || "Br ";

  return (
    <AppShell title="Site & Project Expenses" permission="expense_view">
      <div className="space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex flex-wrap items-center gap-2">
            <input
              className="input w-44"
              placeholder={tr("Search expenses...")}
              value={search}
              onChange={(e) => { setSearch(e.target.value); setPage(1); }}
            />
            <select className="input w-36" value={categoryFilter} onChange={(e) => { setCategoryFilter(e.target.value); setPage(1); }}>
              <option value="">{tr("All Categories")}</option>
              {EXPENSE_CATEGORIES.map((c) => <option key={c} value={c}>{tr(c)}</option>)}
            </select>
            <select className="input w-40" value={projectFilter} onChange={(e) => { setProjectFilter(e.target.value); setPage(1); }}>
              <option value="">{tr("All Projects")}</option>
              {projects.map((p) => <option key={p.id} value={p.id}>{p.title}</option>)}
            </select>
            <select className="input w-36" value={clientFilter} onChange={(e) => { setClientFilter(e.target.value); setPage(1); }}>
              <option value="">{tr("All Clients")}</option>
              {clients.map((c) => <option key={c.id} value={c.id}>{c.full_name}</option>)}
            </select>
            {isAdmin && (
              <select className="input w-36" value={teamFilter} onChange={(e) => { setTeamFilter(e.target.value); setPage(1); }}>
                <option value="">{tr("All Members")}</option>
                {team.map((u) => <option key={u.id} value={u.id}>{u.full_name}</option>)}
              </select>
            )}
            <input type="date" className="input w-36" value={fromDate} onChange={(e) => { setFromDate(e.target.value); setPage(1); }} title={tr("From")} />
            <input type="date" className="input w-36" value={toDate} onChange={(e) => { setToDate(e.target.value); setPage(1); }} title={tr("To")} />
          </div>

          <div className="flex items-center gap-2 shrink-0">
            <ExportExcelButton endpoint="/api/expenses/export" params={buildFilterParams} />
            {canCreate && (
              <button
                onClick={() => {
                  setEditing(null);
                  setForm({ description: "", date: new Date().toISOString().slice(0, 10), amount: 0, category: "Material", team_member_id: 0, client_id: 0, project_id: 0 });
                  setReceiptFile(null);
                  setModalOpen(true);
                }}
                className="btn-primary"
              >
                <Plus className="w-4 h-4" /> {tr("Add Site Expense")}
              </button>
            )}
          </div>
        </div>

        <div className="card overflow-x-auto">
          <table className="w-full text-sm text-left">
            <thead className="bg-slate-50 text-xs uppercase text-slate-500 border-b border-slate-200">
              <tr>
                <th className="px-4 py-3">{tr("Date")}</th>
                <th className="px-4 py-3">{tr("Category")}</th>
                <th className="px-4 py-3">{tr("Description")}</th>
                <th className="px-4 py-3">{tr("Project / Client / Member")}</th>
                <th className="px-4 py-3">{tr("Amount")}</th>
                <th className="px-4 py-3">{tr("Receipt")}</th>
                <th className="px-4 py-3">{tr("Status")}</th>
                <th className="px-4 py-3 text-right">{tr("Actions")}</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {expenses.map((ex) => (
                <tr key={ex.id} className="hover:bg-slate-50">
                  <td className="px-4 py-3 text-xs">{ex.date}</td>
                  <td className="px-4 py-3 text-xs font-medium">{tr(ex.category || "Material")}</td>
                  <td className="px-4 py-3 font-medium">{ex.description}</td>
                  <td className="px-4 py-3 text-xs text-slate-600">
                    {ex.project_title || "-"} · {ex.client_name || "-"} · {ex.team_member_name || "-"}
                  </td>
                  <td className="px-4 py-3 font-semibold">{formatCurrency(ex.amount, sym)}</td>
                  <td className="px-4 py-3 text-xs">
                    {ex.receipt ? (
                      <a href={`/uploads/receipt/${ex.receipt}`} target="_blank" rel="noreferrer" className="text-primary inline-flex items-center gap-1">
                        {tr("View")} <ExternalLink className="w-3 h-3" />
                      </a>
                    ) : "-"}
                  </td>
                  <td className="px-4 py-3">
                    <Badge variant={ex.status === 1 ? "success" : ex.status === 2 ? "danger" : "warning"}>
                      {tr(ex.status_label || (ex.status === 1 ? "Approved" : ex.status === 2 ? "Rejected" : "Pending"))}
                    </Badge>
                  </td>
                  <td className="px-4 py-3 text-right space-x-2">
                    {isAdmin && ex.status === 0 && (
                      <>
                        <button onClick={() => setStatus(ex.id, "approve")} className="text-emerald-600" title="Approve">
                          <Check className="w-4 h-4 inline" />
                        </button>
                        <button onClick={() => setStatus(ex.id, "reject")} className="text-rose-600" title="Reject">
                          <X className="w-4 h-4 inline" />
                        </button>
                      </>
                    )}
                    {(isAdmin || (canEdit && ex.status === 0)) && (
                      <button
                        onClick={() => {
                          setEditing(ex);
                          setForm({
                            description: ex.description,
                            date: ex.date,
                            amount: ex.amount,
                            category: ex.category || "Material",
                            team_member_id: ex.team_member_id || 0,
                            client_id: ex.client_id || 0,
                            project_id: ex.project_id || 0,
                          });
                          setReceiptFile(null);
                          setModalOpen(true);
                        }}
                        className="text-sky-600"
                      >
                        <Edit2 className="w-4 h-4 inline" />
                      </button>
                    )}
                    {(isAdmin || (canDelete && ex.status === 0)) && (
                      <button onClick={() => del(ex.id)} className="text-rose-600">
                        <Trash2 className="w-4 h-4 inline" />
                      </button>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          {expenses.length === 0 && <div className="p-8 text-center text-sm text-slate-400">{tr("No expenses recorded.")}</div>}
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

      <Modal open={modalOpen} onClose={() => setModalOpen(false)} title={editing ? tr("Edit Expense") : tr("New Site Expense")}>
        <form onSubmit={submit} className="space-y-4">
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div className="sm:col-span-2">
              <label className="label">{tr("Description")}</label>
              <input className="input" required value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} placeholder="e.g. 100 bags Dangote Cement" />
            </div>
            <div>
              <label className="label">{tr("Category")}</label>
              <select className="input" value={form.category} onChange={(e) => setForm({ ...form, category: e.target.value })}>
                {EXPENSE_CATEGORIES.map((c) => <option key={c} value={c}>{tr(c)}</option>)}
              </select>
            </div>
            <div>
              <label className="label">{tr("Date")}</label>
              <input type="date" className="input" required value={form.date} onChange={(e) => setForm({ ...form, date: e.target.value })} />
            </div>
            <div>
              <label className="label">{tr("Amount")} ({sym})</label>
              <NumberInput min="0" step="0.01" className="input" required value={form.amount} onValueChange={(val) => setForm({ ...form, amount: val })} />
            </div>
            <div>
              <label className="label">{tr("Projects")}</label>
              <select className="input" value={form.project_id} onChange={(e) => setForm({ ...form, project_id: Number(e.target.value) })}>
                <option value={0}>{tr("None")}</option>
                {projects.map((p) => <option key={p.id} value={p.id}>{p.title}</option>)}
              </select>
            </div>
            <div>
              <label className="label">{tr("Client")}</label>
              <select className="input" value={form.client_id} onChange={(e) => setForm({ ...form, client_id: Number(e.target.value) })}>
                <option value={0}>{tr("None")}</option>
                {clients.map((c) => <option key={c.id} value={c.id}>{c.full_name}</option>)}
              </select>
            </div>
            {isAdmin && (
              <div>
                <label className="label">{tr("Team Member")}</label>
                <select className="input" value={form.team_member_id} onChange={(e) => setForm({ ...form, team_member_id: Number(e.target.value) })}>
                  <option value={0}>{tr("None")}</option>
                  {team.map((u) => <option key={u.id} value={u.id}>{u.full_name}</option>)}
                </select>
              </div>
            )}
          </div>
          <div>
            <label className="label">{tr("Receipt")}</label>
            <input type="file" className="input" onChange={(e) => setReceiptFile(e.target.files?.[0] || null)} />
          </div>
          {!isAdmin && (
            <div className="text-xs text-amber-700 bg-amber-50 p-2.5 rounded-lg">
              {tr("Team Member submissions start as Pending Approval until an Admin approves them.")}
            </div>
          )}
          <div className="flex justify-end gap-2">
            <button type="button" onClick={() => setModalOpen(false)} className="btn-secondary">{tr("Cancel")}</button>
            <button type="submit" className="btn-primary">{editing ? tr("Update") : tr("Submit Expense")}</button>
          </div>
        </form>
      </Modal>
    </AppShell>
  );
}
