"use client";

import React, { useEffect, useRef, useState } from "react";
import { X, ChevronLeft, ChevronRight, Download } from "lucide-react";
import { PAGE_SIZE_OPTIONS, downloadExcel, type PaginationMeta } from "@/lib/api";
import { useAuth } from "@/context/AuthContext";
import { useToast } from "@/context/ToastContext";

export function Modal({
  open,
  onClose,
  title,
  children,
  maxWidth = "max-w-xl",
}: {
  open: boolean;
  onClose: () => void;
  title: string;
  children: React.ReactNode;
  maxWidth?: string;
}) {
  if (!open) return null;
  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/60 p-4 overflow-y-auto">
      <div className={`bg-white dark:bg-slate-900 rounded-xl shadow-xl w-full ${maxWidth} overflow-hidden my-8 border border-slate-200 dark:border-slate-800`}>
        <div className="flex items-center justify-between px-5 py-4 border-b border-slate-200 dark:border-slate-800">
          <h3 className="text-base font-semibold text-slate-900 dark:text-slate-100">{title}</h3>
          <button
            onClick={onClose}
            className="text-slate-400 hover:text-slate-600 p-1 rounded-lg"
            type="button"
          >
            <X className="w-5 h-5" />
          </button>
        </div>
        <div className="p-5 max-h-[80vh] overflow-y-auto">{children}</div>
      </div>
    </div>
  );
}

const BADGE_CLASSES: Record<string, string> = {
  danger: "bg-rose-100 text-rose-700 border-rose-200 dark:bg-rose-950/60 dark:text-rose-300 dark:border-rose-800",
  info: "bg-sky-100 text-sky-700 border-sky-200 dark:bg-sky-950/60 dark:text-sky-300 dark:border-sky-800",
  warning: "bg-amber-100 text-amber-800 border-amber-200 dark:bg-amber-950/60 dark:text-amber-300 dark:border-amber-800",
  success: "bg-emerald-100 text-emerald-700 border-emerald-200 dark:bg-emerald-950/60 dark:text-emerald-300 dark:border-emerald-800",
  primary: "theme-tint theme-tint-border",
  secondary: "bg-slate-100 text-slate-700 border-slate-200 dark:bg-slate-800 dark:text-slate-300 dark:border-slate-700",
};

export function Badge({
  children,
  variant = "info",
}: {
  children: React.ReactNode;
  variant?: string;
}) {
  const cls = BADGE_CLASSES[variant] || BADGE_CLASSES.info;
  return (
    <span className={`inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium border ${cls}`}>
      {children}
    </span>
  );
}

export function Pagination({
  page,
  perPage,
  pagination,
  onPageChange,
  onPerPageChange,
  tr = (s: string) => s,
}: {
  page: number;
  perPage: number;
  pagination?: PaginationMeta | null;
  onPageChange: (nextPage: number) => void;
  onPerPageChange: (nextPerPage: number) => void;
  tr?: (text: string) => string;
}) {
  const total = pagination?.total ?? 0;
  const totalPages = Math.max(1, pagination?.total_pages ?? 1);
  const currentPage = Math.min(Math.max(1, pagination?.page ?? page), totalPages);
  const start = total === 0 ? 0 : (currentPage - 1) * perPage + 1;
  const end = Math.min(total, currentPage * perPage);

  const pages: number[] = [];
  const winStart = Math.max(1, currentPage - 2);
  const winEnd = Math.min(totalPages, currentPage + 2);
  for (let i = winStart; i <= winEnd; i++) {
    pages.push(i);
  }

  return (
    <div className="card px-4 py-3 flex flex-wrap items-center justify-between gap-3 text-xs text-slate-600 dark:text-slate-300">
      <div className="flex flex-wrap items-center gap-3">
        <span>
          {tr("Showing")}{" "}
          <strong className="text-slate-900 dark:text-white">{start}</strong>–
          <strong className="text-slate-900 dark:text-white">{end}</strong>{" "}
          {tr("of")} <strong className="text-slate-900 dark:text-white">{total}</strong>{" "}
          {tr("Entries")}
        </span>
        <label className="inline-flex items-center gap-1.5">
          <span className="text-slate-500 dark:text-slate-400">{tr("Rows per page")}:</span>
          <select
            className="input w-20 py-1 px-2 text-xs"
            value={perPage}
            onChange={(e) => {
              const next = Number(e.target.value) || 10;
              onPerPageChange(next);
            }}
          >
            {PAGE_SIZE_OPTIONS.map((opt) => (
              <option key={opt} value={opt}>
                {opt}
              </option>
            ))}
          </select>
        </label>
      </div>

      <div className="flex items-center gap-1">
        <button
          type="button"
          disabled={currentPage <= 1}
          onClick={() => onPageChange(currentPage - 1)}
          className="px-2.5 py-1.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 hover:bg-slate-50 dark:hover:bg-slate-700 disabled:opacity-40 inline-flex items-center gap-1 transition"
        >
          <ChevronLeft className="w-3.5 h-3.5" />
          <span>{tr("Previous")}</span>
        </button>

        {winStart > 1 && (
          <>
            <button
              type="button"
              onClick={() => onPageChange(1)}
              className="px-2.5 py-1.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 hover:bg-slate-50 dark:hover:bg-slate-700 transition"
            >
              1
            </button>
            {winStart > 2 && <span className="px-1 text-slate-400">…</span>}
          </>
        )}

        {pages.map((p) => (
          <button
            key={p}
            type="button"
            onClick={() => onPageChange(p)}
            className={`px-2.5 py-1.5 rounded-lg border font-medium transition ${
              p === currentPage
                ? "bg-primary text-white border-transparent shadow-sm"
                : "border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 hover:bg-slate-50 dark:hover:bg-slate-700"
            }`}
          >
            {p}
          </button>
        ))}

        {winEnd < totalPages && (
          <>
            {winEnd < totalPages - 1 && <span className="px-1 text-slate-400">…</span>}
            <button
              type="button"
              onClick={() => onPageChange(totalPages)}
              className="px-2.5 py-1.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 hover:bg-slate-50 dark:hover:bg-slate-700 transition"
            >
              {totalPages}
            </button>
          </>
        )}

        <button
          type="button"
          disabled={currentPage >= totalPages}
          onClick={() => onPageChange(currentPage + 1)}
          className="px-2.5 py-1.5 rounded-lg border border-slate-200 dark:border-slate-700 bg-white dark:bg-slate-800 hover:bg-slate-50 dark:hover:bg-slate-700 disabled:opacity-40 inline-flex items-center gap-1 transition"
        >
          <span>{tr("Next")}</span>
          <ChevronRight className="w-3.5 h-3.5" />
        </button>
      </div>
    </div>
  );
}

