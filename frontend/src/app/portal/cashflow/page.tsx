"use client";

import React, { useCallback, useEffect, useState } from "react";
import { AppShell } from "@/components/AppShell";
import { useAuth } from "@/context/AuthContext";
import { apiFetch, DEFAULT_PAGE_SIZE, formatCurrency, type PaginationMeta } from "@/lib/api";
import { ExportExcelButton, Pagination } from "@/components/UI";

interface CashflowRow {
  date: string;
  income: number;
  expenses: number;
  profit: number;
}

interface CashflowSummary {
  total_income: number;
  total_expenses: number;
  net_profit: number;
  active_days: number;
}

export default function CashflowPage() {
  const { isAdmin, general, tr } = useAuth();
  const [rows, setRows] = useState<CashflowRow[]>([]);
  const [summary, setSummary] = useState<CashflowSummary>({
    total_income: 0,
    total_expenses: 0,
    net_profit: 0,
    active_days: 0,
  });

  const [fromDate, setFromDate] = useState(() => {
    const d = new Date();
    d.setDate(d.getDate() - 29);
    return d.toISOString().slice(0, 10);
  });
  const [toDate, setToDate] = useState(() => new Date().toISOString().slice(0, 10));
  const [activityFilter, setActivityFilter] = useState("");
  const [search, setSearch] = useState("");
  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(DEFAULT_PAGE_SIZE);
  const [pagination, setPagination] = useState<PaginationMeta | null>(null);

  const buildFilterParams = useCallback(() => {
    const qs = new URLSearchParams();
    if (fromDate) qs.set("from", fromDate);
    if (toDate) qs.set("to", toDate);
    if (activityFilter) qs.set("activity", activityFilter);
    if (search) qs.set("search", search);
    return qs;
  }, [fromDate, toDate, activityFilter, search]);

  const load = useCallback(async () => {
    if (!isAdmin) return;
    const qs = buildFilterParams();
    qs.set("page", String(page));
    qs.set("per_page", String(perPage));
    const res = await apiFetch<CashflowRow[]>(`/api/reports/income-vs-expenses?${qs.toString()}`);
    setRows(res.data || []);
    setPagination(res.pagination || null);
    if (res.summary) {
      const s = res.summary as unknown as Partial<CashflowSummary>;
      setSummary({
        total_income: Number(s.total_income || 0),
        total_expenses: Number(s.total_expenses || 0),
        net_profit: Number(s.net_profit || 0),
        active_days: Number(s.active_days || 0),
      });
    }
  }, [isAdmin, buildFilterParams, page, perPage]);

  useEffect(() => {
    load();
  }, [load]);

  const sym = general.currency_symbol || "Br ";
  const chartRows = [...rows].sort((a, b) => a.date.localeCompare(b.date));
  const maxChartVal = Math.max(1, ...chartRows.flatMap((r) => [r.income, r.expenses]));

  return (
    <AppShell title="Cashflow" adminOnly>
      <div className="space-y-5">
        <div className="grid grid-cols-2 lg:grid-cols-4 gap-3">
          <div className="card p-4">
            <div className="text-xs text-slate-500">{tr("Total Income")}</div>
            <div className="text-xl font-bold text-emerald-600 dark:text-emerald-400 mt-1">
              {formatCurrency(summary.total_income, sym)}
            </div>
          </div>
          <div className="card p-4">
            <div className="text-xs text-slate-500">{tr("Total Expenses")}</div>
            <div className="text-xl font-bold text-rose-600 dark:text-rose-400 mt-1">
              {formatCurrency(summary.total_expenses, sym)}
            </div>
          </div>
          <div className="card p-4">
            <div className="text-xs text-slate-500">{tr("Net Profit")}</div>
            <div
              className={`text-xl font-bold mt-1 ${
                summary.net_profit >= 0 ? "text-emerald-600 dark:text-emerald-400" : "text-rose-600 dark:text-rose-400"
              }`}
            >
              {formatCurrency(summary.net_profit, sym)}
            </div>
          </div>
          <div className="card p-4">
            <div className="text-xs text-slate-500">{tr("Active Days")}</div>
            <div className="text-xl font-bold text-slate-900 dark:text-white mt-1">
              {summary.active_days}
            </div>
          </div>
        </div>

        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex flex-wrap items-center gap-2">
            <input
              className="input w-48"
              placeholder={tr("Search date or amount...")}
              value={search}
              onChange={(e) => {
                setSearch(e.target.value);
                setPage(1);
              }}
            />
            <select
              className="input w-44"
              value={activityFilter}
              onChange={(e) => {
                setActivityFilter(e.target.value);
                setPage(1);
              }}
            >
              <option value="">{tr("All Days")}</option>
              <option value="nonzero">{tr("Active Days Only")}</option>
            </select>
            <input
              type="date"
              className="input w-36"
              value={fromDate}
              onChange={(e) => {
                setFromDate(e.target.value);
                setPage(1);
              }}
              title={tr("From")}
            />
            <input
              type="date"
              className="input w-36"
              value={toDate}
              onChange={(e) => {
                setToDate(e.target.value);
                setPage(1);
              }}
              title={tr("To")}
            />
          </div>
          <ExportExcelButton endpoint="/api/reports/income-vs-expenses/export" params={buildFilterParams} />
        </div>

        <div className="card p-5 space-y-3" data-testid="cashflow-chart">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <h2 className="text-sm font-semibold text-slate-900 dark:text-white">
              {tr("Income vs Expenses")}
            </h2>
            <div className="flex items-center gap-4 text-xs text-slate-600 dark:text-slate-300">
              <span className="flex items-center gap-1.5">
                <span className="w-2.5 h-2.5 rounded-sm bg-emerald-500" /> {tr("Income")}
              </span>
              <span className="flex items-center gap-1.5">
                <span className="w-2.5 h-2.5 rounded-sm bg-rose-500" /> {tr("Expenses")}
              </span>
            </div>
          </div>
          {chartRows.length === 0 ? (
            <div className="py-10 text-center text-xs text-slate-400">{tr("No cashflow records found.")}</div>
          ) : (
            <div className="overflow-x-auto pb-1">
              <div className="h-44 flex items-end gap-2 pt-3 min-w-[420px]">
                {chartRows.map((r) => (
                  <div key={r.date} className="flex-1 min-w-[34px] flex flex-col items-center gap-1.5">
                    <div className="w-full h-32 flex items-end justify-center gap-1">
                      <div
                        className="w-3 bg-emerald-500 rounded-t transition-all duration-300"
                        style={{ height: `${Math.max(4, Math.round((r.income / maxChartVal) * 100))}%` }}
                        title={`${tr("Income")}: ${formatCurrency(r.income, sym)}`}
                      />
                      <div
                        className="w-3 bg-rose-500 rounded-t transition-all duration-300"
                        style={{ height: `${Math.max(4, Math.round((r.expenses / maxChartVal) * 100))}%` }}
                        title={`${tr("Expenses")}: ${formatCurrency(r.expenses, sym)}`}
                      />
                    </div>
                    <span className="text-[10px] text-slate-500 dark:text-slate-400 truncate max-w-full">
                      {r.date.slice(5)}
                    </span>
                  </div>
                ))}
              </div>
            </div>
          )}
        </div>

        <div className="card overflow-x-auto">
          <table className="w-full text-sm text-left">
            <thead className="bg-slate-50 text-xs uppercase text-slate-500 border-b border-slate-200">
              <tr>
                <th className="px-4 py-3">{tr("Date")}</th>
                <th className="px-4 py-3 text-right">{tr("Income")}</th>
                <th className="px-4 py-3 text-right">{tr("Expenses")}</th>
                <th className="px-4 py-3 text-right">{tr("Profit")}</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {rows.map((r) => (
                <tr key={r.date} className="hover:bg-slate-50/70 dark:hover:bg-slate-800/60">
                  <td className="px-4 py-3 font-medium text-slate-900 dark:text-slate-100">{r.date}</td>
                  <td className="px-4 py-3 text-right text-emerald-600 dark:text-emerald-400 font-medium">
                    {formatCurrency(r.income, sym)}
                  </td>
                  <td className="px-4 py-3 text-right text-rose-600 dark:text-rose-400 font-medium">
                    {formatCurrency(r.expenses, sym)}
                  </td>
                  <td
                    className={`px-4 py-3 text-right font-semibold ${
                      r.profit >= 0 ? "text-emerald-700 dark:text-emerald-300" : "text-rose-700 dark:text-rose-300"
                    }`}
                  >
                    {formatCurrency(r.profit, sym)}
                  </td>
                </tr>
              ))}
              {rows.length === 0 && (
                <tr>
                  <td colSpan={4} className="px-4 py-10 text-center text-slate-400">
                    {tr("No records found.")}
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>

        <Pagination
          pagination={pagination}
          page={page}
          perPage={perPage}
          onPageChange={setPage}
          onPerPageChange={(n) => {
            setPerPage(n);
            setPage(1);
          }}
          tr={tr}
        />
      </div>
    </AppShell>
  );
}
