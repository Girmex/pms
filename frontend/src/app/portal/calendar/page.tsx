"use client";

import React, { Suspense, useEffect, useState, useCallback } from "react";
import { useSearchParams } from "next/navigation";
import { AppShell } from "@/components/AppShell";
import { useAuth } from "@/context/AuthContext";
import { apiFetch } from "@/lib/api";
import { ChevronLeft, ChevronRight } from "lucide-react";

interface CalEvent {
  id: number;
  is_project: boolean;
  title: string;
  start: string;
  end: string;
  class: string;
}

function CalendarContent() {
  const params = useSearchParams();
  const { isAdmin, hasPermission, currentLang, tr } = useAuth();
  const canView = isAdmin || hasPermission("calendar_view");
  const canViewProjects = isAdmin || hasPermission("project_view");
  const [events, setEvents] = useState<CalEvent[]>([]);
  const [projectFilter, setProjectFilter] = useState(params.get("project_id") || "");
  const [projects, setProjects] = useState<{ id: number; title: string }[]>([]);
  const [curDate, setCurDate] = useState(() => new Date());

  const load = useCallback(async () => {
    if (!canView) return;
    const qs = projectFilter ? `?project_id=${projectFilter}` : "";
    const [cRes, pRes] = await Promise.all([
      apiFetch<CalEvent[]>(`/api/calendar${qs}`),
      canViewProjects ? apiFetch<{ id: number; title: string }[]>("/api/projects?all=1").catch(() => ({ data: [] })) : Promise.resolve({ data: [] }),
    ]);
    setEvents(cRes.data || []);
    setProjects(pRes.data || []);
  }, [canView, canViewProjects, projectFilter]);

  useEffect(() => {
    load();
  }, [load]);

  const year = curDate.getFullYear();
  const month = curDate.getMonth();
  const firstDay = new Date(year, month, 1).getDay();
  const daysInMonth = new Date(year, month + 1, 0).getDate();

  const cells: (number | null)[] = [];
  for (let i = 0; i < firstDay; i++) cells.push(null);
  for (let d = 1; d <= daysInMonth; d++) cells.push(d);

  const isAm = currentLang.toLowerCase().includes("am");
  const monthLabel = curDate.toLocaleString(isAm ? "am-ET" : "en-US", { month: "long", year: "numeric" });

  return (
    <AppShell title="Calendar" permission="calendar_view">
      <div className="space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <select className="input w-56" value={projectFilter} onChange={(e) => setProjectFilter(e.target.value)}>
            <option value="">{tr("All Projects")}</option>
            {projects.map((p) => (
              <option key={p.id} value={p.id}>{p.title}</option>
            ))}
          </select>

          <div className="flex items-center gap-2">
            <button onClick={() => setCurDate(new Date(year, month - 1, 1))} className="btn-secondary p-2">
              <ChevronLeft className="w-4 h-4" />
            </button>
            <span className="font-semibold text-sm min-w-[140px] text-center">{monthLabel}</span>
            <button onClick={() => setCurDate(new Date(year, month + 1, 1))} className="btn-secondary p-2">
              <ChevronRight className="w-4 h-4" />
            </button>
          </div>
        </div>

        <div className="card p-4 overflow-x-auto">
          <div className="grid grid-cols-7 gap-2 min-w-[700px]">
            {["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"].map((d) => (
              <div key={d} className="text-center text-xs font-bold uppercase text-slate-500 py-2">
                {tr(d)}
              </div>
            ))}
            {cells.map((day, idx) => {
              if (!day) return <div key={idx} className="h-24 bg-slate-50/50 dark:bg-slate-900/50 rounded-lg border border-slate-100 dark:border-slate-800/60" />;
              const dateStr = `${year}-${String(month + 1).padStart(2, "0")}-${String(day).padStart(2, "0")}`;
              const dayEvents = events.filter((ev) => dateStr >= ev.start && dateStr <= ev.end);
              return (
                <div key={idx} className="h-24 border border-slate-200 rounded-lg p-1.5 overflow-y-auto bg-white">
                  <div className="text-xs font-semibold text-slate-700 mb-1">{day}</div>
                  <div className="space-y-1">
                    {dayEvents.map((ev, eIdx) => (
                      <div
                        key={`${ev.is_project ? "p" : "t"}-${ev.id}-${eIdx}`}
                        className="text-[10px] px-1.5 py-0.5 rounded truncate text-white font-medium"
                        style={{ backgroundColor: ev.is_project ? "var(--theme-color)" : "#0284c7" }}
                        title={`${ev.title} (${ev.start} - ${ev.end})`}
                      >
                        {ev.is_project ? "📁 " : "✓ "}
                        {ev.title}
                      </div>
                    ))}
                  </div>
                </div>
              );
            })}
          </div>
        </div>
      </div>
    </AppShell>
  );
}

export default function CalendarPage() {
  return (
    <Suspense fallback={<div className="p-8 text-center">...</div>}>
      <CalendarContent />
    </Suspense>
  );
}