export function NumberInput({
  value,
  onValueChange,
  placeholder = "0",
  onFocus,
  onBlur,
  ...rest
}: Omit<React.InputHTMLAttributes<HTMLInputElement>, "type" | "value" | "onChange"> & {
  value: number;
  onValueChange: (val: number) => void;
}) {
  const [draft, setDraft] = useState<string>(() =>
    Number.isFinite(value) && value !== 0 ? String(value) : ""
  );
  const focusedRef = useRef(false);

  useEffect(() => {
    const parsedDraft = draft.trim() === "" || draft === "-" || draft === "." ? 0 : Number(draft);
    if (!Number.isFinite(value) || value === 0) {
      if (parsedDraft !== 0 || (!focusedRef.current && draft !== "")) {
        setDraft("");
      }
    } else if (parsedDraft !== value) {
      setDraft(String(value));
    }
  }, [value, draft]);

  return (
    <input
      {...rest}
      type="number"
      placeholder={placeholder}
      value={draft}
      onFocus={(e) => {
        focusedRef.current = true;
        onFocus?.(e);
      }}
      onBlur={(e) => {
        focusedRef.current = false;
        const parsed = Number(draft);
        if (draft.trim() === "" || !Number.isFinite(parsed) || parsed === 0) {
          setDraft("");
          onValueChange(0);
        } else {
          setDraft(String(parsed));
          onValueChange(parsed);
        }
        onBlur?.(e);
      }}
      onChange={(e) => {
        const raw = e.target.value;
        setDraft(raw);
        if (raw.trim() === "" || raw === "-" || raw === ".") {
          onValueChange(0);
          return;
        }
        const parsed = Number(raw);
        if (Number.isFinite(parsed)) {
          onValueChange(parsed);
        }
      }}
    />
  );
}

export function ExportExcelButton({
  endpoint,
  params,
  fallbackFilename,
  className = "btn-secondary text-xs",
}: {
  endpoint: string;
  params?: URLSearchParams | (() => URLSearchParams);
  fallbackFilename?: string;
  className?: string;
}) {
  const { currentLang, tr } = useAuth();
  const toast = useToast();
  const [exporting, setExporting] = useState(false);

  const handleExport = async () => {
    setExporting(true);
    try {
      const qs = typeof params === "function" ? params() : params;
      await downloadExcel(endpoint, qs, currentLang, fallbackFilename);
      toast.success(tr("Excel exported."));
    } catch (err) {
      toast.error(err instanceof Error ? err.message : tr("Export failed"));
    } finally {
      setExporting(false);
    }
  };

  return (
    <button
      type="button"
      onClick={handleExport}
      disabled={exporting}
      className={className}
    >
      <Download className="w-3.5 h-3.5" />
      <span>{exporting ? tr("Exporting...") : tr("Export Excel")}</span>
    </button>
  );
}
