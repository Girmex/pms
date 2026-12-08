"use client";

import React, { useCallback, useEffect, useState } from "react";
import Link from "next/link";
import { AppShell } from "@/components/AppShell";
import { useAuth } from "@/context/AuthContext";
import { useToast } from "@/context/ToastContext";
import { apiFetch, DEFAULT_PAGE_SIZE, formatDateTimeStr, type PaginationMeta } from "@/lib/api";
import { Badge, Modal, Pagination, ExportExcelButton } from "@/components/UI";
import {
  Inbox,
  Mail,
  Phone,
  MapPin,
  Eye,
  Trash2,
  UserPlus,
  CheckCircle2,
  RefreshCw,
  ExternalLink,
} from "lucide-react";

interface ContactMessage {
  id: number;
  name: string;
  email: string;
  phone: string;
  service: string;
  scopes: string[];
  location: string;
  budget: string;
  message: string;
  status: string;
  admin_note: string;
  lead_id: number | null;
  created: string;
}

const STATUS_BADGE: Record<string, string> = {
  unread: "warning",
  read: "info",
  replied: "success",
  archived: "secondary",
};

export default function ContactMessagesPage() {
  const { isAdmin, hasPermission, tr, subscribe } = useAuth();
  const toast = useToast();
  const canView =
    isAdmin ||
    hasPermission("lead_view") ||
    hasPermission("lead_view_all") ||
    hasPermission("setting_view") ||
    hasPermission("setting_update");
  const canEdit = isAdmin || hasPermission("lead_edit") || hasPermission("lead_view_all") || hasPermission("setting_update");
  const canDelete = isAdmin || hasPermission("lead_delete") || hasPermission("setting_update");
  const canSeeTeam = isAdmin || hasPermission("user_view") || hasPermission("lead_edit");

  const [messages, setMessages] = useState<ContactMessage[]>([]);
  const [team, setTeam] = useState<{ id: number; full_name: string; role?: string }[]>([]);
  const [statusFilter, setStatusFilter] = useState("");
  const [search, setSearch] = useState("");
  const [fromDate, setFromDate] = useState("");
  const [toDate, setToDate] = useState("");
  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(DEFAULT_PAGE_SIZE);
  const [pagination, setPagination] = useState<PaginationMeta | null>(null);
  const [summary, setSummary] = useState<Record<string, number> | null>(null);
  const [loading, setLoading] = useState(false);

  const [selected, setSelected] = useState<ContactMessage | null>(null);
  const [editStatus, setEditStatus] = useState("read");
  const [editNote, setEditNote] = useState("");
  const [assignTo, setAssignTo] = useState(0);
  const [saving, setSaving] = useState(false);

  const buildFilterParams = useCallback(() => {
    const qs = new URLSearchParams();
    if (statusFilter) qs.set("status", statusFilter);
    if (search.trim()) qs.set("search", search.trim());
    if (fromDate) qs.set("from", fromDate);
    if (toDate) qs.set("to", toDate);
    return qs;
  }, [statusFilter, search, fromDate, toDate]);

  const load = useCallback(async () => {
    if (!canView) return;
    setLoading(true);
    try {
      const qs = buildFilterParams();
      qs.set("page", String(page));
      qs.set("per_page", String(perPage));
      const [mRes, uRes] = await Promise.all([
        apiFetch<ContactMessage[]>(`/api/contact-messages?${qs.toString()}`),
        canSeeTeam
          ? apiFetch<{ id: number; full_name: string; role?: string }[]>("/api/users/team?all=1").catch(() => ({ data: [] }))
          : Promise.resolve({ data: [] }),
      ]);
      setMessages(mRes.data || []);
      setPagination(mRes.pagination || null);
      setSummary(mRes.summary || null);
      setTeam(uRes.data || []);
    } finally {
      setLoading(false);
    }
  }, [canView, canSeeTeam, buildFilterParams, page, perPage]);

  useEffect(() => {
    load();
  }, [load]);

  useEffect(() => {
    const u1 = subscribe("contact:new", () => load());
    const u2 = subscribe("contact:updated", () => load());
    return () => {
      u1();
      u2();
    };
  }, [subscribe, load]);

  const openDetail = async (m: ContactMessage) => {
    setSelected(m);
    const nextStatus = m.status === "unread" ? "read" : m.status;
    setEditStatus(nextStatus);
    setEditNote(m.admin_note || "");
    setAssignTo(0);

    if (m.status === "unread" && canEdit) {
      try {
        await apiFetch(`/api/contact-messages/${m.id}`, {
          method: "PUT",
          body: JSON.stringify({ status: "read", admin_note: m.admin_note || "" }),
        });
        setMessages((prev) => prev.map((it) => (it.id === m.id ? { ...it, status: "read" } : it)));
        setSelected((prev) => (prev ? { ...prev, status: "read" } : null));
      } catch {
        // ignore auto-read failure if user has read-only role
      }
    }
  };

  const saveUpdate = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!selected) return;
    setSaving(true);
    try {
      await apiFetch(`/api/contact-messages/${selected.id}`, {
        method: "PUT",
        body: JSON.stringify({ status: editStatus, admin_note: editNote }),
      });
      toast.success(tr("Contact message updated."));
      await load();
      setSelected((prev) => (prev ? { ...prev, status: editStatus, admin_note: editNote } : null));
    } catch (err) {
      toast.error(err instanceof Error ? err.message : tr("Failed to save"));
    } finally {
      setSaving(false);
    }
  };

  const convertToLead = async () => {
    if (!selected) return;
    setSaving(true);
    try {
      const res = await apiFetch<{ lead_id: number }>(`/api/contact-messages/${selected.id}/convert-lead`, {
        method: "POST",
        body: JSON.stringify({ assigned: assignTo }),
      });
      const leadId = res.data?.lead_id || 0;
      setSelected((prev) => (prev ? { ...prev, lead_id: leadId, status: prev.status === "unread" ? "read" : prev.status } : null));
      toast.success(tr("Inquiry converted to CRM Lead."));
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : tr("Failed to save"));
    } finally {
      setSaving(false);
    }
  };

  const deleteMsg = async (id: number) => {
    if (!confirm(tr("Delete this contact message?"))) return;
    try {
      await apiFetch(`/api/contact-messages/${id}`, { method: "DELETE" });
      if (selected?.id === id) setSelected(null);
      toast.success(tr("Contact message deleted."));
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : tr("Failed to delete"));
    }
  };

  const totalCount = summary?.total ?? messages.length;
  const unreadCount = summary?.unread ?? messages.filter((m) => m.status === "unread").length;
  const repliedCount = summary?.replied ?? messages.filter((m) => m.status === "replied").length;
  const convertedCount = summary?.converted ?? messages.filter((m) => Boolean(m.lead_id)).length;

  return (
    <AppShell
      title="Contact Messages"
      anyPermission={["lead_view", "lead_view_all", "setting_view", "setting_update"]}
    >
      <div className="space-y-5">
        {/* KPI Strip */}
        <div className="grid grid-cols-2 lg:grid-cols-4 gap-3">
          <div className="card p-4">
            <div className="text-xs text-slate-500">{tr("Total Inquiries")}</div>
            <div className="text-2xl font-bold text-slate-900 dark:text-white mt-1">{totalCount}</div>
          </div>
          <div className="card p-4">
            <div className="text-xs text-slate-500">{tr("Unread")}</div>
            <div className="text-2xl font-bold text-amber-600 mt-1">{unreadCount}</div>
          </div>
          <div className="card p-4">
            <div className="text-xs text-slate-500">{tr("Replied")}</div>
            <div className="text-2xl font-bold text-emerald-600 mt-1">{repliedCount}</div>
          </div>
          <div className="card p-4">
            <div className="text-xs text-slate-500">{tr("Converted to Lead")}</div>
            <div className="text-2xl font-bold text-primary mt-1">{convertedCount}</div>
          </div>
        </div>

        {/* Filters */}
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex flex-wrap items-center gap-2">
            {[
              { id: "", label: tr("All") },
              { id: "unread", label: tr("Unread") },
              { id: "read", label: tr("Read") },
              { id: "replied", label: tr("Replied") },
              { id: "archived", label: tr("Archived") },
            ].map((st) => (
              <button
                key={st.id || "all"}
                type="button"
                onClick={() => { setStatusFilter(st.id); setPage(1); }}
                className={`px-3 py-1.5 rounded-lg text-xs font-semibold border transition ${
                  statusFilter === st.id
                    ? "bg-primary text-white border-transparent"
                    : "bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-slate-800 hover:bg-slate-50"
                }`}
              >
                {st.label}
              </button>
            ))}
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <input
              className="input w-48"
              placeholder={tr("Search contact messages...")}
              value={search}
              onChange={(e) => { setSearch(e.target.value); setPage(1); }}
            />
            <input type="date" className="input w-36" value={fromDate} onChange={(e) => { setFromDate(e.target.value); setPage(1); }} title={tr("From")} />
            <input type="date" className="input w-36" value={toDate} onChange={(e) => { setToDate(e.target.value); setPage(1); }} title={tr("To")} />
            <ExportExcelButton endpoint="/api/contact-messages/export" params={buildFilterParams} />
            <button type="button" onClick={load} className="btn-secondary text-xs" disabled={loading}>
              <RefreshCw className={`w-3.5 h-3.5 ${loading ? "animate-spin" : ""}`} />
            </button>
          </div>
        </div>

        {/* Messages Table */}
        <div className="card overflow-x-auto">
          <table className="w-full text-sm text-left">
            <thead className="bg-slate-50 dark:bg-slate-800/60 text-xs uppercase text-slate-500 border-b border-slate-200 dark:border-slate-800">
              <tr>
                <th className="px-4 py-3">{tr("Sender")}</th>
                <th className="px-4 py-3">{tr("Requested Service")}</th>
                <th className="px-4 py-3">{tr("Message")}</th>
                <th className="px-4 py-3">{tr("Status")}</th>
                <th className="px-4 py-3">{tr("Date")}</th>
                <th className="px-4 py-3 text-right">{tr("Actions")}</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100 dark:divide-slate-800">
              {messages.map((m) => (
                <tr
                  key={m.id}
                  onClick={() => openDetail(m)}
                  className={`cursor-pointer hover:bg-slate-50 dark:hover:bg-slate-800/40 ${
                    m.status === "unread" ? "bg-amber-50/40 dark:bg-amber-950/10" : ""
                  }`}
                >
                  <td className="px-4 py-3">
                    <div className="font-semibold text-slate-900 dark:text-white flex items-center gap-1.5">
                      {m.status === "unread" && <span className="w-2 h-2 rounded-full bg-amber-500 shrink-0" />}
                      {m.name}
                    </div>
                    <div className="text-xs text-slate-500">{m.email || "-"}</div>
                    <div className="text-xs text-slate-400">{m.phone || "-"}</div>
                  </td>
                  <td className="px-4 py-3 text-xs">
                    <div className="font-medium text-slate-800 dark:text-slate-200">{m.service || "-"}</div>
                    {m.location && (
                      <div className="text-slate-400 flex items-center gap-1 mt-0.5">
                        <MapPin className="w-3 h-3" /> {m.location}
                      </div>
                    )}
                    {m.budget && m.budget !== "0" && (
                      <div className="text-emerald-600 font-medium mt-0.5">{tr("Budget")}: {m.budget}</div>
                    )}
                  </td>
                  <td className="px-4 py-3 text-xs text-slate-600 dark:text-slate-300 max-w-xs">
                    <div className="line-clamp-2">{m.message || tr("No additional notes")}</div>
                    {m.lead_id && (
                      <span className="inline-flex items-center gap-1 mt-1 text-[11px] font-medium text-emerald-700 dark:text-emerald-400">
                        <CheckCircle2 className="w-3 h-3" /> {tr("Lead")} #{m.lead_id}
                      </span>
                    )}
                  </td>
                  <td className="px-4 py-3">
                    <Badge variant={STATUS_BADGE[m.status] || "info"}>{tr(m.status)}</Badge>
                  </td>
                  <td className="px-4 py-3 text-xs text-slate-500 whitespace-nowrap">
                    {formatDateTimeStr(m.created)}
                  </td>
                  <td className="px-4 py-3 text-right space-x-2" onClick={(e) => e.stopPropagation()}>
                    <button
                      type="button"
                      onClick={() => openDetail(m)}
                      className="text-sky-600 hover:underline"
                      title={tr("View")}
                    >
                      <Eye className="w-4 h-4 inline" />
                    </button>
                    {canDelete && (
                      <button
                        type="button"
                        onClick={() => deleteMsg(m.id)}
                        className="text-rose-600 hover:underline"
                        title={tr("Delete")}
                      >
                        <Trash2 className="w-4 h-4 inline" />
                      </button>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          {messages.length === 0 && (
            <div className="p-10 text-center text-sm text-slate-400 flex flex-col items-center gap-2">
              <Inbox className="w-8 h-8 opacity-50" />
              <span>{tr("No contact messages found.")}</span>
            </div>
          )}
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

      {/* Inquiry Detail & Management Modal */}
      <Modal
        open={Boolean(selected)}
        onClose={() => setSelected(null)}
        title={selected ? `${tr("Inquiry Details")} #${selected.id}` : tr("Inquiry Details")}
        maxWidth="max-w-2xl"
      >
        {selected && (
          <div className="space-y-4 text-sm">
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3 p-4 rounded-xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200 dark:border-slate-700">
              <div>
                <div className="text-[11px] uppercase text-slate-400">{tr("Sender")}</div>
                <div className="font-bold text-slate-900 dark:text-white">{selected.name}</div>
                <div className="text-xs text-slate-500 mt-1 flex items-center gap-1.5">
                  <Mail className="w-3.5 h-3.5" /> {selected.email || "-"}
                </div>
                <div className="text-xs text-slate-500 mt-0.5 flex items-center gap-1.5">
                  <Phone className="w-3.5 h-3.5" /> {selected.phone || "-"}
                </div>
              </div>
              <div>
                <div className="text-[11px] uppercase text-slate-400">{tr("Requested Service")}</div>
                <div className="font-semibold text-slate-900 dark:text-white">{selected.service || "-"}</div>
                <div className="text-xs text-slate-500 mt-1 flex items-center gap-1.5">
                  <MapPin className="w-3.5 h-3.5" /> {selected.location || "-"}
                </div>
                <div className="text-xs text-emerald-600 font-medium mt-0.5">
                  {tr("Target Budget")}: {selected.budget && selected.budget !== "0" ? selected.budget : "-"}
                </div>
              </div>
              {selected.scopes?.length > 0 && (
                <div className="sm:col-span-2 pt-2 border-t border-slate-200 dark:border-slate-700 flex flex-wrap gap-1.5">
                  {selected.scopes.map((sc) => (
                    <span
                      key={sc}
                      className="px-2 py-0.5 text-[11px] rounded-full bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-300"
                    >
                      {sc}
                    </span>
                  ))}
                </div>
              )}
            </div>

            <div>
              <div className="label">{tr("Message")}</div>
              <div className="p-3.5 rounded-xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-700 text-slate-700 dark:text-slate-200 whitespace-pre-wrap text-sm min-h-[72px]">
                {selected.message || tr("No additional notes")}
              </div>
            </div>

            {canEdit && (
              <form onSubmit={saveUpdate} className="space-y-3 pt-2 border-t border-slate-200 dark:border-slate-800">
                <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                  <div>
                    <label className="label">{tr("Status")}</label>
                    <select className="input" value={editStatus} onChange={(e) => setEditStatus(e.target.value)}>
                      <option value="unread">{tr("Unread")}</option>
                      <option value="read">{tr("Read")}</option>
                      <option value="replied">{tr("Replied")}</option>
                      <option value="archived">{tr("Archived")}</option>
                    </select>
                  </div>
                  <div className="flex items-end gap-2">
                    {selected.email && (
                      <a
                        href={`mailto:${selected.email}?subject=${encodeURIComponent(`Re: ${selected.service || "Project Inquiry"}`)}`}
                        onClick={() => setEditStatus("replied")}
                        className="btn-secondary text-xs w-full justify-center"
                      >
                        <Mail className="w-3.5 h-3.5" /> {tr("Reply via Email")}
                      </a>
                    )}
                  </div>
                </div>
                <div>
                  <label className="label">{tr("Internal Note")}</label>
                  <textarea
                    rows={2}
                    className="input"
                    placeholder={tr("Follow-up remarks, site survey schedule, or estimator assignment...")}
                    value={editNote}
                    onChange={(e) => setEditNote(e.target.value)}
                  />
                </div>

                <div className="flex flex-wrap items-center justify-between gap-2 pt-2">
                  <div className="flex items-center gap-2">
                    {selected.lead_id ? (
                      <Link href="/portal/leads" className="btn-secondary text-xs text-emerald-700">
                        <ExternalLink className="w-3.5 h-3.5" /> {tr("Converted to Lead")} #{selected.lead_id}
                      </Link>
                    ) : (
                      <>
                        {team.length > 0 && (
                          <select
                            className="input text-xs w-40"
                            value={assignTo}
                            onChange={(e) => setAssignTo(Number(e.target.value))}
                          >
                            <option value={0}>{tr("Assign to Me")}</option>
                            {team.map((u) => (
                              <option key={u.id} value={u.id}>
                                {u.full_name}
                              </option>
                            ))}
                          </select>
                        )}
                        <button
                          type="button"
                          onClick={convertToLead}
                          disabled={saving}
                          className="btn-secondary text-xs"
                        >
                          <UserPlus className="w-3.5 h-3.5" /> {tr("Convert to Lead")}
                        </button>
                      </>
                    )}
                  </div>
                  <button type="submit" disabled={saving} className="btn-primary text-xs">
                    {saving ? tr("Saving...") : tr("Save Changes")}
                  </button>
                </div>
              </form>
            )}
          </div>
        )}
      </Modal>
    </AppShell>
  );
}
