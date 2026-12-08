"use client";

import React, { useEffect, useState, useCallback } from "react";
import { AppShell } from "@/components/AppShell";
import { useAuth } from "@/context/AuthContext";
import { apiFetch, DEFAULT_PAGE_SIZE, formatDateTimeStr, type PaginationMeta } from "@/lib/api";
import { Badge, Pagination } from "@/components/UI";
import { CheckCheck, Trash2 } from "lucide-react";

interface Notif {
  id: number;
  notification: string;
  type: string;
  type_id: number;
  from_name: string;
  is_read: number;
  created: string;
}

export default function NotificationsPage() {
  const { tr } = useAuth();
  const [items, setItems] = useState<Notif[]>([]);
  const [readFilter, setReadFilter] = useState("");
  const [search, setSearch] = useState("");
  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(DEFAULT_PAGE_SIZE);
  const [pagination, setPagination] = useState<PaginationMeta | null>(null);

  const load = useCallback(async () => {
    const qs = new URLSearchParams();
    if (readFilter) qs.set("is_read", readFilter);
    if (search) qs.set("search", search);
    qs.set("page", String(page));
    qs.set("per_page", String(perPage));
    const res = await apiFetch<Notif[]>(`/api/notifications?${qs.toString()}`);
    setItems(res.data || []);
    setPagination(res.pagination || null);
  }, [readFilter, search, page, perPage]);

  useEffect(() => {
    load();
  }, [load]);

  const markAllRead = async () => {
    await apiFetch("/api/notifications/read-all", { method: "POST" });
    await load();
  };

  const del = async (id: number) => {
    await apiFetch(`/api/notifications/${id}`, { method: "DELETE" });
    await load();
  };

  return (
    <AppShell title="Notifications">
      <div className="max-w-4xl space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex flex-wrap items-center gap-2">
            <input
              className="input w-56"
              placeholder={tr("Search notifications...")}
              value={search}
              onChange={(e) => { setSearch(e.target.value); setPage(1); }}
            />
            <select className="input w-36" value={readFilter} onChange={(e) => { setReadFilter(e.target.value); setPage(1); }}>
              <option value="">{tr("All Statuses")}</option>
              <option value="0">{tr("Unread Only")}</option>
              <option value="1">{tr("Read Only")}</option>
            </select>
          </div>
          <button onClick={markAllRead} className="btn-secondary text-xs">
            <CheckCheck className="w-4 h-4" /> {tr("Mark All Read")}
          </button>
        </div>
        <div className="card divide-y divide-slate-100">
          {items.map((n) => (
            <div key={n.id} className="p-4 flex items-center justify-between gap-4">
              <div>
                <div className="flex items-center gap-2">
                  <span className="font-semibold text-sm text-slate-900">{n.from_name}</span>
                  <Badge variant={n.is_read === 1 ? "secondary" : "primary"}>{n.type}</Badge>
                </div>
                <div className="text-sm text-slate-700 mt-0.5">{n.notification}</div>
                <div className="text-xs text-slate-400 mt-0.5">{formatDateTimeStr(n.created)}</div>
              </div>
              <button onClick={() => del(n.id)} className="text-rose-600">
                <Trash2 className="w-4 h-4" />
              </button>
            </div>
          ))}
          {items.length === 0 && <div className="p-8 text-center text-sm text-slate-400">{tr("No notifications.")}</div>}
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
    </AppShell>
  );
}
