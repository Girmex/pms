"use client";

import React, { useEffect, useState, useCallback } from "react";
import { AppShell } from "@/components/AppShell";
import { useAuth } from "@/context/AuthContext";
import { apiFetch, DEFAULT_PAGE_SIZE, type PaginationMeta } from "@/lib/api";
import { Badge, Modal, NumberInput, Pagination, ExportExcelButton } from "@/components/UI";
import { Plus, Edit2, Trash2 } from "lucide-react";

interface Leave {
  id: number;
  leave_reason: string;
  user_id: number;
  user_name: string;
  leave_days: number;
  starting_date: string;
  ending_date: string;
  status: number;
  status_label: string;
}

export default function LeavesPage() {
  const { isAdmin, isClient, tr } = useAuth();
  const [leaves, setLeaves] = useState<Leave[]>([]);
  const [team, setTeam] = useState<{ id: number; full_name: string }[]>([]);
  const [search, setSearch] = useState("");
  const [statusFilter, setStatusFilter] = useState("");
  const [userFilter, setUserFilter] = useState("");
  const [fromDate, setFromDate] = useState("");
  const [toDate, setToDate] = useState("");
  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(DEFAULT_PAGE_SIZE);
  const [pagination, setPagination] = useState<PaginationMeta | null>(null);
  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<Leave | null>(null);
  const [form, setForm] = useState({
    user_id: 0,
    leave_days: 1,
    starting_date: new Date().toISOString().slice(0, 10),
    ending_date: new Date().toISOString().slice(0, 10),
    leave_reason: "",
    status: 0,
  });

  const buildFilterParams = useCallback(() => {
    const qs = new URLSearchParams();
    if (search) qs.set("search", search);
    if (statusFilter) qs.set("status", statusFilter);
    if (userFilter) qs.set("user_id", userFilter);
    if (fromDate) qs.set("from", fromDate);
    if (toDate) qs.set("to", toDate);
    return qs;
  }, [search, statusFilter, userFilter, fromDate, toDate]);

  const load = useCallback(async () => {
    if (isClient) return;
    const qs = buildFilterParams();
    qs.set("page", String(page));
    qs.set("per_page", String(perPage));
    const [lRes, uRes] = await Promise.all([
      apiFetch<Leave[]>(`/api/leaves?${qs.toString()}`),
      isAdmin ? apiFetch<{ id: number; full_name: string }[]>("/api/users/team?all=1").catch(() => ({ data: [] })) : Promise.resolve({ data: [] }),
    ]);
    setLeaves(lRes.data || []);
    setPagination(lRes.pagination || null);
    setTeam(uRes.data || []);
  }, [isAdmin, isClient, buildFilterParams, page, perPage]);

  useEffect(() => {
    load();
  }, [load]);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (editing) {
      await apiFetch("/api/leaves", { method: "PUT", body: JSON.stringify({ ...form, update_id: editing.id }) });
    } else {
      await apiFetch("/api/leaves", { method: "POST", body: JSON.stringify(form) });
    }
    setModalOpen(false);
    await load();
  };

  const del = async (id: number) => {
    if (!confirm("Delete this leave request?")) return;
    await apiFetch(`/api/leaves/${id}`, { method: "DELETE" });
    await load();
  };

  return (
    <AppShell title="Leaves" nonClientOnly>
      <div className="space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex flex-wrap items-center gap-2">
            <input
              className="input w-44"
              placeholder={tr("Search leaves...")}
              value={search}
              onChange={(e) => { setSearch(e.target.value); setPage(1); }}
            />
            <select className="input w-36" value={statusFilter} onChange={(e) => { setStatusFilter(e.target.value); setPage(1); }}>
              <option value="">{tr("All Statuses")}</option>
              <option value="0">{tr("Pending")}</option>
              <option value="1">{tr("Approved")}</option>
              <option value="2">{tr("Rejected")}</option>
            </select>
            {isAdmin && (
              <select className="input w-40" value={userFilter} onChange={(e) => { setUserFilter(e.target.value); setPage(1); }}>
                <option value="">{tr("All Members")}</option>
                {team.map((u) => <option key={u.id} value={u.id}>{u.full_name}</option>)}
              </select>
            )}
            <input type="date" className="input w-36" value={fromDate} onChange={(e) => { setFromDate(e.target.value); setPage(1); }} title={tr("From")} />
            <input type="date" className="input w-36" value={toDate} onChange={(e) => { setToDate(e.target.value); setPage(1); }} title={tr("To")} />
          </div>
          <div className="flex items-center gap-2 shrink-0">
            <ExportExcelButton endpoint="/api/leaves/export" params={buildFilterParams} />
            <button
              onClick={() => {
                setEditing(null);
                setForm({
                  user_id: 0,
                  leave_days: 1,
                  starting_date: new Date().toISOString().slice(0, 10),
                  ending_date: new Date().toISOString().slice(0, 10),
                  leave_reason: "",
                  status: 0,
                });
                setModalOpen(true);
              }}
              className="btn-primary"
            >
              <Plus className="w-4 h-4" /> {tr("Apply Leave")}
            </button>
          </div>
        </div>

        <div className="card overflow-x-auto">
          <table className="w-full text-sm text-left">
            <thead className="bg-slate-50 text-xs uppercase text-slate-500 border-b border-slate-200">
              <tr>
                <th className="px-4 py-3">{tr("Member")}</th>
                <th className="px-4 py-3">{tr("Reason")}</th>
                <th className="px-4 py-3">{tr("Days")}</th>
                <th className="px-4 py-3">{tr("Dates")}</th>
                <th className="px-4 py-3">{tr("Status")}</th>
                <th className="px-4 py-3 text-right">{tr("Actions")}</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {leaves.map((l) => (
                <tr key={l.id} className="hover:bg-slate-50">
                  <td className="px-4 py-3 font-medium">{l.user_name}</td>
                  <td className="px-4 py-3 text-xs text-slate-600">{l.leave_reason}</td>
                  <td className="px-4 py-3">{l.leave_days}</td>
                  <td className="px-4 py-3 text-xs">{l.starting_date} → {l.ending_date}</td>
                  <td className="px-4 py-3">
                    <Badge variant={l.status === 1 ? "success" : l.status === 2 ? "danger" : "warning"}>
                      {tr(l.status_label)}
                    </Badge>
                  </td>
                  <td className="px-4 py-3 text-right space-x-2">
                    {(isAdmin || l.status === 0) && (
                      <>
                        <button
                          onClick={() => {
                            setEditing(l);
                            setForm({
                              user_id: l.user_id,
                              leave_days: l.leave_days,
                              starting_date: l.starting_date,
                              ending_date: l.ending_date,
                              leave_reason: l.leave_reason,
                              status: l.status,
                            });
                            setModalOpen(true);
                          }}
                          className="text-sky-600"
                        >
                          <Edit2 className="w-4 h-4 inline" />
                        </button>
                        <button onClick={() => del(l.id)} className="text-rose-600">
                          <Trash2 className="w-4 h-4 inline" />
                        </button>
                      </>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          {leaves.length === 0 && <div className="p-8 text-center text-sm text-slate-400">{tr("No leave requests found.")}</div>}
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

      <Modal open={modalOpen} onClose={() => setModalOpen(false)} title={editing ? tr("Edit Leave") : tr("Request Leave")}>
        <form onSubmit={submit} className="space-y-4">
          {isAdmin && (
            <div>
              <label className="label">{tr("Team Member")}</label>
              <select className="input" value={form.user_id} onChange={(e) => setForm({ ...form, user_id: Number(e.target.value) })}>
                <option value={0}>{tr("Current User")}</option>
                {team.map((u) => <option key={u.id} value={u.id}>{u.full_name}</option>)}
              </select>
            </div>
          )}
          <div className="grid grid-cols-3 gap-3">
            <div>
              <label className="label">{tr("Days")}</label>
              <NumberInput min={1} className="input" required value={form.leave_days} onValueChange={(val) => setForm({ ...form, leave_days: val })} />
            </div>
            <div>
              <label className="label">{tr("Starting Date")}</label>
              <input type="date" className="input" required value={form.starting_date} onChange={(e) => setForm({ ...form, starting_date: e.target.value })} />
            </div>
            <div>
              <label className="label">{tr("Ending Date")}</label>
              <input type="date" className="input" required value={form.ending_date} onChange={(e) => setForm({ ...form, ending_date: e.target.value })} />
            </div>
          </div>
          <div>
            <label className="label">{tr("Reason")}</label>
            <textarea className="input" rows={3} required value={form.leave_reason} onChange={(e) => setForm({ ...form, leave_reason: e.target.value })} />
          </div>
          {isAdmin && editing && (
            <div>
              <label className="label">{tr("Status")}</label>
              <select className="input" value={form.status} onChange={(e) => setForm({ ...form, status: Number(e.target.value) })}>
                <option value={0}>{tr("Pending")}</option>
                <option value={1}>{tr("Approved")}</option>
                <option value={2}>{tr("Rejected")}</option>
              </select>
            </div>
          )}
          <div className="flex justify-end gap-2">
            <button type="button" onClick={() => setModalOpen(false)} className="btn-secondary">{tr("Cancel")}</button>
            <button type="submit" className="btn-primary">{editing ? tr("Update") : tr("Submit")}</button>
          </div>
        </form>
      </Modal>
    </AppShell>
  );
}
