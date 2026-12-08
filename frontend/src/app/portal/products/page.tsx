"use client";

import React, { useEffect, useState, useCallback } from "react";
import { AppShell } from "@/components/AppShell";
import { useAuth } from "@/context/AuthContext";
import { apiFetch, DEFAULT_PAGE_SIZE, formatCurrency, type PaginationMeta } from "@/lib/api";
import { Modal, NumberInput, Pagination, ExportExcelButton } from "@/components/UI";
import { Plus, Edit2, Trash2 } from "lucide-react";

interface Product {
  id: number;
  name: string;
  unit: string;
  category: string;
  unit_cost: number;
  price: number;
}

const CATEGORIES = ["Material", "Labor", "Equipment", "Subcontractor", "Other"];
const UNITS = ["pcs", "m³", "m²", "m", "kg", "ton", "bags", "days", "hr", "ls"];

export default function ProductsPage() {
  const { isAdmin, general, tr } = useAuth();
  const [products, setProducts] = useState<Product[]>([]);
  const [search, setSearch] = useState("");
  const [categoryFilter, setCategoryFilter] = useState("");
  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(DEFAULT_PAGE_SIZE);
  const [pagination, setPagination] = useState<PaginationMeta | null>(null);
  const [modalOpen, setModalOpen] = useState(false);
  const [editingId, setEditingId] = useState<number | null>(null);
  const [form, setForm] = useState({ name: "", unit: "pcs", category: "Material", unit_cost: 0, price: 0 });

  const buildFilterParams = useCallback(() => {
    const qs = new URLSearchParams();
    if (search) qs.set("search", search);
    if (categoryFilter) qs.set("category", categoryFilter);
    return qs;
  }, [search, categoryFilter]);

  const load = useCallback(async () => {
    if (!isAdmin) return;
    const qs = buildFilterParams();
    qs.set("page", String(page));
    qs.set("per_page", String(perPage));
    const res = await apiFetch<Product[]>(`/api/products?${qs.toString()}`);
    setProducts(res.data || []);
    setPagination(res.pagination || null);
  }, [isAdmin, buildFilterParams, page, perPage]);

  useEffect(() => {
    load();
  }, [load]);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (editingId) {
      await apiFetch("/api/products", { method: "PUT", body: JSON.stringify({ ...form, update_id: editingId }) });
    } else {
      await apiFetch("/api/products", { method: "POST", body: JSON.stringify(form) });
    }
    setModalOpen(false);
    await load();
  };

  const del = async (id: number) => {
    if (!confirm("Delete this product?")) return;
    await apiFetch(`/api/products/${id}`, { method: "DELETE" });
    await load();
  };

  const sym = general.currency_symbol || "Br ";

  return (
    <AppShell title="Products / Rate Catalog" adminOnly>
      <div className="space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex flex-wrap items-center gap-2">
            <input className="input w-56" placeholder={tr("Search products...")} value={search} onChange={(e) => { setSearch(e.target.value); setPage(1); }} />
            <select className="input w-44" value={categoryFilter} onChange={(e) => { setCategoryFilter(e.target.value); setPage(1); }}>
              <option value="">{tr("All Categories")}</option>
              {CATEGORIES.map((c) => <option key={c} value={c}>{tr(c)}</option>)}
            </select>
          </div>
          <div className="flex items-center gap-2 shrink-0">
            <ExportExcelButton endpoint="/api/products/export" params={buildFilterParams} />
            <button
              onClick={() => {
                setEditingId(null);
                setForm({ name: "", unit: "pcs", category: "Material", unit_cost: 0, price: 0 });
                setModalOpen(true);
              }}
              className="btn-primary"
            >
              <Plus className="w-4 h-4" /> {tr("Add Rate Item")}
            </button>
          </div>
        </div>

        <div className="card overflow-x-auto">
          <table className="w-full text-sm text-left">
            <thead className="bg-slate-50 text-xs uppercase text-slate-500 border-b border-slate-200">
              <tr>
                <th className="px-4 py-3">ID</th>
                <th className="px-4 py-3">{tr("Work / Material Item")}</th>
                <th className="px-4 py-3">{tr("Category")}</th>
                <th className="px-4 py-3">{tr("Unit")}</th>
                <th className="px-4 py-3">{tr("Internal Cost")}</th>
                <th className="px-4 py-3">{tr("Client Rate")}</th>
                <th className="px-4 py-3 text-right">{tr("Actions")}</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {products.map((p) => (
                <tr key={p.id} className="hover:bg-slate-50">
                  <td className="px-4 py-3 text-slate-500">#{p.id}</td>
                  <td className="px-4 py-3 font-medium">{p.name}</td>
                  <td className="px-4 py-3 text-xs">{tr(p.category || "Material")}</td>
                  <td className="px-4 py-3 text-xs">{p.unit || "pcs"}</td>
                  <td className="px-4 py-3 text-slate-500">{formatCurrency(p.unit_cost || 0, sym)}</td>
                  <td className="px-4 py-3 font-semibold">{formatCurrency(p.price, sym)}</td>
                  <td className="px-4 py-3 text-right space-x-2">
                    <button
                      onClick={() => {
                        setEditingId(p.id);
                        setForm({ name: p.name, unit: p.unit || "pcs", category: p.category || "Material", unit_cost: p.unit_cost || 0, price: p.price });
                        setModalOpen(true);
                      }}
                      className="text-sky-600"
                    >
                      <Edit2 className="w-4 h-4 inline" />
                    </button>
                    <button onClick={() => del(p.id)} className="text-rose-600">
                      <Trash2 className="w-4 h-4 inline" />
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          {products.length === 0 && <div className="p-8 text-center text-sm text-slate-400">{tr("No items found.")}</div>}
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

      <Modal open={modalOpen} onClose={() => setModalOpen(false)} title={editingId ? tr("Edit Catalog Item") : tr("New Catalog Item")}>
        <form onSubmit={submit} className="space-y-4">
          <div>
            <label className="label">{tr("Item / Work Description")}</label>
            <input className="input" required value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} placeholder="e.g. C25 Reinforced Concrete" />
          </div>
          <div className="grid grid-cols-2 gap-3">
            <div>
              <label className="label">{tr("Category")}</label>
              <select className="input" value={form.category} onChange={(e) => setForm({ ...form, category: e.target.value })}>
                {CATEGORIES.map((c) => <option key={c} value={c}>{tr(c)}</option>)}
              </select>
            </div>
            <div>
              <label className="label">{tr("Unit of Measure")}</label>
              <select className="input" value={form.unit} onChange={(e) => setForm({ ...form, unit: e.target.value })}>
                {UNITS.map((u) => <option key={u} value={u}>{u}</option>)}
              </select>
            </div>
            <div>
              <label className="label">{tr("Internal Cost")} / {tr("Unit")} ({sym})</label>
              <NumberInput min="0" step="0.01" className="input" value={form.unit_cost} onValueChange={(val) => setForm({ ...form, unit_cost: val })} />
            </div>
            <div>
              <label className="label">{tr("Client Rate")} / {tr("Unit")} ({sym})</label>
              <NumberInput min="0" step="0.01" className="input" required value={form.price} onValueChange={(val) => setForm({ ...form, price: val })} />
            </div>
          </div>
          <div className="flex justify-end gap-2">
            <button type="button" onClick={() => setModalOpen(false)} className="btn-secondary">{tr("Cancel")}</button>
            <button type="submit" className="btn-primary">{editingId ? tr("Update") : tr("Create")}</button>
          </div>
        </form>
      </Modal>
    </AppShell>
  );
}
