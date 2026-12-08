"use client";

import React, { useEffect, useState, useCallback } from "react";
import { AppShell } from "@/components/AppShell";
import { useAuth } from "@/context/AuthContext";
import { useToast } from "@/context/ToastContext";
import { apiFetch, DEFAULT_PAGE_SIZE, formatDateTimeStr, type PaginationMeta } from "@/lib/api";
import { Modal, Pagination, ExportExcelButton } from "@/components/UI";
import { Send, Trash2 } from "lucide-react";

interface BroadcastRow {
  id: number;
  from_user: string;
  to_whom: string[];
  subject: string;
  msg: string;
  created: string;
}

export default function BroadcastPage() {
  const { isAdmin, tr } = useAuth();
  const toast = useToast();
  const [rows, setRows] = useState<BroadcastRow[]>([]);
  const [search, setSearch] = useState("");
  const [fromDate, setFromDate] = useState("");
  const [toDate, setToDate] = useState("");
  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(DEFAULT_PAGE_SIZE);
  const [pagination, setPagination] = useState<PaginationMeta | null>(null);
  const [modalOpen, setModalOpen] = useState(false);
  const [targets, setTargets] = useState<string[]>(["all"]);
  const [customEmails, setCustomEmails] = useState("");
  const [subject, setSubject] = useState("");
  const [message, setMessage] = useState("");

  const buildFilterParams = useCallback(() => {
    const qs = new URLSearchParams();
    if (search) qs.set("search", search);
    if (fromDate) qs.set("from", fromDate);
    if (toDate) qs.set("to", toDate);
    return qs;
  }, [search, fromDate, toDate]);

  const load = useCallback(async () => {
    if (!isAdmin) return;
    const qs = buildFilterParams();
    qs.set("page", String(page));
    qs.set("per_page", String(perPage));
    const res = await apiFetch<BroadcastRow[]>(`/api/broadcast?${qs.toString()}`);
    setRows(res.data || []);
    setPagination(res.pagination || null);
  }, [isAdmin, buildFilterParams, page, perPage]);

  useEffect(() => {
    load();
  }, [load]);

  const toggleTarget = (t: string) => {
    setTargets((prev) => (prev.includes(t) ? prev.filter((x) => x !== t) : [...prev, t]));
  };

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      const extra = customEmails
        .split(",")
        .map((s) => s.trim())
        .filter(Boolean);
      const res = await apiFetch<{ recipients_count: number }>("/api/broadcast", {
        method: "POST",
        body: JSON.stringify({ to_user: [...targets, ...extra], subject, message }),
      });
      toast.success(`${tr("Broadcast sent")} (${res.data?.recipients_count ?? 0}).`);
      setModalOpen(false);
      setSubject("");
      setMessage("");
      await load();
    } catch (e: unknown) {
      toast.error(e instanceof Error ? e.message : tr("Failed to send broadcast"));
    }
  };

  const del = async (id: number) => {
    if (!confirm(tr("Delete broadcast record?"))) return;
    try {
      await apiFetch(`/api/broadcast/${id}`, { method: "DELETE" });
      toast.success(tr("Broadcast record deleted."));
      await load();
    } catch (e: unknown) {
      toast.error(e instanceof Error ? e.message : tr("Failed to delete"));
    }
  };

  return (
    <AppShell title="Broadcast Mail" adminOnly>
      <div className="space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex flex-wrap items-center gap-2">
            <input
              className="input w-52"
              placeholder={tr("Search broadcasts...")}
              value={search}
              onChange={(e) => { setSearch(e.target.value); setPage(1); }}
            />
            <input type="date" className="input w-36" value={fromDate} onChange={(e) => { setFromDate(e.target.value); setPage(1); }} title={tr("From")} />
            <input type="date" className="input w-36" value={toDate} onChange={(e) => { setToDate(e.target.value); setPage(1); }} title={tr("To")} />
          </div>
          <div className="flex items-center gap-2 shrink-0">
            <ExportExcelButton endpoint="/api/broadcast/export" params={buildFilterParams} />
            <button onClick={() => setModalOpen(true)} className="btn-primary">
              <Send className="w-4 h-4" /> {tr("New Broadcast")}
            </button>
          </div>
        </div>

        <div className="card overflow-x-auto">
          <table className="w-full text-sm text-left">
            <thead className="bg-slate-50 text-xs uppercase text-slate-500 border-b border-slate-200">
              <tr>
                <th className="px-4 py-3">{tr("Subject")}</th>
                <th className="px-4 py-3">{tr("Recipients")}</th>
                <th className="px-4 py-3">{tr("Sent By")}</th>
                <th className="px-4 py-3">{tr("Date")}</th>
                <th className="px-4 py-3 text-right">{tr("Actions")}</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {rows.map((r) => (
                <tr key={r.id} className="hover:bg-slate-50">
                  <td className="px-4 py-3 font-medium">{r.subject}</td>
                  <td className="px-4 py-3 text-xs">{r.to_whom?.join(", ")}</td>
                  <td className="px-4 py-3 text-xs">{r.from_user}</td>
                  <td className="px-4 py-3 text-xs">{formatDateTimeStr(r.created)}</td>
                  <td className="px-4 py-3 text-right">
                    <button onClick={() => del(r.id)} className="text-rose-600"><Trash2 className="w-4 h-4 inline" /></button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          {rows.length === 0 && <div className="p-8 text-center text-sm text-slate-400">{tr("No broadcasts sent yet.")}</div>}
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

      <Modal open={modalOpen} onClose={() => setModalOpen(false)} title={tr("Send Broadcast Mail")}>
        <form onSubmit={submit} className="space-y-4">
          <div>
            <label className="label">{tr("Recipient Groups")}</label>
            <div className="flex flex-wrap gap-3 text-xs">
              {[
                { grp: "all", label: "All" },
                { grp: "admins", label: "Admins" },
                { grp: "team_members", label: "Team Members" },
                { grp: "clients", label: "Clients" },
              ].map((item) => (
                <label key={item.grp} className="flex items-center gap-1.5">
                  <input type="checkbox" checked={targets.includes(item.grp)} onChange={() => toggleTarget(item.grp)} />
                  {tr(item.label)}
                </label>
              ))}
            </div>
          </div>
          <div>
            <label className="label">{tr("Additional Emails (comma separated)")}</label>
            <input className="input" placeholder="a@example.com, b@example.com" value={customEmails} onChange={(e) => setCustomEmails(e.target.value)} />
          </div>
          <div>
            <label className="label">{tr("Subject")}</label>
            <input className="input" required value={subject} onChange={(e) => setSubject(e.target.value)} />
          </div>
          <div>
            <label className="label">{tr("Message")}</label>
            <textarea className="input" rows={4} required value={message} onChange={(e) => setMessage(e.target.value)} />
          </div>
          <div className="flex justify-end gap-2">
            <button type="button" onClick={() => setModalOpen(false)} className="btn-secondary">{tr("Cancel")}</button>
            <button type="submit" className="btn-primary">{tr("Send Broadcast")}</button>
          </div>
        </form>
      </Modal>
    </AppShell>
  );
}
