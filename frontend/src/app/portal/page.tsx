"use client";

import React, { useEffect, useState, useCallback } from "react";
import Link from "next/link";
import { AppShell } from "@/components/AppShell";
import { useAuth } from "@/context/AuthContext";
import { apiFetch, formatCurrency, formatDateTimeStr } from "@/lib/api";
import { Badge } from "@/components/UI";
import {
  FolderKanban,
  CheckSquare,
  FileText,
  FileSpreadsheet,
  Receipt,
  Users,
  UserPlus,
  Fingerprint,
  CalendarOff,
  TrendingUp,
  AlertTriangle,
  Clock,
  ArrowUpRight,
} from "lucide-react";

interface StatusStat {
  id: number;
  title: string;
  class: string;
  count: number;
}

interface DashboardProjectRow {
  id: number;
  title: string;
  client_name: string;
  status_title: string;
  status_class: string;
  completed_tasks: number;
  total_tasks: number;
  progress_pct: number;
  budget: number;
  days_left: number;
  days_status: string;
  ending_date: string;
}

interface DashboardTaskRow {
  id: number;
  project_id: number;
  project_title: string;
  title: string;
  due_date: string;
  priority_title: string;
  priority_class: string;
  status_title: string;
  status_class: string;
  days_left: number;
  days_status: string;
}

interface DashboardData {
  projects: { pending: number; completed: number; total: number; overdue?: number };
  tasks: { pending: number; completed: number; total: number; overdue?: number };
  project_status_stats: StatusStat[];
  task_status_stats: StatusStat[];
  task_priority_stats?: StatusStat[];
  invoices?: { due: number; paid: number; total: number; balance_due?: number; retention_held?: number };
  invoice_breakdown?: {
    due: number;
    paid: number;
    total: number;
    balance_due: number;
    retention_held: number;
    paid_count: number;
    due_count: number;
    overdue_count: number;
    partial_count: number;
    total_count: number;
  };
  estimates?: {
    total_count: number;
    draft_count: number;
    sent_count: number;
    accepted_count: number;
    rejected_count: number;
    quoted_total: number;
    internal_cost: number;
    estimated_profit: number;
  };
  expenses?: {
    total_amount: number;
    approved_amount: number;
    pending_amount: number;
    rejected_amount: number;
    pending_count: number;
    approved_count: number;
    total_count: number;
  };
  expense_by_category?: { category: string; amount: number; count: number }[];
  leads?: {
    total: number;
    new_count: number;
    qualified_count: number;
    discussion_count: number;
    won_count: number;
    lost_count: number;
  };
  leaves?: {
    pending_count: number;
    approved_count: number;
    rejected_count: number;
    total_count: number;
  };
  people?: { team_count: number; clients_count: number };
  project_budget_total?: number;
  monthly_cashflow?: { month: string; income: number; expenses: number; profit: number }[];
  recent_projects?: DashboardProjectRow[];
  upcoming_tasks?: DashboardTaskRow[];
  attendance_running?: { id: number; check_in: string } | null;
}

const COLOR_MAP: Record<string, string> = {
  danger: "#e11d48",
  info: "#0284c7",
  warning: "#d97706",
  success: "#059669",
  primary: "#2563eb",
  secondary: "#64748b",
};

const PALETTE = ["#059669", "#0284c7", "#d97706", "#e11d48", "#7c3aed", "#0d9488"];

interface DonutSegment {
  label: string;
  value: number;
  color: string;
}

