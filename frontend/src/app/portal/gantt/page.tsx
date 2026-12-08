"use client";

import React, { Suspense, useEffect, useState, useCallback } from "react";
import { useSearchParams } from "next/navigation";
import { AppShell } from "@/components/AppShell";
import { useAuth } from "@/context/AuthContext";
import { apiFetch } from "@/lib/api";
import { Modal } from "@/components/UI";

interface GanttItem {
  id: string;
  raw_id: number;
  name: string;
  start: string;
  end: string;
  progress: number;
  is_project: boolean;
  dependencies: string;
}

function GanttContent() {
  const params = useSearchParams();
  const { isAdmin, hasPermission, tr } = useAuth();
  const canView = isAdmin || hasPermission("gantt_view");
  const canViewProjects = isAdmin || hasPermission("project_view");
  const [items, setItems] = useState<GanttItem[]>([]);
  const [projectFilter, setProjectFilter] = useState(params.get("project_id") || "");
  const [statusFilter, setStatusFilter] = useState("");
  const [projects, setProjects] = useState<{ id: number; title: string }[]>([]);
  const [statuses, setStatuses] = useState<{ id: number; title: string }[]>([]);
  const [editItem, setEditItem] = useState<GanttItem | null>(null);
  const [startInput, setStartInput] = useState("");
  const [endInput, setEndInput] = useState("");

  const load = useCallback(async () => {
    if (!canView) return;
    const qs = new URLSearchParams();
    if (projectFilter) qs.set("project_id", projectFilter);
    if (statusFilter) qs.set("status", statusFilter);

    const [gRes, pRes, sRes] = await Promise.all([
      apiFetch<GanttItem[]>(`/api/gantt?${qs.toString()}`),
      canViewProjects ? apiFetch<{ id: number; title: string }[]>("/api/projects?all=1").catch(() => ({ data: [] })) : Promise.resolve({ data: [] }),
      apiFetch<{ id: number; title: string }[]>("/api/projects/statuses").catch(() => ({ data: [] })),
    ]);
    setItems(gRes.data || []);
    setProjects(pRes.data || []);
    setStatuses(sRes.data || []);
  }, [canView, canViewProjects, projectFilter, statusFilter]);

  useEffect(() => {
    load();
  }, [load]);

  const canEdit = isAdmin || hasPermission("gantt_edit");

  const minTime = items.length ? Math.min(...items.map((i) => new Date(i.start).getTime())) : Date.now();
  const maxTime = items.length ? Math.max(...items.map((i) => new Date(i.end).getTime())) : Date.now() + 86400000;
  const totalSpan = Math.max(maxTime - minTime, 86400000);

  const openEdit = (item: GanttItem) => {
    if (!canEdit) return;
    setEditItem(item);
    setStartInput(item.start);
    setEndInput(item.end);
  };

  const saveEdit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!editItem) return;
    await apiFetch("/api/gantt", {
      method: "PUT",
      body: JSON.stringify({
        update_id: editItem.id,
        is_project: editItem.is_project,
        starting_date: startInput,
        ending_date: endInput,
      }),
    });
    setEditItem(null);
    await load();
  };

  return (
    <AppShell title="Gantt Chart" permission="gantt_view">
      <div className="space-y-5">
        <div className="flex flex-wrap gap-3">
          <select className="input w-52" value={projectFilter} onChange={(e) => setProjectFilter(e.target.value)}>
            <option value="">{tr("All Projects")}</option>
            {projects.map((p) => (
              <option key={p.id} value={p.id}>{p.title}</option>
            ))}
          </select>
          <select className="input w-44" value={statusFilter} onChange={(e) => setStatusFilter(e.target.value)}>
            <option value="">{tr("All Statuses")}</option>
            {statuses.map((s) => (
              <option key={s.id} value={s.id}>{tr(s.title)}</option>
            ))}
          </select>
        </div>

        <div className="card p-5 overflow-x-auto">
          {items.length === 0 ? (
            <div className="py-12 text-center text-sm text-slate-400">{tr("No timeline items found.")}</div>
          ) : (
            <div className="min-w-[700px] space-y-2.5">
              <div className="grid grid-cols-12 text-xs font-semibold text-slate-500 pb-2 border-b border-slate-200">
                <div className="col-span-4">{tr("Project / Task")}</div>
                <div className="col-span-2">{tr("Dates")}</div>
                <div className="col-span-6">{tr("Timeline")} ({new Date(minTime).toISOString().slice(0, 10)} → {new Date(maxTime).toISOString().slice(0, 10)})</div>
              </div>
              {items.map((item) => {
                const st = new Date(item.start).getTime();
                const en = new Date(item.end).getTime();
                const rawLeft = Math.max(0, ((st - minTime) / totalSpan) * 100);
                const widthPct = Math.max(9, ((en - st) / totalSpan) * 100);
                const leftPct = Math.min(rawLeft, 100 - widthPct);
                return (
                  <div key={item.id} className="grid grid-cols-12 items-center gap-2 py-1.5 hover:bg-slate-50 rounded">
                    <div className={`col-span-4 truncate text-xs ${item.is_project ? "font-bold text-slate-900" : "pl-4 text-slate-600"}`}>
                      {item.name}
                    </div>
                    <div className="col-span-2 text-[11px] text-slate-500">
                      {item.start} → {item.end}
                    </div>
                    <div className="col-span-6 relative h-6 bg-slate-100 rounded-full overflow-hidden">
                      <button
                        type="button"
                        onClick={() => openEdit(item)}
                        title={`${item.name} (${item.start} to ${item.end})${canEdit ? " - click to edit" : ""}`}
                        className="absolute top-1 bottom-1 rounded-full text-[10px] text-white font-medium px-1.5 flex items-center justify-center whitespace-nowrap transition hover:opacity-90"
                        style={{
                          left: `${leftPct}%`,
                          width: `${Math.min(widthPct, 100 - leftPct)}%`,
                          backgroundColor: item.is_project ? "var(--theme-color)" : "#0284c7",
                        }}
                      >
                        {item.progress}%
                      </button>
                    </div>
                  </div>
                );
              })}
            </div>
          )}
        </div>
      </div>

      <Modal open={Boolean(editItem)} onClose={() => setEditItem(null)} title={`${tr("Update Dates")}: ${editItem?.name || ""}`}>
        <form onSubmit={saveEdit} className="space-y-4">
          <div className="grid grid-cols-2 gap-3">
            <div>
              <label className="label">{tr("Starting Date")}</label>
              <input type="date" className="input" required value={startInput} onChange={(e) => setStartInput(e.target.value)} />
            </div>
            <div>
              <label className="label">{tr("Ending / Due Date")}</label>
              <input type="date" className="input" required value={endInput} onChange={(e) => setEndInput(e.target.value)} />
            </div>
          </div>
          <div className="flex justify-end gap-2">
            <button type="button" onClick={() => setEditItem(null)} className="btn-secondary">{tr("Cancel")}</button>
            <button type="submit" className="btn-primary">{tr("Save Dates")}</button>
          </div>
        </form>
      </Modal>
    </AppShell>
  );
}

export default function GanttPage() {
  return (
    <Suspense fallback={<div className="p-8 text-center">...</div>}>
      <GanttContent />
    </Suspense>
  );
}
