"use client";

import React, { useEffect, useState, useCallback } from "react";
import Link from "next/link";
import { AppShell } from "@/components/AppShell";
import { useAuth } from "@/context/AuthContext";
import { useToast } from "@/context/ToastContext";
import { apiFetch, DEFAULT_PAGE_SIZE, type PaginationMeta } from "@/lib/api";
import { Badge, Modal, Pagination, ExportExcelButton } from "@/components/UI";
import { Plus, Edit2, Trash2, UserCheck, FileSpreadsheet } from "lucide-react";

interface Lead {
  id: number;
  company: string;
  value: string;
  source: string;
  email: string;
  mobile: string;
  assigned: number;
  assigned_name: string;
  status: string;
}

const LEAD_BADGE: Record<string, string> = {
  new: "info",
  qualified: "primary",
  discussion: "warning",
  won: "success",
  lost: "danger",
};

export default function LeadsPage() {
  const { isAdmin, hasPermission, tr } = useAuth();
  const toast = useToast();
  const canView = isAdmin || hasPermission("lead_view");
  const canSeeTeam = isAdmin || hasPermission("user_view") || hasPermission("lead_create") || hasPermission("lead_edit");
  const [leads, setLeads] = useState<Lead[]>([]);
  const [team, setTeam] = useState<{ id: number; full_name: string; role?: string }[]>([]);
  const [assignedFilter, setAssignedFilter] = useState("");
  const [statusFilter, setStatusFilter] = useState("");
  const [fromDate, setFromDate] = useState("");
  const [toDate, setToDate] = useState("");
  const [search, setSearch] = useState("");
  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(DEFAULT_PAGE_SIZE);
  const [pagination, setPagination] = useState<PaginationMeta | null>(null);

  const [modalOpen, setModalOpen] = useState(false);
  const [editingId, setEditingId] = useState<number | null>(null);
  const [form, setForm] = useState({
    company: "",
    value: "",
    source: "",
    email: "",
    mobile: "",
    assigned: 0,
    status: "new",
  });

  const [convertLead, setConvertLead] = useState<Lead | null>(null);
  const [convForm, setConvForm] = useState({ first_name: "", last_name: "", password: "", password_confirm: "" });

  const buildFilterParams = useCallback(() => {
    const qs = new URLSearchParams();
    if (assignedFilter) qs.set("assigned", assignedFilter);
    if (statusFilter) qs.set("status", statusFilter);
    if (fromDate) qs.set("from", fromDate);
    if (toDate) qs.set("to", toDate);
    if (search) qs.set("search", search);
    return qs;
  }, [assignedFilter, statusFilter, fromDate, toDate, search]);

  const load = useCallback(async () => {
    if (!canView) return;
    const qs = buildFilterParams();
    qs.set("page", String(page));
    qs.set("per_page", String(perPage));
    const [lRes, uRes] = await Promise.all([
      apiFetch<Lead[]>(`/api/leads?${qs.toString()}`),
      canSeeTeam
        ? apiFetch<{ id: number; full_name: string }[]>("/api/users/team?all=1").catch(() => ({ data: [] }))
        : Promise.resolve({ data: [] }),
    ]);
    setLeads(lRes.data || []);
    setPagination(lRes.pagination || null);
    setTeam(uRes.data || []);
  }, [canView, canSeeTeam, buildFilterParams, page, perPage]);

  useEffect(() => {
    load();
  }, [load]);

  const openCreate = () => {
    setEditingId(null);
    setForm({ company: "", value: "", source: "", email: "", mobile: "", assigned: 0, status: "new" });
    setModalOpen(true);
  };

  const openEdit = (l: Lead) => {
    setEditingId(l.id);
    setForm({
      company: l.company,
      value: l.value,
      source: l.source,
      email: l.email,
      mobile: l.mobile,
      assigned: l.assigned,
      status: l.status,
    });
    setModalOpen(true);
  };

  const save = async (e: React.FormEvent) => {
    e.preventDefault();
    if (editingId) {
      await apiFetch("/api/leads", { method: "PUT", body: JSON.stringify({ ...form, update_id: editingId }) });
    } else {
      await apiFetch("/api/leads", { method: "POST", body: JSON.stringify(form) });
    }
    setModalOpen(false);
    await load();
  };

  const del = async (id: number) => {
    if (!confirm("Delete this lead?")) return;
    await apiFetch(`/api/leads/${id}`, { method: "DELETE" });
    await load();
  };

  const handleConvert = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!convertLead) return;
    try {
      await apiFetch("/api/auth/create-user", {
        method: "POST",
        body: JSON.stringify({
          first_name: convForm.first_name,
          last_name: convForm.last_name,
          email: convertLead.email,
          phone: convertLead.mobile,
          company: convertLead.company,
          password: convForm.password,
          password_confirm: convForm.password_confirm,
          groups: 3,
          delete_lead: convertLead.id,
        }),
      });
      setConvertLead(null);
      toast.success(tr("Lead converted to client successfully."));
      await load();
    } catch (err: unknown) {
      toast.error(err instanceof Error ? err.message : tr("Conversion failed"));
    }
  };

  return (
    <AppShell title="Leads" permission="lead_view">
      <div className="space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex flex-wrap items-center gap-2">
            <input className="input w-48" placeholder={tr("Search leads...")} value={search} onChange={(e) => { setSearch(e.target.value); setPage(1); }} />
            {(isAdmin || hasPermission("lead_view_all")) && team.length > 0 && (
              <select className="input w-44" value={assignedFilter} onChange={(e) => { setAssignedFilter(e.target.value); setPage(1); }}>
                <option value="">{tr("All Assignees")}</option>
                {team.map((u) => (
                  <option key={u.id} value={u.id}>{u.full_name}{u.role ? ` (${tr(u.role)})` : ""}</option>
                ))}
              </select>
            )}
            <select className="input w-40" value={statusFilter} onChange={(e) => { setStatusFilter(e.target.value); setPage(1); }}>
              <option value="">{tr("All Statuses")}</option>
              <option value="new">{tr("New")}</option>
              <option value="qualified">{tr("Qualified")}</option>
              <option value="discussion">{tr("Discussion")}</option>
              <option value="won">{tr("Won")}</option>
              <option value="lost">{tr("Lost")}</option>
            </select>
            <input type="date" className="input w-36" value={fromDate} onChange={(e) => { setFromDate(e.target.value); setPage(1); }} title={tr("From")} />
            <input type="date" className="input w-36" value={toDate} onChange={(e) => { setToDate(e.target.value); setPage(1); }} title={tr("To")} />
          </div>
          <div className="flex items-center gap-2 shrink-0">
            <ExportExcelButton endpoint="/api/leads/export" params={buildFilterParams} />
            {(isAdmin || hasPermission("lead_create")) && (
              <button onClick={openCreate} className="btn-primary">
                <Plus className="w-4 h-4" /> {tr("Add Lead")}
              </button>
            )}
          </div>
        </div>

        <div className="card overflow-x-auto">
          <table className="w-full text-sm text-left">
            <thead className="bg-slate-50 text-xs uppercase text-slate-500 border-b border-slate-200">
              <tr>
                <th className="px-4 py-3">{tr("Company")}</th>
                <th className="px-4 py-3">{tr("Contact Details")}</th>
                <th className="px-4 py-3">{tr("Value / Source")}</th>
                <th className="px-4 py-3">{tr("Assigned")}</th>
                <th className="px-4 py-3">{tr("Status")}</th>
                <th className="px-4 py-3 text-right">{tr("Actions")}</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {leads.map((l) => (
                <tr key={l.id} className="hover:bg-slate-50">
                  <td className="px-4 py-3 font-medium">{l.company}</td>
                  <td className="px-4 py-3 text-xs text-slate-600">
                    <div>{l.email}</div>
                    <div className="text-slate-400">{l.mobile || "-"}</div>
                  </td>
                  <td className="px-4 py-3 text-xs">
                    <div className="font-semibold">{l.value}</div>
                    <div className="text-slate-400">{l.source}</div>
                  </td>
                  <td className="px-4 py-3 text-xs">{l.assigned_name || "-"}</td>
                  <td className="px-4 py-3"><Badge variant={LEAD_BADGE[l.status] || "info"}>{tr(l.status)}</Badge></td>
                  <td className="px-4 py-3 text-right space-x-2 whitespace-nowrap">
                    {(isAdmin || hasPermission("estimate_view")) && (
                      <Link
                        href={`/portal/estimates?lead_id=${l.id}`}
                        className="text-indigo-600 hover:text-indigo-700"
                        title={tr("BOQ Proposals")}
                      >
                        <FileSpreadsheet className="w-4 h-4 inline" />
                      </Link>
                    )}
                    {isAdmin && (
                      <button
                        onClick={() => {
                          setConvertLead(l);
                          setConvForm({ first_name: l.company, last_name: "Client", password: "", password_confirm: "" });
                        }}
                        className="text-emerald-600"
                        title={tr("Convert to Client")}
                      >
                        <UserCheck className="w-4 h-4 inline" />
                      </button>
                    )}
                    {(isAdmin || hasPermission("lead_edit")) && (
                      <button onClick={() => openEdit(l)} className="text-sky-600"><Edit2 className="w-4 h-4 inline" /></button>
                    )}
                    {(isAdmin || hasPermission("lead_delete")) && (
                      <button onClick={() => del(l.id)} className="text-rose-600"><Trash2 className="w-4 h-4 inline" /></button>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          {leads.length === 0 && <div className="p-8 text-center text-sm text-slate-400">{tr("No leads found.")}</div>}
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

      <Modal open={modalOpen} onClose={() => setModalOpen(false)} title={editingId ? tr("Edit Lead") : tr("New Lead")}>
        <form onSubmit={save} className="space-y-4">
          <div className="grid grid-cols-2 gap-3">
            <div>
              <label className="label">{tr("Company")}</label>
              <input className="input" required value={form.company} onChange={(e) => setForm({ ...form, company: e.target.value })} />
            </div>
            <div>
              <label className="label">{tr("Email")}</label>
              <input type="email" className="input" required value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} />
            </div>
            <div>
              <label className="label">{tr("Value")}</label>
              <input className="input" required value={form.value} onChange={(e) => setForm({ ...form, value: e.target.value })} />
            </div>
            <div>
              <label className="label">{tr("Source")}</label>
              <input className="input" required value={form.source} onChange={(e) => setForm({ ...form, source: e.target.value })} />
            </div>
            <div>
              <label className="label">{tr("Mobile")}</label>
              <input className="input" value={form.mobile} onChange={(e) => setForm({ ...form, mobile: e.target.value })} />
            </div>
            <div>
              <label className="label">{tr("Status")}</label>
              <select className="input" value={form.status} onChange={(e) => setForm({ ...form, status: e.target.value })}>
                <option value="new">{tr("New")}</option>
                <option value="qualified">{tr("Qualified")}</option>
                <option value="discussion">{tr("Discussion")}</option>
                <option value="won">{tr("Won")}</option>
                <option value="lost">{tr("Lost")}</option>
              </select>
            </div>
            <div className="col-span-2">
              <label className="label">{tr("Assigned To")}</label>
              <select className="input" value={form.assigned} onChange={(e) => setForm({ ...form, assigned: Number(e.target.value) })}>
                <option value={0}>{tr("Current User")}</option>
                {team.map((u) => (
                  <option key={u.id} value={u.id}>{u.full_name}{u.role ? ` (${tr(u.role)})` : ""}</option>
                ))}
              </select>
            </div>
          </div>
          <div className="flex justify-end gap-2">
            <button type="button" onClick={() => setModalOpen(false)} className="btn-secondary">{tr("Cancel")}</button>
            <button type="submit" className="btn-primary">{editingId ? tr("Update") : tr("Create")}</button>
          </div>
        </form>
      </Modal>

      <Modal open={Boolean(convertLead)} onClose={() => setConvertLead(null)} title={tr("Convert Lead to Client")}>
        <form onSubmit={handleConvert} className="space-y-4">
          <p className="text-xs text-slate-600">
            {tr("Creating client account for")} <strong>{convertLead?.company}</strong> ({convertLead?.email}).
          </p>
          <div className="grid grid-cols-2 gap-3">
            <div>
              <label className="label">{tr("First Name")}</label>
              <input className="input" required value={convForm.first_name} onChange={(e) => setConvForm({ ...convForm, first_name: e.target.value })} />
            </div>
            <div>
              <label className="label">{tr("Last Name")}</label>
              <input className="input" required value={convForm.last_name} onChange={(e) => setConvForm({ ...convForm, last_name: e.target.value })} />
            </div>
            <div>
              <label className="label">{tr("Password (min 8)")}</label>
              <input type="password" className="input" required minLength={8} value={convForm.password} onChange={(e) => setConvForm({ ...convForm, password: e.target.value })} />
            </div>
            <div>
              <label className="label">{tr("Confirm Password")}</label>
              <input type="password" className="input" required minLength={8} value={convForm.password_confirm} onChange={(e) => setConvForm({ ...convForm, password_confirm: e.target.value })} />
            </div>
          </div>
          <div className="flex justify-end gap-2">
            <button type="button" onClick={() => setConvertLead(null)} className="btn-secondary">{tr("Cancel")}</button>
            <button type="submit" className="btn-primary">{tr("Convert to Client")}</button>
          </div>
        </form>
      </Modal>
    </AppShell>
  );
}