function DonutChart({
  segments,
  centerValue,
  centerLabel,
  formatVal,
}: {
  segments: DonutSegment[];
  centerValue: string;
  centerLabel: string;
  formatVal?: (v: number) => string;
}) {
  const total = segments.reduce((acc, s) => acc + Math.max(0, s.value), 0);
  const r = 44;
  const c = 2 * Math.PI * r;
  let offset = 0;

  return (
    <div className="flex flex-col xl:flex-row items-center gap-4">
      <div className="relative w-28 h-28 shrink-0 flex items-center justify-center">
        <svg viewBox="0 0 112 112" className="w-full h-full -rotate-90">
          <circle cx="56" cy="56" r={r} fill="none" stroke="currentColor" strokeWidth="14" className="text-slate-100 dark:text-slate-800" />
          {total > 0 &&
            segments.map((seg, i) => {
              const frac = Math.max(0, seg.value) / total;
              const dash = frac * c;
              const gap = c - dash;
              const el = (
                <circle
                  key={`${seg.label}-${i}`}
                  cx="56"
                  cy="56"
                  r={r}
                  fill="none"
                  stroke={seg.color}
                  strokeWidth="14"
                  strokeDasharray={`${dash} ${gap}`}
                  strokeDashoffset={-offset}
                />
              );
              offset += dash;
              return el;
            })}
        </svg>
        <div className="absolute inset-0 flex flex-col items-center justify-center text-center pointer-events-none px-2">
          <span className="text-base font-bold text-slate-900 dark:text-slate-100 leading-tight">{centerValue}</span>
          <span className="text-[10px] text-slate-400 leading-tight mt-0.5">{centerLabel}</span>
        </div>
      </div>
      <div className="flex-1 w-full space-y-2">
        {segments.map((seg, i) => {
          const pct = total > 0 ? Math.round((seg.value / total) * 100) : 0;
          return (
            <div key={`${seg.label}-${i}`} className="flex items-center justify-between text-xs gap-2">
              <div className="flex items-center gap-2 min-w-0">
                <span className="w-2.5 h-2.5 rounded-full shrink-0" style={{ backgroundColor: seg.color }} />
                <span className="text-slate-600 dark:text-slate-300 truncate">{seg.label}</span>
              </div>
              <div className="font-semibold text-slate-800 dark:text-slate-100 shrink-0 tabular-nums">
                {formatVal ? formatVal(seg.value) : seg.value} <span className="text-[10px] text-slate-400 font-normal">({pct}%)</span>
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );
}

function StatusBarChart({ items, tr }: { items: StatusStat[]; tr: (s: string) => string }) {
  const total = items.reduce((sum, i) => sum + i.count, 0);
  const max = Math.max(...items.map((i) => i.count), 1);
  if (items.length === 0) {
    return <div className="text-xs text-slate-400 py-4 text-center">{tr("No records found.")}</div>;
  }
  return (
    <div className="space-y-2.5">
      {items.map((item) => {
        const pct = Math.round((item.count / max) * 100);
        const share = total > 0 ? Math.round((item.count / total) * 100) : 0;
        return (
          <div key={item.id} className="space-y-1">
            <div className="flex justify-between text-xs font-medium text-slate-700 dark:text-slate-200">
              <span>{tr(item.title)}</span>
              <span className="tabular-nums">
                {item.count} <span className="text-[10px] text-slate-400">({share}%)</span>
              </span>
            </div>
            <div className="w-full h-2.5 bg-slate-100 dark:bg-slate-800 rounded-full overflow-hidden">
              <div
                className="h-full rounded-full transition-all duration-300"
                style={{
                  width: `${pct}%`,
                  backgroundColor: COLOR_MAP[item.class] || "var(--theme-color)",
                }}
              />
            </div>
          </div>
        );
      })}
    </div>
  );
}

export default function DashboardPage() {
  const { user, isAdmin, isClient, hasPermission, general, currentLang, t, tr } = useAuth();
  const canViewProjects = isAdmin || hasPermission("project_view");
  const canViewTasks = isAdmin || hasPermission("task_view");
  const canViewBudget = isAdmin || isClient || hasPermission("project_budget");
  const canViewEstimates = isAdmin || (!isClient && hasPermission("estimate_view"));
  const canViewExpenses = isAdmin || (!isClient && hasPermission("expense_view"));
  const canViewLeads = isAdmin || (!isClient && hasPermission("lead_view"));

  const [data, setData] = useState<DashboardData | null>(null);
  const [togglingAtt, setTogglingAtt] = useState(false);

  const load = useCallback(async () => {
    try {
      const res = await apiFetch<DashboardData>("/api/dashboard");
      setData(res.data);
    } catch {
      // handled by AppShell redirect
    }
  }, []);

  useEffect(() => {
    load();
  }, [load]);

  const toggleAttendance = async () => {
    setTogglingAtt(true);
    try {
      await apiFetch("/api/attendance/in-out", { method: "POST" });
      await load();
    } finally {
      setTogglingAtt(false);
    }
  };

  const sym = general.currency_symbol || "Br ";
  const isAm = currentLang.toLowerCase().includes("am");

  const formatMonth = (ym: string) => {
    const [y, m] = ym.split("-");
    const dt = new Date(Number(y), Math.max(0, Number(m) - 1), 1);
    return dt.toLocaleString(isAm ? "am-ET" : "en-US", { month: "short" });
  };

  const projTotal = data?.projects.total ?? 0;
  const projDone = data?.projects.completed ?? 0;
  const projPct = projTotal > 0 ? Math.round((projDone / projTotal) * 100) : 0;

  const taskTotal = data?.tasks.total ?? 0;
  const taskDone = data?.tasks.completed ?? 0;
  const taskPct = taskTotal > 0 ? Math.round((taskDone / taskTotal) * 100) : 0;

  const invBreakdown = data?.invoice_breakdown;
  const invPaid = invBreakdown?.paid ?? data?.invoices?.paid ?? 0;
  const invTotal = invBreakdown?.total ?? data?.invoices?.total ?? 0;
  const invCollectedPct = invTotal > 0 ? Math.round((invPaid / invTotal) * 100) : 0;

  const cashflow = data?.monthly_cashflow || [];
  const cashMax = Math.max(...cashflow.flatMap((c) => [c.income, c.expenses]), 1);
  const cash6Inc = cashflow.reduce((s, c) => s + c.income, 0);
  const cash6Exp = cashflow.reduce((s, c) => s + c.expenses, 0);
  const cash6Profit = cash6Inc - cash6Exp;

  const catExpenses = data?.expense_by_category || [];
  const catMax = Math.max(...catExpenses.map((c) => c.amount), 1);

  return (
    <AppShell title={t("dashboard", "Dashboard")}>
      <div className="space-y-6">
        {/* Welcome & Quick Attendance Strip for Team/Staff */}
        {!isClient && (
          <div className="card p-4 flex flex-wrap items-center justify-between gap-4">
            <div className="flex items-center gap-3">
              <div
                className="w-10 h-10 rounded-xl flex items-center justify-center text-white font-bold text-sm shrink-0"
                style={{ backgroundColor: "var(--theme-color)" }}
              >
                {(`${user?.first_name?.[0] || ""}${user?.last_name?.[0] || ""}`.toUpperCase() || "U")}
              </div>
              <div>
                <div className="text-sm font-bold text-slate-900 dark:text-slate-100">
                  {tr("Welcome back")}, {user?.first_name} {user?.last_name}
                </div>
                <div className="text-xs text-slate-500 flex flex-wrap items-center gap-2">
                  <span>{tr(user?.role || "Team Member")}</span>
                  {data?.attendance_running ? (
                    <span className="text-emerald-600 dark:text-emerald-400 font-medium">
                      · {tr("Checked in at")} {formatDateTimeStr(data.attendance_running.check_in)}
                    </span>
                  ) : (
                    <span>· {tr("You are currently checked out")}</span>
                  )}
                </div>
              </div>
            </div>
            <div className="flex flex-wrap items-center gap-2">
              {data?.people && (
                <div className="hidden sm:flex items-center gap-3 mr-2 text-xs text-slate-500">
                  <Link href="/portal/team" className="hover:text-primary font-medium">
                    {data.people.team_count} {tr("Team Members")}
                  </Link>
                  <span>·</span>
                  <Link href="/portal/clients" className="hover:text-primary font-medium">
                    {data.people.clients_count} {tr("Clients")}
                  </Link>
                  {data.leaves && data.leaves.pending_count > 0 && (
                    <>
                      <span>·</span>
                      <Link href="/portal/leaves" className="text-amber-600 dark:text-amber-400 font-semibold hover:underline">
                        {data.leaves.pending_count} {tr("Pending Leaves")}
                      </Link>
                    </>
                  )}
                </div>
              )}
              <button
                onClick={toggleAttendance}
                disabled={togglingAtt}
                className={data?.attendance_running ? "btn-danger text-xs py-1.5 px-3" : "btn-primary text-xs py-1.5 px-3"}
              >
                <Fingerprint className="w-3.5 h-3.5" />
                {data?.attendance_running ? tr("Check Out") : tr("Check In")}
              </button>
            </div>
          </div>
        )}

        {/* Row 1: Summary KPI Cards across all visible modules */}
        <div className="grid grid-cols-1 md:grid-cols-2 xl:grid-cols-3 gap-4">
          {canViewProjects && (
            <div className="card p-5 space-y-3">
              <div className="flex items-center justify-between">
                <div className="flex items-center gap-2 text-sm font-semibold text-slate-800 dark:text-slate-100">
                  <FolderKanban className="w-4 h-4 text-primary" />
                  <span>{t("project_statistics", "Project Statistics")}</span>
                </div>
                <Link href="/portal/projects" className="text-xs text-primary font-medium hover:underline inline-flex items-center gap-0.5">
                  {tr("View")} <ArrowUpRight className="w-3 h-3" />
                </Link>
              </div>
              <div className="grid grid-cols-4 gap-2 text-center">
                <div className="p-2 rounded-lg bg-slate-50 dark:bg-slate-800/70">
                  <div className="text-lg font-bold text-primary">{projTotal}</div>
                  <div className="text-[11px] text-slate-500">{tr("Total")}</div>
                </div>
                <div className="p-2 rounded-lg bg-sky-50 dark:bg-sky-950/40">
                  <div className="text-lg font-bold text-sky-600 dark:text-sky-400">{data?.projects.pending ?? 0}</div>
                  <div className="text-[11px] text-slate-500">{tr("Active")}</div>
                </div>
                <div className="p-2 rounded-lg bg-emerald-50 dark:bg-emerald-950/40">
                  <div className="text-lg font-bold text-emerald-600 dark:text-emerald-400">{projDone}</div>
                  <div className="text-[11px] text-slate-500">{tr("Done")}</div>
                </div>
                <div className="p-2 rounded-lg bg-rose-50 dark:bg-rose-950/40">
                  <div className="text-lg font-bold text-rose-600 dark:text-rose-400">{data?.projects.overdue ?? 0}</div>
                  <div className="text-[11px] text-slate-500">{tr("Overdue")}</div>
                </div>
              </div>
              <div className="space-y-1 pt-1">
                <div className="flex justify-between text-[11px] text-slate-500">
                  <span>{tr("Completion Rate")}</span>
                  <span className="font-semibold text-slate-700 dark:text-slate-200">{projPct}%</span>
                </div>
                <div className="w-full h-1.5 bg-slate-100 dark:bg-slate-800 rounded-full overflow-hidden">
                  <div className="h-full rounded-full bg-emerald-500" style={{ width: `${projPct}%` }} />
                </div>
                {canViewBudget && (data?.project_budget_total ?? 0) > 0 && (
                  <div className="text-[11px] text-slate-500 pt-1 flex justify-between">
                    <span>{tr("Contract Portfolio Value")}</span>
                    <span className="font-semibold text-slate-800 dark:text-slate-200">{formatCurrency(data?.project_budget_total ?? 0, sym)}</span>
                  </div>
                )}
              </div>
            </div>
          )}

          {canViewTasks && (
            <div className="card p-5 space-y-3">
              <div className="flex items-center justify-between">
                <div className="flex items-center gap-2 text-sm font-semibold text-slate-800 dark:text-slate-100">
                  <CheckSquare className="w-4 h-4 text-primary" />
                  <span>{t("tasks_statistics", "Tasks Statistics")}</span>
                </div>
                <Link href="/portal/tasks" className="text-xs text-primary font-medium hover:underline inline-flex items-center gap-0.5">
                  {tr("View")} <ArrowUpRight className="w-3 h-3" />
                </Link>
              </div>
              <div className="grid grid-cols-4 gap-2 text-center">
                <div className="p-2 rounded-lg bg-slate-50 dark:bg-slate-800/70">
                  <div className="text-lg font-bold text-primary">{taskTotal}</div>
                  <div className="text-[11px] text-slate-500">{tr("Total")}</div>
                </div>
                <div className="p-2 rounded-lg bg-amber-50 dark:bg-amber-950/40">
                  <div className="text-lg font-bold text-amber-600 dark:text-amber-400">{data?.tasks.pending ?? 0}</div>
                  <div className="text-[11px] text-slate-500">{tr("Open")}</div>
                </div>
                <div className="p-2 rounded-lg bg-emerald-50 dark:bg-emerald-950/40">
                  <div className="text-lg font-bold text-emerald-600 dark:text-emerald-400">{taskDone}</div>
                  <div className="text-[11px] text-slate-500">{tr("Done")}</div>
                </div>
                <div className="p-2 rounded-lg bg-rose-50 dark:bg-rose-950/40">
                  <div className="text-lg font-bold text-rose-600 dark:text-rose-400">{data?.tasks.overdue ?? 0}</div>
                  <div className="text-[11px] text-slate-500">{tr("Overdue")}</div>
                </div>
              </div>
              <div className="space-y-1 pt-1">
                <div className="flex justify-between text-[11px] text-slate-500">
                  <span>{tr("Task Completion")}</span>
                  <span className="font-semibold text-slate-700 dark:text-slate-200">{taskPct}%</span>
                </div>
                <div className="w-full h-1.5 bg-slate-100 dark:bg-slate-800 rounded-full overflow-hidden">
                  <div className="h-full rounded-full" style={{ width: `${taskPct}%`, backgroundColor: "var(--theme-color)" }} />
                </div>
              </div>
            </div>
          )}

          {(isAdmin || isClient) && (
            <div className="card p-5 space-y-3">
              <div className="flex items-center justify-between">
                <div className="flex items-center gap-2 text-sm font-semibold text-slate-800 dark:text-slate-100">
                  <FileText className="w-4 h-4 text-primary" />
                  <span>{t("invoices", "Invoices")} & {tr("Billing")}</span>
                </div>
                <Link href="/portal/invoices" className="text-xs text-primary font-medium hover:underline inline-flex items-center gap-0.5">
                  {tr("View")} <ArrowUpRight className="w-3 h-3" />
                </Link>
              </div>
              <div className="grid grid-cols-3 gap-2 text-center">
                <div className="p-2 rounded-lg bg-emerald-50 dark:bg-emerald-950/40">
                  <div className="text-sm font-bold text-emerald-600 dark:text-emerald-400 truncate">
                    {formatCurrency(invPaid, sym)}
                  </div>
                  <div className="text-[11px] text-slate-500">{tr("Paid")}</div>
                </div>
                <div className="p-2 rounded-lg bg-rose-50 dark:bg-rose-950/40">
                  <div className="text-sm font-bold text-rose-600 dark:text-rose-400 truncate">
                    {formatCurrency(invBreakdown?.balance_due ?? data?.invoices?.due ?? 0, sym)}
                  </div>
                  <div className="text-[11px] text-slate-500">{tr("Balance Due")}</div>
                </div>
                <div className="p-2 rounded-lg theme-tint">
                  <div className="text-sm font-bold text-primary truncate">
                    {formatCurrency(invTotal, sym)}
                  </div>
                  <div className="text-[11px] text-slate-500">{tr("Total")}</div>
                </div>
              </div>
              <div className="space-y-1 pt-1 text-[11px] text-slate-500">
                <div className="flex justify-between">
                  <span>{tr("Collection Rate")} ({invBreakdown?.total_count ?? 0} {tr("Invoices")})</span>
                  <span className="font-semibold text-slate-700 dark:text-slate-200">{invCollectedPct}%</span>
                </div>
                <div className="w-full h-1.5 bg-slate-100 dark:bg-slate-800 rounded-full overflow-hidden">
                  <div className="h-full rounded-full bg-emerald-500" style={{ width: `${invCollectedPct}%` }} />
                </div>
                {(invBreakdown?.retention_held ?? 0) > 0 && (
                  <div className="flex justify-between text-amber-600 dark:text-amber-400 pt-0.5">
                    <span>{tr("Retention Held")}</span>
                    <span className="font-semibold">{formatCurrency(invBreakdown!.retention_held, sym)}</span>
                  </div>
                )}
              </div>
            </div>
          )}

          {canViewEstimates && data?.estimates && (
            <div className="card p-5 space-y-3">
              <div className="flex items-center justify-between">
                <div className="flex items-center gap-2 text-sm font-semibold text-slate-800 dark:text-slate-100">
                  <FileSpreadsheet className="w-4 h-4 text-primary" />
                  <span>{tr("BOQ Estimates")}</span>
                </div>
                <Link href="/portal/estimates" className="text-xs text-primary font-medium hover:underline inline-flex items-center gap-0.5">
                  {tr("View")} <ArrowUpRight className="w-3 h-3" />
                </Link>
              </div>
              <div className="grid grid-cols-3 gap-2 text-center">
                <div className="p-2 rounded-lg bg-slate-50 dark:bg-slate-800/70">
                  <div className="text-sm font-bold text-primary truncate">{formatCurrency(data.estimates.quoted_total, sym)}</div>
                  <div className="text-[11px] text-slate-500">{tr("Quoted Value")}</div>
                </div>
                <div className="p-2 rounded-lg bg-emerald-50 dark:bg-emerald-950/40">
                  <div className="text-lg font-bold text-emerald-600 dark:text-emerald-400">{data.estimates.accepted_count}</div>
                  <div className="text-[11px] text-slate-500">{tr("Accepted")}</div>
                </div>
                <div className="p-2 rounded-lg bg-sky-50 dark:bg-sky-950/40">
                  <div className="text-lg font-bold text-sky-600 dark:text-sky-400">{data.estimates.sent_count}</div>
                  <div className="text-[11px] text-slate-500">{tr("Sent")}</div>
                </div>
              </div>
              {!isClient && (
                <div className="text-[11px] text-slate-500 flex justify-between pt-1 border-t border-slate-100 dark:border-slate-800">
                  <span>{tr("Est. Cost")}: <strong className="text-slate-700 dark:text-slate-200">{formatCurrency(data.estimates.internal_cost, sym)}</strong></span>
                  <span>
                    {tr("Est. Profit")}:{" "}
                    <strong className={data.estimates.estimated_profit >= 0 ? "text-emerald-600 dark:text-emerald-400" : "text-rose-600"}>
                      {formatCurrency(data.estimates.estimated_profit, sym)}
                    </strong>
                  </span>
                </div>
              )}
            </div>
          )}

          {canViewExpenses && data?.expenses && (
            <div className="card p-5 space-y-3">
              <div className="flex items-center justify-between">
                <div className="flex items-center gap-2 text-sm font-semibold text-slate-800 dark:text-slate-100">
                  <Receipt className="w-4 h-4 text-primary" />
                  <span>{tr("Site Expenses")}</span>
                </div>
                <Link href="/portal/expenses" className="text-xs text-primary font-medium hover:underline inline-flex items-center gap-0.5">
                  {tr("View")} <ArrowUpRight className="w-3 h-3" />
                </Link>
              </div>
              <div className="grid grid-cols-3 gap-2 text-center">
                <div className="p-2 rounded-lg bg-emerald-50 dark:bg-emerald-950/40">
                  <div className="text-sm font-bold text-emerald-600 dark:text-emerald-400 truncate">
                    {formatCurrency(data.expenses.approved_amount, sym)}
                  </div>
                  <div className="text-[11px] text-slate-500">{tr("Approved")}</div>
                </div>
                <div className="p-2 rounded-lg bg-amber-50 dark:bg-amber-950/40">
                  <div className="text-sm font-bold text-amber-600 dark:text-amber-400 truncate">
                    {formatCurrency(data.expenses.pending_amount, sym)}
                  </div>
                  <div className="text-[11px] text-slate-500">{tr("Pending")} ({data.expenses.pending_count})</div>
                </div>
                <div className="p-2 rounded-lg bg-slate-50 dark:bg-slate-800/70">
                  <div className="text-sm font-bold text-slate-800 dark:text-slate-100 truncate">
                    {formatCurrency(data.expenses.total_amount, sym)}
                  </div>
                  <div className="text-[11px] text-slate-500">{tr("Total")}</div>
                </div>
              </div>
              <div className="text-[11px] text-slate-500 flex justify-between pt-1 border-t border-slate-100 dark:border-slate-800">
                <span>{data.expenses.approved_count} {tr("Approved")} · {data.expenses.pending_count} {tr("Pending Approval")}</span>
                <span>{data.expenses.total_count} {tr("Entries")}</span>
              </div>
            </div>
          )}

          {!isClient && (canViewLeads || data?.leaves) && (
            <div className="card p-5 space-y-3">
              <div className="flex items-center justify-between">
                <div className="flex items-center gap-2 text-sm font-semibold text-slate-800 dark:text-slate-100">
                  {canViewLeads ? <UserPlus className="w-4 h-4 text-primary" /> : <CalendarOff className="w-4 h-4 text-primary" />}
                  <span>{canViewLeads ? tr("CRM Leads & HR") : tr("HR & Leave Requests")}</span>
                </div>
                <Link href={canViewLeads ? "/portal/leads" : "/portal/leaves"} className="text-xs text-primary font-medium hover:underline inline-flex items-center gap-0.5">
                  {tr("View")} <ArrowUpRight className="w-3 h-3" />
                </Link>
              </div>
              <div className="grid grid-cols-3 gap-2 text-center">
                {canViewLeads && data?.leads ? (
                  <>
                    <div className="p-2 rounded-lg bg-slate-50 dark:bg-slate-800/70">
                      <div className="text-lg font-bold text-primary">{data.leads.total}</div>
                      <div className="text-[11px] text-slate-500">{tr("Leads")}</div>
                    </div>
                    <div className="p-2 rounded-lg bg-sky-50 dark:bg-sky-950/40">
                      <div className="text-lg font-bold text-sky-600 dark:text-sky-400">{data.leads.qualified_count + data.leads.discussion_count}</div>
                      <div className="text-[11px] text-slate-500">{tr("Active Deals")}</div>
                    </div>
                    <div className="p-2 rounded-lg bg-emerald-50 dark:bg-emerald-950/40">
                      <div className="text-lg font-bold text-emerald-600 dark:text-emerald-400">{data.leads.won_count}</div>
                      <div className="text-[11px] text-slate-500">{tr("Won")}</div>
                    </div>
                  </>
                ) : data?.leaves ? (
                  <>
                    <div className="p-2 rounded-lg bg-amber-50 dark:bg-amber-950/40">
                      <div className="text-lg font-bold text-amber-600 dark:text-amber-400">{data.leaves.pending_count}</div>
                      <div className="text-[11px] text-slate-500">{tr("Pending")}</div>
                    </div>
                    <div className="p-2 rounded-lg bg-emerald-50 dark:bg-emerald-950/40">
                      <div className="text-lg font-bold text-emerald-600 dark:text-emerald-400">{data.leaves.approved_count}</div>
                      <div className="text-[11px] text-slate-500">{tr("Approved")}</div>
                    </div>
                    <div className="p-2 rounded-lg bg-slate-50 dark:bg-slate-800/70">
                      <div className="text-lg font-bold text-primary">{data.leaves.total_count}</div>
                      <div className="text-[11px] text-slate-500">{tr("Total")}</div>
                    </div>
                  </>
                ) : null}
              </div>
              {data?.leaves && canViewLeads && (
                <div className="text-[11px] text-slate-500 flex justify-between pt-1 border-t border-slate-100 dark:border-slate-800">
                  <span>{tr("Leave Requests")}: {data.leaves.pending_count} {tr("Pending")}</span>
                  <Link href="/portal/leaves" className="text-primary hover:underline">{tr("Leaves")}</Link>
                </div>
              )}
            </div>
          )}
        </div>

        {/* Row 2: Financial & Commercial Visual Graphs */}
        {(cashflow.length > 0 || invBreakdown || catExpenses.length > 0) && (
          <div className="grid grid-cols-1 lg:grid-cols-12 gap-6">
            {cashflow.length > 0 && (
              <div className={`card p-5 space-y-4 ${invBreakdown ? "lg:col-span-7" : "lg:col-span-12"}`}>
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <div>
                    <h2 className="text-sm font-semibold text-slate-900 dark:text-slate-100 flex items-center gap-2">
                      <TrendingUp className="w-4 h-4 text-primary" />
                      <span>{tr("6-Month Cashflow (Income vs Expenses)")}</span>
                    </h2>
                    <div className="text-xs text-slate-500 mt-0.5 flex flex-wrap gap-3">
                      <span>{tr("Income")}: <strong className="text-emerald-600 dark:text-emerald-400">{formatCurrency(cash6Inc, sym)}</strong></span>
                      <span>{tr("Expenses")}: <strong className="text-rose-600 dark:text-rose-400">{formatCurrency(cash6Exp, sym)}</strong></span>
                      <span>
                        {tr("Net Profit")}:{" "}
                        <strong className={cash6Profit >= 0 ? "text-emerald-600 dark:text-emerald-400" : "text-rose-600 dark:text-rose-400"}>
                          {formatCurrency(cash6Profit, sym)}
                        </strong>
                      </span>
                    </div>
                  </div>
                  {isAdmin && (
                    <Link href="/portal/cashflow" className="text-xs text-primary hover:underline font-medium">
                      {tr("View Details")}
                    </Link>
                  )}
                </div>

                <div className="h-44 flex items-end gap-3 pt-4 border-b border-slate-100 dark:border-slate-800 pb-2">
                  {cashflow.map((m) => {
                    const incH = Math.max(4, Math.round((m.income / cashMax) * 100));
                    const expH = Math.max(4, Math.round((m.expenses / cashMax) * 100));
                    return (
                      <div key={m.month} className="flex-1 flex flex-col items-center gap-1.5 h-full justify-end group">
                        <div className="w-full flex items-end justify-center gap-1.5 h-32">
                          <div
                            title={`${tr("Income")}: ${formatCurrency(m.income, sym)}`}
                            className="w-3.5 sm:w-5 bg-emerald-500 rounded-t transition-all duration-300"
                            style={{ height: `${m.income > 0 ? incH : 2}%`, opacity: m.income > 0 ? 1 : 0.25 }}
                          />
                          <div
                            title={`${tr("Expenses")}: ${formatCurrency(m.expenses, sym)}`}
                            className="w-3.5 sm:w-5 bg-rose-500 rounded-t transition-all duration-300"
                            style={{ height: `${m.expenses > 0 ? expH : 2}%`, opacity: m.expenses > 0 ? 1 : 0.25 }}
                          />
                        </div>
                        <span className="text-[11px] font-medium text-slate-500">{formatMonth(m.month)}</span>
                      </div>
                    );
                  })}
                </div>
                <div className="flex items-center gap-5 text-xs text-slate-500">
                  <span className="flex items-center gap-1.5"><span className="w-3 h-3 rounded bg-emerald-500" /> {tr("Income")}</span>
                  <span className="flex items-center gap-1.5"><span className="w-3 h-3 rounded bg-rose-500" /> {tr("Expenses")}</span>
                </div>
              </div>
            )}

            {invBreakdown && (
              <div className={`card p-5 space-y-4 ${cashflow.length > 0 ? "lg:col-span-5" : "lg:col-span-6"}`}>
                <div className="flex items-center justify-between">
                  <h2 className="text-sm font-semibold text-slate-900 dark:text-slate-100">{tr("Invoice Status & Collection")}</h2>
                  <Link href="/portal/invoices" className="text-xs text-primary hover:underline font-medium">{tr("Invoices")}</Link>
                </div>
                <DonutChart
                  centerValue={`${invCollectedPct}%`}
                  centerLabel={tr("Collected")}
                  segments={[
                    { label: `${tr("Paid")} (${invBreakdown.paid_count})`, value: invBreakdown.paid, color: "#059669" },
                    { label: `${tr("Due / Partial")} (${invBreakdown.due_count + invBreakdown.partial_count})`, value: Math.max(0, invBreakdown.due - 0), color: "#d97706" },
                  ]}
                  formatVal={(v) => formatCurrency(v, sym)}
                />
                <div className="grid grid-cols-4 gap-2 pt-2 border-t border-slate-100 dark:border-slate-800 text-center text-xs">
                  <div>
                    <div className="font-bold text-emerald-600">{invBreakdown.paid_count}</div>
                    <div className="text-[10px] text-slate-400">{tr("Paid")}</div>
                  </div>
                  <div>
                    <div className="font-bold text-sky-600">{invBreakdown.partial_count}</div>
                    <div className="text-[10px] text-slate-400">{tr("Partial")}</div>
                  </div>
                  <div>
                    <div className="font-bold text-amber-600">{invBreakdown.due_count}</div>
                    <div className="text-[10px] text-slate-400">{tr("Due")}</div>
                  </div>
                  <div>
                    <div className="font-bold text-rose-600">{invBreakdown.overdue_count}</div>
                    <div className="text-[10px] text-slate-400">{tr("Overdue")}</div>
                  </div>
                </div>
              </div>
            )}

            {catExpenses.length > 0 && (
              <div className={`card p-5 space-y-4 ${!cashflow.length && invBreakdown ? "lg:col-span-6" : "lg:col-span-12"}`}>
                <div className="flex items-center justify-between">
                  <h2 className="text-sm font-semibold text-slate-900 dark:text-slate-100">{tr("Site Expenses by Category")}</h2>
                  <Link href="/portal/expenses" className="text-xs text-primary hover:underline font-medium">{tr("Expenses")}</Link>
                </div>
                <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-3">
                  {catExpenses.map((cat, idx) => {
                    const pct = Math.round((cat.amount / catMax) * 100);
                    return (
                      <div key={cat.category} className="p-3 rounded-lg bg-slate-50 dark:bg-slate-800/60 space-y-1.5">
                        <div className="flex justify-between text-xs font-semibold">
                          <span>{tr(cat.category)} ({cat.count})</span>
                          <span>{formatCurrency(cat.amount, sym)}</span>
                        </div>
                        <div className="w-full h-2 bg-slate-200 dark:bg-slate-700 rounded-full overflow-hidden">
                          <div className="h-full rounded-full" style={{ width: `${pct}%`, backgroundColor: PALETTE[idx % PALETTE.length] }} />
                        </div>
                      </div>
                    );
                  })}
                </div>
              </div>
            )}
          </div>
        )}

        {/* Row 3: Operations Distribution Charts (Projects, Tasks, Priority & Sales Pipeline) */}
        {(canViewProjects || canViewTasks || canViewEstimates || canViewLeads) && (
          <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
            {canViewProjects && (
              <div className="card p-5 space-y-4">
                <h2 className="text-sm font-semibold text-slate-900 dark:text-slate-100">{tr("Project Status Breakdown")}</h2>
                <DonutChart
                  centerValue={String(projTotal)}
                  centerLabel={tr("Projects")}
                  segments={(data?.project_status_stats || []).map((s, idx) => ({
                    label: tr(s.title),
                    value: s.count,
                    color: COLOR_MAP[s.class] || PALETTE[idx % PALETTE.length],
                  }))}
                />
              </div>
            )}

            {canViewTasks && (
              <div className="card p-5 space-y-4">
                <h2 className="text-sm font-semibold text-slate-900 dark:text-slate-100">{tr("Task Status & Priority")}</h2>
                <StatusBarChart items={data?.task_status_stats || []} tr={tr} />
                {(data?.task_priority_stats?.length ?? 0) > 0 && (
                  <div className="pt-3 border-t border-slate-100 dark:border-slate-800 space-y-2">
                    <div className="text-[11px] font-semibold uppercase tracking-wider text-slate-400">{tr("Priority")}</div>
                    <div className="flex flex-wrap gap-2">
                      {data!.task_priority_stats!.map((pr) => (
                        <Badge key={pr.title} variant={pr.class}>
                          {tr(pr.title)}: {pr.count}
                        </Badge>
                      ))}
                    </div>
                  </div>
                )}
              </div>
            )}

            {(canViewEstimates || canViewLeads) && (
              <div className="card p-5 space-y-4">
                <h2 className="text-sm font-semibold text-slate-900 dark:text-slate-100">{tr("BOQ & Sales Pipeline")}</h2>
                {canViewEstimates && data?.estimates && (
                  <div className="space-y-2">
                    <div className="text-[11px] font-semibold uppercase tracking-wider text-slate-400">{tr("BOQ Estimates")}</div>
                    <StatusBarChart
                      tr={tr}
                      items={[
                        { id: 1, title: "Draft", class: "secondary", count: data.estimates.draft_count },
                        { id: 2, title: "Sent to Client", class: "info", count: data.estimates.sent_count },
                        { id: 3, title: "Accepted", class: "success", count: data.estimates.accepted_count },
                        { id: 4, title: "Rejected", class: "danger", count: data.estimates.rejected_count },
                      ]}
                    />
                  </div>
                )}
                {canViewLeads && data?.leads && (
                  <div className="pt-3 border-t border-slate-100 dark:border-slate-800 space-y-2">
                    <div className="text-[11px] font-semibold uppercase tracking-wider text-slate-400">{tr("CRM Leads Pipeline")}</div>
                    <div className="grid grid-cols-2 sm:grid-cols-3 xl:grid-cols-5 gap-1.5 text-center text-[11px]">
                      {[
                        { label: "New", count: data.leads.new_count, cls: "bg-sky-50 dark:bg-sky-950/40 text-sky-700 dark:text-sky-300" },
                        { label: "Qualified", count: data.leads.qualified_count, cls: "bg-indigo-50 dark:bg-indigo-950/40 text-indigo-700 dark:text-indigo-300" },
                        { label: "Discussion", count: data.leads.discussion_count, cls: "bg-amber-50 dark:bg-amber-950/40 text-amber-700 dark:text-amber-300" },
                        { label: "Won", count: data.leads.won_count, cls: "bg-emerald-50 dark:bg-emerald-950/40 text-emerald-700 dark:text-emerald-300" },
                        { label: "Lost", count: data.leads.lost_count, cls: "bg-rose-50 dark:bg-rose-950/40 text-rose-700 dark:text-rose-300" },
                      ].map((st) => (
                        <div key={st.label} className={`p-2 rounded-lg ${st.cls}`}>
                          <div className="font-bold text-sm">{st.count}</div>
                          <div className="text-[10px] truncate">{tr(st.label)}</div>
                        </div>
                      ))}
                    </div>
                  </div>
                )}
              </div>
            )}
          </div>
        )}

        {/* Row 4: Active Projects Progress & Upcoming Task Deadlines */}
        {((data?.recent_projects?.length ?? 0) > 0 || (data?.upcoming_tasks?.length ?? 0) > 0) && (
          <div className="grid grid-cols-1 lg:grid-cols-2 gap-6">
            {canViewProjects && (data?.recent_projects?.length ?? 0) > 0 && (
              <div className="card p-5 space-y-4">
                <div className="flex items-center justify-between">
                  <h2 className="text-sm font-semibold text-slate-900 dark:text-slate-100">{tr("Active Projects Progress")}</h2>
                  <Link href="/portal/projects" className="text-xs text-primary hover:underline font-medium">{tr("All Projects")}</Link>
                </div>
                <div className="divide-y divide-slate-100 dark:divide-slate-800">
                  {data!.recent_projects!.map((p) => (
                    <div key={p.id} className="py-3 first:pt-0 last:pb-0 space-y-2">
                      <div className="flex items-start justify-between gap-2">
                        <div className="min-w-0">
                          <Link href={`/portal/projects/${p.id}`} className="text-sm font-semibold text-slate-900 dark:text-slate-100 hover:text-primary truncate block">
                            {p.title}
                          </Link>
                          <div className="text-xs text-slate-400">
                            {p.client_name || "-"} {canViewBudget && p.budget > 0 ? `· ${formatCurrency(p.budget, sym)}` : ""}
                          </div>
                        </div>
                        <Badge variant={p.status_class}>{tr(p.status_title)}</Badge>
                      </div>
                      <div className="flex items-center gap-3 text-xs">
                        <div className="flex-1 h-2 bg-slate-100 dark:bg-slate-800 rounded-full overflow-hidden">
                          <div className="h-full rounded-full" style={{ width: `${p.progress_pct}%`, backgroundColor: "var(--theme-color)" }} />
                        </div>
                        <span className="text-[11px] font-medium text-slate-600 dark:text-slate-300 shrink-0 tabular-nums">
                          {p.completed_tasks}/{p.total_tasks} ({p.progress_pct}%)
                        </span>
                        <span className={`text-[11px] shrink-0 ${p.days_status === "Overdue" ? "text-rose-600 font-semibold" : "text-slate-400"}`}>
                          {p.days_left}{tr("d")} {tr(p.days_status)}
                        </span>
                      </div>
                    </div>
                  ))}
                </div>
              </div>
            )}

            {canViewTasks && (data?.upcoming_tasks?.length ?? 0) > 0 && (
              <div className="card p-5 space-y-4">
                <div className="flex items-center justify-between">
                  <h2 className="text-sm font-semibold text-slate-900 dark:text-slate-100 flex items-center gap-2">
                    <Clock className="w-4 h-4 text-primary" />
                    <span>{tr("Upcoming Task Deadlines")}</span>
                  </h2>
                  <Link href="/portal/tasks" className="text-xs text-primary hover:underline font-medium">{t("tasks", "Tasks")}</Link>
                </div>
                <div className="divide-y divide-slate-100 dark:divide-slate-800">
                  {data!.upcoming_tasks!.map((tk) => (
                    <div key={tk.id} className="py-3 first:pt-0 last:pb-0 flex items-center justify-between gap-3">
                      <div className="min-w-0">
                        <Link href={`/portal/tasks?project_id=${tk.project_id}`} className="text-sm font-medium text-slate-900 dark:text-slate-100 hover:text-primary truncate block">
                          {tk.title}
                        </Link>
                        <div className="text-xs text-slate-400 flex items-center gap-2 mt-0.5">
                          <span className="truncate">{tk.project_title}</span>
                          <span>·</span>
                          <span className={tk.days_status === "Overdue" ? "text-rose-600 font-semibold inline-flex items-center gap-1" : ""}>
                            {tk.days_status === "Overdue" && <AlertTriangle className="w-3 h-3" />}
                            {tr("Due")}: {tk.due_date}
                          </span>
                        </div>
                      </div>
                      <div className="flex items-center gap-1.5 shrink-0">
                        <Badge variant={tk.priority_class}>{tr(tk.priority_title)}</Badge>
                        <Badge variant={tk.status_class}>{tr(tk.status_title)}</Badge>
                      </div>
                    </div>
                  ))}
                </div>
              </div>
            )}
          </div>
        )}

        {!canViewProjects && !canViewTasks && !isAdmin && !isClient && (
          <div className="card p-5 text-sm text-slate-600 dark:text-slate-300">
            {tr("Welcome")}, {user?.first_name} ({tr(user?.role || "")}). {tr("Use the navigation menu to access your enabled modules.")}
          </div>
        )}
      </div>
    </AppShell>
  );
}
