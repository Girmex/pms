"use client";

import React, { useEffect, useState, useCallback } from "react";
import Link from "next/link";
import { AppShell } from "@/components/AppShell";
import { useAuth } from "@/context/AuthContext";
import { apiFetch, DEFAULT_PAGE_SIZE, formatDateTimeStr, type PaginationMeta } from "@/lib/api";
import { Badge, Modal, NumberInput, Pagination, ExportExcelButton } from "@/components/UI";
import { Plus, Video, Edit2, Trash2, Square } from "lucide-react";

interface Meeting {
  id: number;
  created_by: number;
  created_user: string;
  title: string;
  duration: number;
  users: number[];
  status: number;
  status_label: string;
  starting_date_and_time: string;
}

export default function MeetingsPage() {
  const { user, isAdmin, hasPermission, tr } = useAuth();
  const canView = isAdmin || hasPermission("meetings_view");
  const canManage = isAdmin || hasPermission("meetings_create") || hasPermission("meetings_edit");
  const [meetings, setMeetings] = useState<Meeting[]>([]);
  const [allUsers, setAllUsers] = useState<{ id: number; full_name: string }[]>([]);
  const [search, setSearch] = useState("");
  const [statusFilter, setStatusFilter] = useState("");
  const [fromDate, setFromDate] = useState("");
  const [toDate, setToDate] = useState("");
  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(DEFAULT_PAGE_SIZE);
  const [pagination, setPagination] = useState<PaginationMeta | null>(null);
  const [modalOpen, setModalOpen] = useState(false);
  const [editingId, setEditingId] = useState<number | null>(null);
  const [form, setForm] = useState({
    title: "",
    starting_date_and_time: "",
    duration: 30,
    users: [] as number[],
    status: 0,
    send_email_notification: false,
  });

  const buildFilterParams = useCallback(() => {
    const qs = new URLSearchParams();
    if (search) qs.set("search", search);
    if (statusFilter) qs.set("status", statusFilter);
    if (fromDate) qs.set("from", fromDate);
    if (toDate) qs.set("to", toDate);
    return qs;
  }, [search, statusFilter, fromDate, toDate]);

  const load = useCallback(async () => {
    if (!canView) return;
    const qs = buildFilterParams();
    qs.set("page", String(page));
    qs.set("per_page", String(perPage));
    const [mRes, uRes] = await Promise.all([
      apiFetch<Meeting[]>(`/api/meetings?${qs.toString()}`),
      canManage ? apiFetch<{ id: number; full_name: string }[]>("/api/users/all?all=1").catch(() => ({ data: [] })) : Promise.resolve({ data: [] }),
    ]);
    setMeetings(mRes.data || []);
    setPagination(mRes.pagination || null);
    setAllUsers(uRes.data || []);
  }, [canView, canManage, buildFilterParams, page, perPage]);

  useEffect(() => {
    load();
  }, [load]);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (editingId) {
      await apiFetch("/api/meetings", { method: "PUT", body: JSON.stringify({ ...form, update_id: editingId }) });
    } else {
      await apiFetch("/api/meetings", { method: "POST", body: JSON.stringify(form) });
    }
    setModalOpen(false);
    await load();
  };

  const endMeeting = async (id: number) => {
    await apiFetch(`/api/meetings/${id}/end`, { method: "POST" });
    await load();
  };

  const del = async (id: number) => {
    if (!confirm(tr("Delete this meeting?"))) return;
    await apiFetch(`/api/meetings/${id}`, { method: "DELETE" });
    await load();
  };

  return (
    <AppShell title="Video Meetings" permission="meetings_view">
      <div className="space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex flex-wrap items-center gap-2">
            <input className="input w-48" placeholder={tr("Search meetings...")} value={search} onChange={(e) => { setSearch(e.target.value); setPage(1); }} />
            <select className="input w-36" value={statusFilter} onChange={(e) => { setStatusFilter(e.target.value); setPage(1); }}>
              <option value="">{tr("All Statuses")}</option>
              <option value="0">{tr("Scheduled")}</option>
              <option value="1">{tr("Running")}</option>
              <option value="2">{tr("Completed")}</option>
            </select>
            <input type="date" className="input w-36" value={fromDate} onChange={(e) => { setFromDate(e.target.value); setPage(1); }} title={tr("From")} />
            <input type="date" className="input w-36" value={toDate} onChange={(e) => { setToDate(e.target.value); setPage(1); }} title={tr("To")} />
          </div>
          <div className="flex items-center gap-2 shrink-0">
            <ExportExcelButton endpoint="/api/meetings/export" params={buildFilterParams} />
            {(isAdmin || hasPermission("meetings_create")) && (
              <button
                onClick={() => {
                  setEditingId(null);
                  setForm({
                    title: "",
                    starting_date_and_time: new Date().toISOString().slice(0, 16),
                    duration: 30,
                    users: [],
                    status: 0,
                    send_email_notification: false,
                  });
                  setModalOpen(true);
                }}
                className="btn-primary"
              >
                <Plus className="w-4 h-4" /> {tr("Schedule Meeting")}
              </button>
            )}
          </div>
        </div>

        <div className="card overflow-x-auto">
          <table className="w-full text-sm text-left">
            <thead className="bg-slate-50 text-xs uppercase text-slate-500 border-b border-slate-200">
              <tr>
                <th className="px-4 py-3">{tr("Title")}</th>
                <th className="px-4 py-3">{tr("Host")}</th>
                <th className="px-4 py-3">{tr("Starting Time")}</th>
                <th className="px-4 py-3">{tr("Duration")}</th>
                <th className="px-4 py-3">{tr("Status")}</th>
                <th className="px-4 py-3 text-right">{tr("Actions")}</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {meetings.map((m) => (
                <tr key={m.id} className="hover:bg-slate-50">
                  <td className="px-4 py-3 font-semibold text-slate-900">{m.title}</td>
                  <td className="px-4 py-3 text-xs">{m.created_user}</td>
                  <td className="px-4 py-3 text-xs">{formatDateTimeStr(m.starting_date_and_time)}</td>
                  <td className="px-4 py-3 text-xs">{m.duration} {tr("mins")}</td>
                  <td className="px-4 py-3">
                    <Badge variant={m.status === 1 ? "success" : m.status === 2 ? "secondary" : "info"}>
                      {tr(m.status_label)}
                    </Badge>
                  </td>
                  <td className="px-4 py-3 text-right space-x-2">
                    {m.status !== 2 && (
                      <Link href={`/portal/meetings/${m.id}`} className="btn-primary py-1 px-2.5 text-xs">
                        <Video className="w-3.5 h-3.5" /> {m.status === 1 ? tr("Join") : tr("Start")}
                      </Link>
                    )}
                    {(isAdmin || m.created_by === user?.id) && m.status === 1 && (
                      <button onClick={() => endMeeting(m.id)} className="text-amber-600" title={tr("End Meeting")}>
                        <Square className="w-4 h-4 inline" />
                      </button>
                    )}
                    {(isAdmin || hasPermission("meetings_edit")) && (
                      <button
                        onClick={() => {
                          setEditingId(m.id);
                          setForm({
                            title: m.title,
                            starting_date_and_time: m.starting_date_and_time.slice(0, 16),
                            duration: m.duration,
                            users: m.users || [],
                            status: m.status,
                            send_email_notification: false,
                          });
                          setModalOpen(true);
                        }}
                        className="text-sky-600"
                      >
                        <Edit2 className="w-4 h-4 inline" />
                      </button>
                    )}
                    {(isAdmin || hasPermission("meetings_delete")) && (
                      <button onClick={() => del(m.id)} className="text-rose-600"><Trash2 className="w-4 h-4 inline" /></button>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          {meetings.length === 0 && <div className="p-8 text-center text-sm text-slate-400">{tr("No meetings scheduled.")}</div>}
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

      <Modal open={modalOpen} onClose={() => setModalOpen(false)} title={editingId ? tr("Edit Meeting") : tr("Schedule Meeting")}>
        <form onSubmit={submit} className="space-y-4">
          <div>
            <label className="label">{tr("Title")}</label>
            <input className="input" required value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} />
          </div>
          <div className="grid grid-cols-2 gap-3">
            <div>
              <label className="label">{tr("Starting Time")}</label>
              <input type="datetime-local" className="input" required value={form.starting_date_and_time} onChange={(e) => setForm({ ...form, starting_date_and_time: e.target.value })} />
            </div>
            <div>
              <label className="label">{tr("Duration (Minutes)")}</label>
              <NumberInput min={1} className="input" required value={form.duration} onValueChange={(val) => setForm({ ...form, duration: val })} />
            </div>
          </div>
          {editingId && (
            <div>
              <label className="label">{tr("Status")}</label>
              <select className="input" value={form.status} onChange={(e) => setForm({ ...form, status: Number(e.target.value) })}>
                <option value={0}>{tr("Scheduled")}</option>
                <option value={1}>{tr("Running")}</option>
                <option value={2}>{tr("Completed")}</option>
              </select>
            </div>
          )}
          <div>
            <label className="label">{tr("Participants")}</label>
            <div className="max-h-32 overflow-y-auto border border-slate-200 rounded-lg p-2 grid grid-cols-2 gap-1.5">
              {allUsers.map((u) => (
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
            <button type="submit" className="btn-primary">{editingId ? tr("Update") : tr("Schedule")}</button>
          </div>
        </form>
      </Modal>
    </AppShell>
  );
}
