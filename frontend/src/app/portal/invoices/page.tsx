"use client";

import React, { useEffect, useState, useCallback } from "react";
import Link from "next/link";
import { AppShell } from "@/components/AppShell";
import { useAuth } from "@/context/AuthContext";
import { useToast } from "@/context/ToastContext";
import { apiFetch, DEFAULT_PAGE_SIZE, formatCurrency, type PaginationMeta } from "@/lib/api";
import { Badge, Modal, NumberInput, Pagination, ExportExcelButton } from "@/components/UI";
import { Plus, Eye, FileDown, Edit2, Trash2, ArrowRightLeft } from "lucide-react";

interface BOQLineItem {
  section: string;
  category: string;
  description: string;
  unit: string;
  quantity: number;
  unit_cost?: number;
  markup_pct?: number;
  unit_price: number;
  line_total?: number;
}

interface CatalogProduct {
  id: number;
  name: string;
  unit: string;
  category: string;
  unit_cost: number;
  price: number;
}

interface InvoiceRow {
  id: number;
  invoice_id: string;
  to_id: number;
  to_user: string;
  project_id: number | null;
  project_title: string;
  title: string;
  items_id: number[];
  products_id: number[];
  tax_ids: number[];
  line_items: BOQLineItem[];
  overhead_pct: number;
  retention_pct: number;
  retention_amount: number;
  final_total: number;
  payable_total: number;
  paid_amount: number;
  balance_due: number;
  milestone_pct: number;
  source_estimate_id: number | null;
  note: string;
  status: number;
  status_label: string;
  invoice_date: string;
  due_date: string;
}

const EMPTY_LINE = (): BOQLineItem => ({
  section: "General",
  category: "Material",
  description: "",
  unit: "m³",
  quantity: 1,
  unit_cost: 0,
  markup_pct: 0,
  unit_price: 0,
});

