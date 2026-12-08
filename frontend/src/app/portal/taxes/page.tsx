"use client";

import React, { useCallback, useEffect, useState } from "react";
import { AppShell } from "@/components/AppShell";
import { useAuth } from "@/context/AuthContext";
import { useToast } from "@/context/ToastContext";
import { apiFetch, DEFAULT_PAGE_SIZE, type PaginationMeta } from "@/lib/api";
import { NumberInput, Pagination } from "@/components/UI";
import { Edit2, Trash2 } from "lucide-react";

interface TaxRow {
  id: number;
  title: string;
  tax: number;
}

export default function TaxesPage() {
  const { isAdmin, tr } = useAuth();
  const toast = useToast();

  const [taxes, setTaxes] = useState<TaxRow[]>([]);
  const [taxForm, setTaxForm] = useState({ update_id: 0, title: "", tax: 0 });
  const [search, setSearch] = useState("");
  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(DEFAULT_PAGE_SIZE);
  const [pagination, setPagination] = useState<PaginationMeta | null>(null);
  const [saving, setSaving] = useState(false);

  const load = useCallback(async () => {
    if (!isAdmin) return;
    try {
      const qs = new URLSearchParams();
      if (search) qs.set("search", search);
      qs.set("page", String(page));
      qs.set("per_page", String(perPage));
      const res = await apiFetch<TaxRow[]>(`/api/taxes?${qs.toString()}`);
      setTaxes(res.data || []);
      setPagination(res.pagination || null);
    } catch (e: unknown) {
      toast.error(e instanceof Error ? e.message : tr("Failed to load taxes"));
    }
  }, [isAdmin, search, page, perPage, toast, tr]);

  useEffect(() => {
    load();
  }, [load]);

  const saveTax = async (e: React.FormEvent) => {
    e.preventDefault();
    setSaving(true);
    try {
      await apiFetch("/api/taxes", {
        method: "POST",
        body: JSON.stringify(taxForm),
      });
      toast.success(tr("Tax saved."));
      setTaxForm({ update_id: 0, title: "", tax: 0 });
      await load();
    } catch (e: unknown) {
      toast.error(e instanceof Error ? e.message : tr("Failed to save tax"));
    } finally {
      setSaving(false);
    }
  };

  const deleteTax = async (id: number) => {
    if (!confirm(tr("Delete this tax?"))) return;
    try {
      await apiFetch(`/api/taxes/${id}`, { method: "DELETE" });
      toast.success(tr("Tax deleted."));
      if (taxForm.update_id === id) {
        setTaxForm({ update_id: 0, title: "", tax: 0 });
      }
      await load();
    } catch (e: unknown) {
      toast.error(e instanceof Error ? e.message : tr("Failed to delete tax"));
    }
  };

  return (
    <AppShell title="Taxes" adminOnly>
      <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
        <form onSubmit={saveTax} className="card p-5 space-y-4 h-fit">
          <h3 className="text-sm font-semibold text-slate-900 dark:text-white">
            {taxForm.update_id ? tr("Edit Tax") : tr("Add Tax")}
          </h3>
          <div>
            <label className="label">{tr("Title")}</label>
            <input
              className="input"
              required
              value={taxForm.title}
              onChange={(e) => setTaxForm({ ...taxForm, title: e.target.value })}
              placeholder={tr("e.g. VAT 15%")}
            />
          </div>
          <div>
            <label className="label">{tr("Tax Percentage (%)")}</label>
            <NumberInput
              step="0.01"
              min="0"
              className="input"
              required
              value={taxForm.tax}
              onValueChange={(val) => setTaxForm({ ...taxForm, tax: val })}
            />
          </div>
          <div className="flex gap-2">
            <button type="submit" disabled={saving} className="btn-primary">
              {saving ? tr("Saving...") : taxForm.update_id ? tr("Update") : tr("Add")}
            </button>
            {taxForm.update_id > 0 && (
              <button
                type="button"
                onClick={() => setTaxForm({ update_id: 0, title: "", tax: 0 })}
                className="btn-secondary"
              >
                {tr("Cancel")}
              </button>
            )}
          </div>
        </form>

        <div className="space-y-3">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <input
              className="input w-56"
              placeholder={tr("Search")}
              value={search}
              onChange={(e) => {
                setSearch(e.target.value);
                setPage(1);
              }}
            />
          </div>

          <div className="card overflow-hidden">
            <table className="w-full text-sm text-left">
              <thead className="bg-slate-50 text-xs uppercase text-slate-500 border-b border-slate-200">
                <tr>
                  <th className="px-4 py-3">{tr("Title")}</th>
                  <th className="px-4 py-3">{tr("Rate")}</th>
                  <th className="px-4 py-3 text-right">{tr("Actions")}</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-100">
                {taxes.map((tx) => (
                  <tr key={tx.id} className="hover:bg-slate-50">
                    <td className="px-4 py-3 font-medium text-slate-900 dark:text-slate-100">{tx.title}</td>
                    <td className="px-4 py-3">{tx.tax}%</td>
                    <td className="px-4 py-3 text-right space-x-2">
                      <button
                        type="button"
                        onClick={() => setTaxForm({ update_id: tx.id, title: tx.title, tax: tx.tax })}
                        className="text-sky-600 hover:text-sky-700"
                        title={tr("Edit")}
                      >
                        <Edit2 className="w-4 h-4 inline" />
                      </button>
                      <button
                        type="button"
                        onClick={() => deleteTax(tx.id)}
                        className="text-rose-600 hover:text-rose-700"
                        title={tr("Delete")}
                      >
                        <Trash2 className="w-4 h-4 inline" />
                      </button>
                    </td>
                  </tr>
                ))}
                {taxes.length === 0 && (
                  <tr>
                    <td colSpan={3} className="px-4 py-8 text-center text-xs text-slate-400">
                      {tr("No taxes configured.")}
                    </td>
                  </tr>
                )}
              </tbody>
            </table>
          </div>

          <Pagination
            page={page}
            perPage={perPage}
            pagination={pagination}
            onPageChange={setPage}
            onPerPageChange={(next) => {
              setPerPage(next);
              setPage(1);
            }}
            tr={tr}
          />
        </div>
      </div>
    </AppShell>
  );
}
