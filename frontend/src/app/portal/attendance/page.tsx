"use client";

import React, { useEffect, useState, useCallback } from "react";
import { AppShell } from "@/components/AppShell";
import { useAuth } from "@/context/AuthContext";
import { apiFetch, DEFAULT_PAGE_SIZE, formatDateTimeStr, type PaginationMeta } from "@/lib/api";
import { Badge, Modal, Pagination, ExportExcelButton } from "@/components/UI";
import { Fingerprint, Plus, Edit2, Trash2 } from "lucide-react";

interface AttendanceRow {
  id: number;
  user_id: number;
  user_name: string;
  note: string;
  check_in: string;
  check_out: string | null;
  total_time: string;
}

export default function AttendancePage() {
  const { isAdmin, isClient, tr } = useAuth();
  const [rows, setRows] = useState<AttendanceRow[]>([]);
  const [team, setTeam] = useState<{ id: number; full_name: string }[]>([]);
  const [fromDate, setFromDate] = useState("");
  const [toDate, setToDate] = useState("");
  const [userFilter, setUserFilter] = useState("");
  const [search, setSearch] = useState("");
  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(DEFAULT_PAGE_SIZE);
  const [pagination, setPagination] = useState<PaginationMeta | null>(null);

  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<AttendanceRow | null>(null);
  const [form, setForm] = useState({ user_id: 0, check_in: "", check_out: "", note: "" });

  const buildFilterParams = useCallback(() => {
    const qs = new URLSearchParams();
    if (fromDate) qs.set("from", fromDate);
    if (toDate) qs.set("to", toDate);
    if (userFilter) qs.set("user_id", userFilter);
    if (search) qs.set("search", search);
    return qs;
  }, [fromDate, toDate, userFilter, search]);

  const load = useCallback(async () => {
    if (isClient) return;
    const qs = buildFilterParams();
    qs.set("page", String(page));
    qs.set("per_page", String(perPage));

    const [aRes, uRes] = await Promise.all([
      apiFetch<AttendanceRow[]>(`/api/attendance?${qs.toString()}`),
      isAdmin ? apiFetch<{ id: number; full_name: string }[]>("/api/users/team?all=1").catch(() => ({ data: [] })) : Promise.resolve({ data: [] }),
    ]);
    setRows(aRes.data || []);
    setPagination(aRes.pagination || null);
    setTeam(uRes.data || []);
  }, [isAdmin, isClient, buildFilterParams, page, perPage]);

  useEffect(() => {
    load();
  }, [load]);

  const toggleInOut = async () => {
    await apiFetch("/api/attendance/in-out", { method: "POST" });
    await load();
  };

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (editing) {
      await apiFetch("/api/attendance", { method: "PUT", body: JSON.stringify({ ...form, update_id: editing.id }) });
    } else {
      await apiFetch("/api/attendance", { method: "POST", body: JSON.stringify(form) });
    }
    setModalOpen(false);
    await load();
  };

  const del = async (id: number) => {
    if (!confirm(tr("Delete this attendance entry?"))) return;
    await apiFetch(`/api/attendance/${id}`, { method: "DELETE" });
    await load();
  };

  return (
    <AppShell title="Attendance" nonClientOnly>
      <div className="space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex flex-wrap items-center gap-2">
            <input className="input w-44" placeholder={tr("Search attendance...")} value={search} onChange={(e) => { setSearch(e.target.value); setPage(1); }} />
            {isAdmin && (
              <select className="input w-44" value={userFilter} onChange={(e) => { setUserFilter(e.target.value); setPage(1); }}>
                <option value="">{tr("All Members")}</option>
                {team.map((u) => <option key={u.id} value={u.id}>{u.full_name}</option>)}
              </select>
            )}
            <input type="date" className="input w-40" value={fromDate} onChange={(e) => { setFromDate(e.target.value); setPage(1); }} title={tr("From")} />
            <input type="date" className="input w-40" value={toDate} onChange={(e) => { setToDate(e.target.value); setPage(1); }} title={tr("To")} />
          </div>
          <div className="flex flex-wrap gap-2">
            <ExportExcelButton endpoint="/api/attendance/export" params={buildFilterParams} />
            <button onClick={toggleInOut} className="btn-secondary">
              <Fingerprint className="w-4 h-4" /> {tr("Check In / Out")}
            </button>
            <button
              onClick={() => {
                setEditing(null);
                setForm({ user_id: 0, check_in: "", check_out: "", note: "" });
                setModalOpen(true);
              }}
              className="btn-primary"
            >
              <Plus className="w-4 h-4" /> {tr("Add Record")}
            </button>
          </div>
        </div>

        <div className="card overflow-x-auto">
          <table className="w-full text-sm text-left">
            <thead className="bg-slate-50 text-xs uppercase text-slate-500 border-b border-slate-200">
              <tr>
                <th className="px-4 py-3">{tr("User")}</th>
                <th className="px-4 py-3">{tr("Check In")}</th>
                <th className="px-4 py-3">{tr("Check Out")}</th>
                <th className="px-4 py-3">{tr("Total Time")}</th>
                <th className="px-4 py-3">{tr("Note")}</th>
                <th className="px-4 py-3 text-right">{tr("Actions")}</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {rows.map((r) => (
                <tr key={r.id} className="hover:bg-slate-50">
                  <td className="px-4 py-3 font-medium">{r.user_name}</td>
                  <td className="px-4 py-3 text-xs">{formatDateTimeStr(r.check_in)}</td>
                  <td className="px-4 py-3 text-xs">{r.check_out ? formatDateTimeStr(r.check_out) : "-"}</td>
                  <td className="px-4 py-3">
                    <Badge variant={r.total_time === "Running" ? "danger" : "info"}>{tr(r.total_time)}</Badge>
                  </td>
                  <td className="px-4 py-3 text-xs text-slate-600">{r.note || "-"}</td>
                  <td className="px-4 py-3 text-right space-x-2">
                    <button
                      onClick={() => {
                        setEditing(r);
                        setForm({
                          user_id: r.user_id,
                          check_in: r.check_in.slice(0, 16),
                          check_out: r.check_out ? r.check_out.slice(0, 16) : "",
                          note: r.note,
                        });
                        setModalOpen(true);
                      }}
                      className="text-sky-600"
                    >
                      <Edit2 className="w-4 h-4 inline" />
                    </button>
                    {isAdmin && (
                      <button onClick={() => del(r.id)} className="text-rose-600">
                        <Trash2 className="w-4 h-4 inline" />
                      </button>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          {rows.length === 0 && <div className="p-8 text-center text-sm text-slate-400">{tr("No attendance records found.")}</div>}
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

      <Modal open={modalOpen} onClose={() => setModalOpen(false)} title={editing ? tr("Edit Attendance") : tr("Add Attendance")}>
        <form onSubmit={submit} className="space-y-4">
          {isAdmin && (
            <div>
              <label className="label">{tr("Member")}</label>
              <select className="input" value={form.user_id} onChange={(e) => setForm({ ...form, user_id: Number(e.target.value) })}>
                <option value={0}>{tr("Current User")}</option>
                {team.map((u) => <option key={u.id} value={u.id}>{u.full_name}</option>)}
              </select>
            </div>
          )}
          <div className="grid grid-cols-2 gap-3">
            <div>
              <label className="label">{tr("Check In")}</label>
              <input type="datetime-local" className="input" value={form.check_in} onChange={(e) => setForm({ ...form, check_in: e.target.value })} />
            </div>
            <div>
              <label className="label">{tr("Check Out")}</label>
              <input type="datetime-local" className="input" value={form.check_out} onChange={(e) => setForm({ ...form, check_out: e.target.value })} />
            </div>
          </div>
          <div>
            <label className="label">{tr("Note")}</label>
            <input className="input" value={form.note} onChange={(e) => setForm({ ...form, note: e.target.value })} />
          </div>
          <div className="flex justify-end gap-2">
            <button type="button" onClick={() => setModalOpen(false)} className="btn-secondary">{tr("Cancel")}</button>
            <button type="submit" className="btn-primary">{editing ? tr("Update") : tr("Save")}</button>
          </div>
        </form>
      </Modal>
    </AppShell>
  );
}