export default function InvoicesPage() {
  const { isAdmin, isClient, general, tr } = useAuth();
  const toast = useToast();
  const [invoices, setInvoices] = useState<InvoiceRow[]>([]);
  const [clients, setClients] = useState<{ id: number; full_name: string }[]>([]);
  const [projects, setProjects] = useState<{ id: number; title: string; budget: number }[]>([]);
  const [products, setProducts] = useState<CatalogProduct[]>([]);
  const [taxes, setTaxes] = useState<{ id: number; title: string; tax: number }[]>([]);

  const [statusFilter, setStatusFilter] = useState("none");
  const [clientFilter, setClientFilter] = useState("");
  const [projectFilter, setProjectFilter] = useState("");
  const [fromDate, setFromDate] = useState("");
  const [toDate, setToDate] = useState("");
  const [search, setSearch] = useState("");
  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(DEFAULT_PAGE_SIZE);
  const [pagination, setPagination] = useState<PaginationMeta | null>(null);
  const [modalOpen, setModalOpen] = useState(false);
  const [editingId, setEditingId] = useState<number | null>(null);
  const [form, setForm] = useState({
    title: "",
    project_id: 0,
    to_id: 0,
    invoice_date: new Date().toISOString().slice(0, 10),
    due_date: new Date().toISOString().slice(0, 10),
    status: 0,
    overhead_pct: 0,
    retention_pct: 0,
    items_id: [] as number[],
    products_id: [] as number[],
    line_items: [EMPTY_LINE()] as BOQLineItem[],
    tax: [] as number[],
    note: "",
    send_email_notification: false,
  });

  const buildFilterParams = useCallback(() => {
    const qs = new URLSearchParams();
    if (statusFilter !== "none") qs.set("status", statusFilter);
    if (clientFilter) qs.set("to_id", clientFilter);
    if (projectFilter) qs.set("project_id", projectFilter);
    if (fromDate) qs.set("from", fromDate);
    if (toDate) qs.set("to", toDate);
    if (search) qs.set("search", search);
    return qs;
  }, [statusFilter, clientFilter, projectFilter, fromDate, toDate, search]);

  const load = useCallback(async () => {
    if (!isAdmin && !isClient) return;
    const qs = buildFilterParams();
    qs.set("page", String(page));
    qs.set("per_page", String(perPage));

    const [iRes, cRes, pRes, prRes, txRes] = await Promise.all([
      apiFetch<InvoiceRow[]>(`/api/invoices?${qs.toString()}`),
      isAdmin ? apiFetch<{ id: number; full_name: string }[]>("/api/users/clients?all=1").catch(() => ({ data: [] })) : Promise.resolve({ data: [] }),
      isAdmin ? apiFetch<{ id: number; title: string; budget: number }[]>("/api/projects?all=1").catch(() => ({ data: [] })) : Promise.resolve({ data: [] }),
      isAdmin ? apiFetch<CatalogProduct[]>("/api/products?all=1").catch(() => ({ data: [] })) : Promise.resolve({ data: [] }),
      isAdmin ? apiFetch<{ id: number; title: string; tax: number }[]>("/api/taxes?all=1").catch(() => ({ data: [] })) : Promise.resolve({ data: [] }),
    ]);
    setInvoices(iRes.data || []);
    setPagination(iRes.pagination || null);
    setClients(cRes.data || []);
    setProjects(pRes.data || []);
    setProducts(prRes.data || []);
    setTaxes(txRes.data || []);
  }, [isAdmin, isClient, buildFilterParams, page, perPage]);

  useEffect(() => {
    load();
  }, [load]);

  const toggleID = (field: "items_id" | "products_id" | "tax", id: number) => {
    setForm((prev) => ({
      ...prev,
      [field]: prev[field].includes(id) ? prev[field].filter((x) => x !== id) : [...prev[field], id],
    }));
  };

  const updateLine = (idx: number, patch: Partial<BOQLineItem>) => {
    setForm((prev) => {
      const next = [...prev.line_items];
      next[idx] = { ...next[idx], ...patch };
      return { ...prev, line_items: next };
    });
  };

  const addCatalogLine = (prodId: number) => {
    const prod = products.find((p) => p.id === prodId);
    if (!prod) return;
    setForm((prev) => {
      const cleaned = prev.line_items.filter((li) => li.description.trim() !== "" || li.unit_price > 0);
      return {
        ...prev,
        line_items: [
          ...cleaned,
          {
            section: "Works",
            category: prod.category || "Material",
            description: prod.name,
            unit: prod.unit || "pcs",
            quantity: 1,
            unit_cost: prod.unit_cost || 0,
            markup_pct: 0,
            unit_price: prod.price || 0,
          },
        ],
      };
    });
  };

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      const cleanedLines = form.line_items.filter((li) => li.description.trim() !== "" || Number(li.unit_price) > 0);
      const payload = {
        ...form,
        project_id: form.project_id > 0 ? form.project_id : null,
        line_items: cleanedLines,
      };
      if (editingId) {
        await apiFetch("/api/invoices", { method: "PUT", body: JSON.stringify({ ...payload, update_id: editingId }) });
        toast.success(tr("Invoice updated successfully."));
      } else {
        await apiFetch("/api/invoices", { method: "POST", body: JSON.stringify(payload) });
        toast.success(tr("Invoice created successfully."));
      }
      setModalOpen(false);
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : tr("Failed to save invoice"));
    }
  };

  const convert = async (id: number) => {
    if (!confirm("Convert this invoice to an estimate?")) return;
    try {
      await apiFetch(`/api/invoices/${id}/convert`, { method: "POST" });
      toast.success(tr("Invoice converted to estimate."));
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : tr("Conversion failed"));
    }
  };

  const del = async (id: number) => {
    if (!confirm("Delete this invoice?")) return;
    await apiFetch(`/api/invoices/${id}`, { method: "DELETE" });
    await load();
  };

  const sym = general.currency_symbol || "Br ";

  const boqSubtotal = form.line_items.reduce((s, li) => s + Number(li.quantity || 0) * Number(li.unit_price || 0), 0);
  const legacySubtotal =
    form.items_id.reduce((s, pid) => s + (projects.find((p) => p.id === pid)?.budget || 0), 0) +
    form.products_id.reduce((s, prid) => s + (products.find((p) => p.id === prid)?.price || 0), 0);
  const previewBase = boqSubtotal + legacySubtotal;
  const previewOverhead = previewBase * (Number(form.overhead_pct || 0) / 100);
  const previewTaxPct = form.tax.reduce((s, tid) => s + (taxes.find((t) => t.id === tid)?.tax || 0), 0);
  const previewGross = (previewBase + previewOverhead) * (1 + previewTaxPct / 100);
  const previewRetention = previewGross * (Number(form.retention_pct || 0) / 100);
  const previewPayable = previewGross - previewRetention;

  return (
    <AppShell title="Invoices" adminOrClientOnly>
      <div className="space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex flex-wrap items-center gap-2">
            <input
              className="input w-48"
              placeholder={tr("Search invoices...")}
              value={search}
              onChange={(e) => { setSearch(e.target.value); setPage(1); }}
            />
            <select className="input w-40" value={statusFilter} onChange={(e) => { setStatusFilter(e.target.value); setPage(1); }}>
              <option value="none">{tr("All Statuses")}</option>
              <option value="0">{tr("Due / Partial")}</option>
              <option value="1">{tr("Paid")}</option>
              <option value="2">{tr("Overdue")}</option>
            </select>
            {isAdmin && (
              <>
                <select className="input w-40" value={clientFilter} onChange={(e) => { setClientFilter(e.target.value); setPage(1); }}>
                  <option value="">{tr("All Clients")}</option>
                  {clients.map((c) => <option key={c.id} value={c.id}>{c.full_name}</option>)}
                </select>
                <select className="input w-40" value={projectFilter} onChange={(e) => { setProjectFilter(e.target.value); setPage(1); }}>
                  <option value="">{tr("All Projects")}</option>
                  {projects.map((p) => <option key={p.id} value={p.id}>{p.title}</option>)}
                </select>
              </>
            )}
            <input type="date" className="input w-36" value={fromDate} onChange={(e) => { setFromDate(e.target.value); setPage(1); }} title={tr("From")} />
            <input type="date" className="input w-36" value={toDate} onChange={(e) => { setToDate(e.target.value); setPage(1); }} title={tr("To")} />
          </div>
          <div className="flex items-center gap-2 shrink-0">
            <ExportExcelButton endpoint="/api/invoices/export" params={buildFilterParams} />
            {isAdmin && (
              <button
                onClick={() => {
                  setEditingId(null);
                  setForm({
                    title: "",
                    project_id: 0,
                    to_id: clients[0]?.id || 0,
                    invoice_date: new Date().toISOString().slice(0, 10),
                    due_date: new Date().toISOString().slice(0, 10),
                    status: 0,
                    overhead_pct: 0,
                    retention_pct: 0,
                    items_id: [],
                    products_id: [],
                    line_items: [EMPTY_LINE()],
                    tax: [],
                    note: "",
                    send_email_notification: false,
                  });
                  setModalOpen(true);
                }}
                className="btn-primary"
              >
                <Plus className="w-4 h-4" /> {tr("Create Invoice")}
              </button>
            )}
          </div>
        </div>

        <div className="card overflow-x-auto">
          <table className="w-full text-sm text-left">
            <thead className="bg-slate-50 dark:bg-slate-800/60 text-xs uppercase text-slate-500 border-b border-slate-200 dark:border-slate-800">
              <tr>
                <th className="px-4 py-3">{tr("Invoice")}</th>
                <th className="px-4 py-3">{tr("Client / Project")}</th>
                <th className="px-4 py-3">{tr("Dates")}</th>
                <th className="px-4 py-3">{tr("Payable")}</th>
                <th className="px-4 py-3">{tr("Paid / Due")}</th>
                <th className="px-4 py-3">{tr("Status")}</th>
                <th className="px-4 py-3 text-right">{tr("Actions")}</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100 dark:divide-slate-800">
              {invoices.map((inv) => {
                const payable = inv.payable_total > 0 ? inv.payable_total : inv.final_total;
                const dueAmt = inv.balance_due >= 0 ? inv.balance_due : Math.max(0, payable - (inv.paid_amount || 0));
                return (
                <tr key={inv.id} className="hover:bg-slate-50 dark:hover:bg-slate-800/40">
                  <td className="px-4 py-3">
                    <Link href={`/portal/invoices/${inv.id}`} className="text-primary font-semibold hover:underline">
                      {inv.invoice_id}
                    </Link>
                    {inv.title && <div className="text-xs text-slate-600 dark:text-slate-300 mt-0.5">{inv.title}</div>}
                    {inv.milestone_pct > 0 && (
                      <div className="text-[11px] text-sky-600 dark:text-sky-400">IPC {inv.milestone_pct}%</div>
                    )}
                  </td>
                  <td className="px-4 py-3">
                    <div className="font-medium">{inv.to_user}</div>
                    {inv.project_title && <div className="text-xs text-slate-400">{inv.project_title}</div>}
                  </td>
                  <td className="px-4 py-3 text-xs">
                    <div>{inv.invoice_date}</div>
                    <div className="text-slate-400">{tr("Due")}: {inv.due_date}</div>
                  </td>
                  <td className="px-4 py-3">
                    <div className="font-semibold">{formatCurrency(payable, sym)}</div>
                    {inv.retention_amount > 0 && (
                      <div className="text-[11px] text-amber-600 dark:text-amber-400">
                        {tr("Ret")}: -{formatCurrency(inv.retention_amount, sym)} ({inv.retention_pct}%)
                      </div>
                    )}
                  </td>
                  <td className="px-4 py-3 text-xs">
                    <div className="text-emerald-600 dark:text-emerald-400 font-medium">{tr("Paid")}: {formatCurrency(inv.paid_amount || 0, sym)}</div>
                    <div className="text-slate-500">{tr("Due")}: {formatCurrency(dueAmt, sym)}</div>
                  </td>
                  <td className="px-4 py-3">
                    <Badge variant={inv.status === 1 ? "success" : inv.status_label === "Partial" ? "info" : inv.status === 0 ? "warning" : "danger"}>
                      {tr(inv.status_label)}
                    </Badge>
                  </td>
                  <td className="px-4 py-3 text-right space-x-2">
                    <Link href={`/portal/invoices/${inv.id}`} className="text-slate-600 dark:text-slate-300 hover:text-primary" title={tr("View")}>
                      <Eye className="w-4 h-4 inline" />
                    </Link>
                    <a href={`/api/invoices/${inv.id}/pdf`} target="_blank" rel="noreferrer" className="text-slate-600 dark:text-slate-300 hover:text-primary" title="PDF">
                      <FileDown className="w-4 h-4 inline" />
                    </a>
                    {isAdmin && (
                      <>
                        <button
                          onClick={() => {
                            setEditingId(inv.id);
                            setForm({
                              title: inv.title || "",
                              project_id: inv.project_id || 0,
                              to_id: inv.to_id,
                              invoice_date: inv.invoice_date,
                              due_date: inv.due_date,
                              status: inv.status,
                              overhead_pct: inv.overhead_pct || 0,
                              retention_pct: inv.retention_pct || 0,
                              items_id: inv.items_id || [],
                              products_id: inv.products_id || [],
                              line_items: inv.line_items?.length ? inv.line_items : [EMPTY_LINE()],
                              tax: inv.tax_ids || [],
                              note: inv.note,
                              send_email_notification: false,
                            });
                            setModalOpen(true);
                          }}
                          className="text-sky-600"
                        >
                          <Edit2 className="w-4 h-4 inline" />
                        </button>
                        <button onClick={() => convert(inv.id)} className="text-amber-600" title="Convert to Estimate">
                          <ArrowRightLeft className="w-4 h-4 inline" />
                        </button>
                        <button onClick={() => del(inv.id)} className="text-rose-600">
                          <Trash2 className="w-4 h-4 inline" />
                        </button>
                      </>
                    )}
                  </td>
                </tr>
                );
              })}
            </tbody>
          </table>
          {invoices.length === 0 && <div className="p-8 text-center text-sm text-slate-400">{tr("No invoices found.")}</div>}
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

      <Modal open={modalOpen} onClose={() => setModalOpen(false)} title={editingId ? tr("Edit Invoice") : tr("New Invoice")} maxWidth="max-w-4xl">
        <form onSubmit={submit} className="space-y-4">
          <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
            <div className="sm:col-span-2">
              <label className="label">{tr("Invoice Title / Milestone")}</label>
              <input className="input" value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} placeholder={tr("e.g. IPC #1 — Substructure Progress")} />
            </div>
            <div>
              <label className="label">{tr("Linked Project (Optional)")}</label>
              <select className="input" value={form.project_id} onChange={(e) => setForm({ ...form, project_id: Number(e.target.value) })}>
                <option value={0}>{tr("None")}</option>
                {projects.map((p) => <option key={p.id} value={p.id}>{p.title}</option>)}
              </select>
            </div>
            <div>
              <label className="label">{tr("Client")}</label>
              <select className="input" required value={form.to_id} onChange={(e) => setForm({ ...form, to_id: Number(e.target.value) })}>
                <option value={0}>{tr("Select Client")}</option>
                {clients.map((c) => <option key={c.id} value={c.id}>{c.full_name}</option>)}
              </select>
            </div>
            <div>
              <label className="label">{tr("Status")}</label>
              <select className="input" value={form.status} onChange={(e) => setForm({ ...form, status: Number(e.target.value) })}>
                <option value={0}>{tr("Due")}</option>
                <option value={1}>{tr("Paid")}</option>
                <option value={2}>{tr("Overdue")}</option>
              </select>
            </div>
            <div>
              <label className="label">{tr("Insert From Catalog")}</label>
              <select
                className="input"
                value=""
                onChange={(e) => {
                  const id = Number(e.target.value);
                  if (id > 0) addCatalogLine(id);
                }}
              >
                <option value="">{tr("+ Quick Add Rate Item...")}</option>
                {products.map((p) => (
                  <option key={p.id} value={p.id}>{p.name} ({p.unit || tr("pcs")} @ {formatCurrency(p.price, sym)})</option>
                ))}
              </select>
            </div>
            <div>
              <label className="label">{tr("Invoice Date")}</label>
              <input type="date" className="input" required value={form.invoice_date} onChange={(e) => setForm({ ...form, invoice_date: e.target.value })} />
            </div>
            <div>
              <label className="label">{tr("Due Date")}</label>
              <input type="date" className="input" required value={form.due_date} onChange={(e) => setForm({ ...form, due_date: e.target.value })} />
            </div>
            <div className="grid grid-cols-2 gap-2">
              <div>
                <label className="label">{tr("Overhead")} %</label>
                <NumberInput min="0" step="0.01" className="input" value={form.overhead_pct} onValueChange={(val) => setForm({ ...form, overhead_pct: val })} />
              </div>
              <div>
                <label className="label">{tr("Retention")} %</label>
                <NumberInput min="0" step="0.01" className="input" value={form.retention_pct} onValueChange={(val) => setForm({ ...form, retention_pct: val })} />
              </div>
            </div>
          </div>

          <div className="space-y-2">
            <div className="flex items-center justify-between">
              <label className="label mb-0">{tr("Billable Line Items")}</label>
              <button
                type="button"
                onClick={() => setForm({ ...form, line_items: [...form.line_items, EMPTY_LINE()] })}
                className="btn-secondary text-xs py-1 px-2.5"
              >
                <Plus className="w-3.5 h-3.5" /> {tr("Add Row")}
              </button>
            </div>
            <div className="overflow-x-auto border border-slate-200 dark:border-slate-700 rounded-lg">
              <table className="w-full text-xs">
                <thead className="bg-slate-50 dark:bg-slate-800/60 text-slate-500 uppercase border-b border-slate-200 dark:border-slate-700">
                  <tr>
                    <th className="px-2 py-2">{tr("Section")}</th>
                    <th className="px-2 py-2">{tr("Category")}</th>
                    <th className="px-2 py-2">{tr("Description")}</th>
                    <th className="px-2 py-2 w-16">{tr("Qty")}</th>
                    <th className="px-2 py-2 w-20">{tr("Unit")}</th>
                    <th className="px-2 py-2 w-24">{tr("Rate")}</th>
                    <th className="px-2 py-2 w-24 text-right">{tr("Line Total")}</th>
                    <th className="px-2 py-2 w-8"></th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-100 dark:divide-slate-800">
                  {form.line_items.map((li, idx) => (
                    <tr key={idx}>
                      <td className="p-1.5">
                        <input className="input py-1 px-2 text-xs" value={li.section} onChange={(e) => updateLine(idx, { section: e.target.value })} placeholder={tr("Substructure")} />
                      </td>
                      <td className="p-1.5">
                        <select className="input py-1 px-2 text-xs" value={li.category} onChange={(e) => updateLine(idx, { category: e.target.value })}>
                          <option value="Material">{tr("Material")}</option>
                          <option value="Labor">{tr("Labor")}</option>
                          <option value="Equipment">{tr("Equipment")}</option>
                          <option value="Subcontractor">{tr("Subcontractor")}</option>
                          <option value="Other">{tr("Other")}</option>
                        </select>
                      </td>
                      <td className="p-1.5">
                        <input className="input py-1 px-2 text-xs" value={li.description} onChange={(e) => updateLine(idx, { description: e.target.value })} placeholder={tr("Work item / milestone")} />
                      </td>
                      <td className="p-1.5">
                        <NumberInput min="0" step="0.01" className="input py-1 px-2 text-xs" value={li.quantity} onValueChange={(val) => updateLine(idx, { quantity: val })} />
                      </td>
                      <td className="p-1.5">
                        <input className="input py-1 px-2 text-xs" value={li.unit} onChange={(e) => updateLine(idx, { unit: e.target.value })} placeholder="m³" />
                      </td>
                      <td className="p-1.5">
                        <NumberInput min="0" step="0.01" className="input py-1 px-2 text-xs" value={li.unit_price} onValueChange={(val) => updateLine(idx, { unit_price: val })} />
                      </td>
                      <td className="p-1.5 text-right font-medium">
                        {formatCurrency(Number(li.quantity || 0) * Number(li.unit_price || 0), sym)}
                      </td>
                      <td className="p-1.5 text-center">
                        {form.line_items.length > 1 && (
                          <button
                            type="button"
                            onClick={() => setForm({ ...form, line_items: form.line_items.filter((_, i) => i !== idx) })}
                            className="text-rose-500 hover:text-rose-700"
                          >
                            <Trash2 className="w-3.5 h-3.5" />
                          </button>
                        )}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>

          <div className="grid grid-cols-2 sm:grid-cols-4 gap-3 p-3 rounded-lg bg-slate-50 dark:bg-slate-800/50 text-xs">
            <div>
              <div className="text-slate-400">{tr("Subtotal + Overhead")}</div>
              <div className="font-semibold text-sm">{formatCurrency(previewBase + previewOverhead, sym)}</div>
            </div>
            <div>
              <div className="text-slate-400">{tr("Gross w/ Tax")}</div>
              <div className="font-semibold text-sm">{formatCurrency(previewGross, sym)}</div>
            </div>
            <div>
              <div className="text-slate-400">{tr("Retention")} ({form.retention_pct}%)</div>
              <div className="font-semibold text-sm text-amber-600 dark:text-amber-400">-{formatCurrency(previewRetention, sym)}</div>
            </div>
            <div>
              <div className="text-slate-400">{tr("Net Payable")}</div>
              <div className="font-bold text-sm text-primary">{formatCurrency(previewPayable, sym)}</div>
            </div>
          </div>

          <details className="text-xs border border-slate-200 dark:border-slate-700 rounded-lg p-3">
            <summary className="cursor-pointer font-medium text-slate-600 dark:text-slate-300">
              {tr("Optional: Link Whole Projects / Rate Catalog Checkboxes")}
            </summary>
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3 mt-3">
              <div>
                <label className="label">{tr("Projects (Items)")}</label>
                <div className="max-h-28 overflow-y-auto border border-slate-200 dark:border-slate-700 rounded-lg p-2 space-y-1">
                  {projects.map((p) => (
                    <label key={p.id} className="flex items-center justify-between text-xs">
                      <span className="flex items-center gap-1.5">
                        <input type="checkbox" checked={form.items_id.includes(p.id)} onChange={() => toggleID("items_id", p.id)} />
                        {p.title}
                      </span>
                      <span className="text-slate-400">{formatCurrency(p.budget, sym)}</span>
                    </label>
                  ))}
                </div>
              </div>
              <div>
                <label className="label">{tr("Rate Catalog Items")}</label>
                <div className="max-h-28 overflow-y-auto border border-slate-200 dark:border-slate-700 rounded-lg p-2 space-y-1">
                  {products.map((pr) => (
                    <label key={pr.id} className="flex items-center justify-between text-xs">
                      <span className="flex items-center gap-1.5">
                        <input type="checkbox" checked={form.products_id.includes(pr.id)} onChange={() => toggleID("products_id", pr.id)} />
                        {pr.name}
                      </span>
                      <span className="text-slate-400">{formatCurrency(pr.price, sym)}</span>
                    </label>
                  ))}
                </div>
              </div>
            </div>
          </details>

          <div>
            <label className="label">{tr("Taxes")}</label>
            <div className="flex flex-wrap gap-3">
              {taxes.map((tx) => (
                <label key={tx.id} className="flex items-center gap-1.5 text-xs">
                  <input type="checkbox" checked={form.tax.includes(tx.id)} onChange={() => toggleID("tax", tx.id)} />
                  {tx.title} ({tx.tax}%)
                </label>
              ))}
            </div>
          </div>

          <div>
            <label className="label">{tr("Note")}</label>
            <textarea className="input" rows={2} value={form.note} onChange={(e) => setForm({ ...form, note: e.target.value })} />
          </div>

          {!editingId && (
            <label className="flex items-center gap-2 text-xs text-slate-600">
              <input type="checkbox" checked={form.send_email_notification} onChange={(e) => setForm({ ...form, send_email_notification: e.target.checked })} />
              {tr("Send invoice email notification to client")}
            </label>
          )}

          <div className="flex justify-end gap-2">
            <button type="button" onClick={() => setModalOpen(false)} className="btn-secondary">{tr("Cancel")}</button>
            <button type="submit" className="btn-primary">{editingId ? tr("Update") : tr("Create")}</button>
          </div>
        </form>
      </Modal>
    </AppShell>
  );
}
