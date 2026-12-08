"use client";

import React, { useEffect, useState, useCallback } from "react";
import Link from "next/link";
import { AppShell } from "@/components/AppShell";
import { useAuth } from "@/context/AuthContext";
import { useToast } from "@/context/ToastContext";
import { apiFetch, DEFAULT_PAGE_SIZE, formatCurrency, type PaginationMeta } from "@/lib/api";
import { Badge, Modal, NumberInput, Pagination, ExportExcelButton } from "@/components/UI";
import { Plus, Eye, FileDown, Edit2, Trash2, ArrowRightLeft, Share2, ExternalLink } from "lucide-react";

interface BOQLineItem {
  section: string;
  category: string;
  description: string;
  unit: string;
  quantity: number;
  unit_cost: number;
  markup_pct: number;
  unit_price: number;
  line_cost?: number;
  line_total?: number;
}

interface EstimateRow {
  id: number;
  estimate_id: string;
  to_id: number;
  to_user: string;
  lead_id: number | null;
  lead_company?: string;
  lead_email?: string;
  share_token?: string;
  lead_note?: string;
  project_id: number | null;
  project_title: string;
  title: string;
  products_id: number[];
  tax_ids: number[];
  line_items: BOQLineItem[];
  overhead_pct: number;
  amount: number;
  final_total: number;
  internal_cost: number;
  estimated_profit: number;
  margin_pct: number;
  note: string;
  status: number;
  status_label: string;
  estimate_date: string;
  due_date: string;
}

interface CatalogProduct {
  id: number;
  name: string;
  unit: string;
  category: string;
  unit_cost: number;
  price: number;
}

const EMPTY_LINE = (): BOQLineItem => ({
  section: "Substructure",
  category: "Material",
  description: "",
  unit: "m³",
  quantity: 1,
  unit_cost: 0,
  markup_pct: 0,
  unit_price: 0,
});

export default function EstimatesPage() {
  const { isAdmin, isClient, hasPermission, general, tr } = useAuth();
  const toast = useToast();
  const canView = isAdmin || (!isClient && hasPermission("estimate_view"));
  const canCreate = isAdmin || hasPermission("estimate_create");
  const canEdit = isAdmin || hasPermission("estimate_edit");
  const canDelete = isAdmin || hasPermission("estimate_delete");

  const [estimates, setEstimates] = useState<EstimateRow[]>([]);
  const [clients, setClients] = useState<{ id: number; full_name: string }[]>([]);
  const [leads, setLeads] = useState<{ id: number; company: string; email: string; status: string }[]>([]);
  const [projects, setProjects] = useState<{ id: number; title: string }[]>([]);
  const [products, setProducts] = useState<CatalogProduct[]>([]);
  const [taxes, setTaxes] = useState<{ id: number; title: string; tax: number }[]>([]);

  const [modalOpen, setModalOpen] = useState(false);
  const [editingId, setEditingId] = useState<number | null>(null);
  const [form, setForm] = useState({
    title: "",
    recipient_type: "lead" as "lead" | "client",
    lead_id: 0,
    project_id: 0,
    to_id: 0,
    estimate_date: new Date().toISOString().slice(0, 10),
    due_date: new Date().toISOString().slice(0, 10),
    status: 1,
    overhead_pct: 0,
    products_id: [] as number[],
    line_items: [EMPTY_LINE()] as BOQLineItem[],
    tax: [] as number[],
    note: "",
    send_email_notification: false,
  });

  const [statusFilter, setStatusFilter] = useState("none");
  const [leadFilter, setLeadFilter] = useState("");
  const [clientFilter, setClientFilter] = useState("");
  const [projectFilter, setProjectFilter] = useState("");
  const [fromDate, setFromDate] = useState("");
  const [toDate, setToDate] = useState("");
  const [search, setSearch] = useState("");
  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(DEFAULT_PAGE_SIZE);
  const [pagination, setPagination] = useState<PaginationMeta | null>(null);

  useEffect(() => {
    if (typeof window === "undefined") return;
    const sp = new URLSearchParams(window.location.search);
    const lid = sp.get("lead_id");
    if (lid) setLeadFilter(lid);
  }, []);

  const buildFilterParams = useCallback(() => {
    const qs = new URLSearchParams();
    if (statusFilter !== "none") qs.set("status", statusFilter);
    if (leadFilter) qs.set("lead_id", leadFilter);
    if (clientFilter) qs.set("to_id", clientFilter);
    if (projectFilter) qs.set("project_id", projectFilter);
    if (fromDate) qs.set("from", fromDate);
    if (toDate) qs.set("to", toDate);
    if (search) qs.set("search", search);
    return qs;
  }, [statusFilter, leadFilter, clientFilter, projectFilter, fromDate, toDate, search]);

  const load = useCallback(async () => {
    if (!canView) return;
    const qs = buildFilterParams();
    qs.set("page", String(page));
    qs.set("per_page", String(perPage));

    const [eRes, cRes, lRes, pjRes, pRes, tRes] = await Promise.all([
      apiFetch<EstimateRow[]>(`/api/estimates?${qs.toString()}`),
      !isClient ? apiFetch<{ id: number; full_name: string }[]>("/api/users/clients?all=1").catch(() => ({ data: [] })) : Promise.resolve({ data: [] }),
      !isClient ? apiFetch<{ id: number; company: string; email: string; status: string }[]>("/api/leads?all=1").catch(() => ({ data: [] })) : Promise.resolve({ data: [] }),
      !isClient ? apiFetch<{ id: number; title: string }[]>("/api/projects?all=1").catch(() => ({ data: [] })) : Promise.resolve({ data: [] }),
      !isClient ? apiFetch<CatalogProduct[]>("/api/products?all=1").catch(() => ({ data: [] })) : Promise.resolve({ data: [] }),
      !isClient ? apiFetch<{ id: number; title: string; tax: number }[]>("/api/taxes?all=1").catch(() => ({ data: [] })) : Promise.resolve({ data: [] }),
    ]);
    setEstimates(eRes.data || []);
    setPagination(eRes.pagination || null);
    setClients(cRes.data || []);
    setLeads(lRes.data || []);
    setProjects(pjRes.data || []);
    setProducts(pRes.data || []);
    setTaxes(tRes.data || []);
  }, [canView, isClient, buildFilterParams, page, perPage]);

  useEffect(() => {
    load();
  }, [load]);

  const addCatalogLine = (prodId: number) => {
    const pr = products.find((x) => x.id === prodId);
    if (!pr) return;
    setForm((prev) => ({
      ...prev,
      line_items: [
        ...prev.line_items.filter((li) => li.description.trim() !== ""),
        {
          section: "General",
          category: pr.category || "Material",
          description: pr.name,
          unit: pr.unit || "pcs",
          quantity: 1,
          unit_cost: pr.unit_cost || 0,
          markup_pct: 0,
          unit_price: pr.price,
        },
      ],
    }));
  };

  const updateLine = (idx: number, patch: Partial<BOQLineItem>) => {
    setForm((prev) => ({
      ...prev,
      line_items: prev.line_items.map((item, i) => (i === idx ? { ...item, ...patch } : item)),
    }));
  };

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      const cleanedLines = form.line_items.filter((l) => l.description.trim() !== "");
      const payload = {
        title: form.title,
        project_id: form.project_id,
        to_id: form.recipient_type === "client" ? form.to_id : 0,
        lead_id: form.recipient_type === "lead" ? form.lead_id : 0,
        estimate_date: form.estimate_date,
        due_date: form.due_date,
        status: form.status,
        overhead_pct: form.overhead_pct,
        products_id: form.products_id,
        line_items: cleanedLines,
        tax: form.tax,
        note: form.note,
        send_email_notification: form.send_email_notification,
      };
      if (editingId) {
        await apiFetch("/api/estimates", { method: "PUT", body: JSON.stringify({ ...payload, update_id: editingId }) });
        toast.success(tr("Estimate updated successfully."));
      } else {
        await apiFetch("/api/estimates", { method: "POST", body: JSON.stringify(payload) });
        toast.success(tr("Estimate created successfully."));
      }
      setModalOpen(false);
      await load();
    } catch (err: unknown) {
      toast.error(err instanceof Error ? err.message : tr("Failed to save estimate"));
    }
  };

  const shareLink = async (id: number) => {
    try {
      const res = await apiFetch<{ share_token: string; share_url: string }>(`/api/estimates/${id}/share`, { method: "POST" });
      const tok = res.data?.share_token;
      const url = typeof window !== "undefined" && tok ? `${window.location.origin}/boq/${tok}` : res.data?.share_url || "";
      if (url && typeof navigator !== "undefined" && navigator.clipboard) {
        await navigator.clipboard.writeText(url).catch(() => {});
      }
      toast.success(tr("Shareable BOQ link copied to clipboard."));
      await load();
    } catch (err: unknown) {
      toast.error(err instanceof Error ? err.message : tr("Failed to generate share link"));
    }
  };

  const convert = async (id: number) => {
    if (!confirm("Convert this estimate 100% into an invoice?")) return;
    try {
      await apiFetch(`/api/estimates/${id}/convert`, { method: "POST" });
      toast.success(tr("Estimate converted to invoice."));
      await load();
    } catch (err: unknown) {
      toast.error(err instanceof Error ? err.message : tr("Conversion failed"));
    }
  };

  const del = async (id: number) => {
    if (!confirm("Delete this estimate?")) return;
    await apiFetch(`/api/estimates/${id}`, { method: "DELETE" });
    await load();
  };

  const sym = general.currency_symbol || "Br ";

  const liveLinesSubtotal = form.line_items.reduce((acc, l) => acc + (l.description.trim() ? l.quantity * l.unit_price : 0), 0);
  const liveLinesCost = form.line_items.reduce((acc, l) => acc + (l.description.trim() ? l.quantity * l.unit_cost : 0), 0);
  const liveLegacySubtotal = products.filter((p) => form.products_id.includes(p.id)).reduce((acc, p) => acc + p.price, 0);
  const liveSub = liveLinesSubtotal + liveLegacySubtotal;
  const liveOverhead = liveSub * (form.overhead_pct || 0) / 100;
  const livePreTaxQuote = liveSub + liveOverhead;
  const liveEstProfit = livePreTaxQuote - liveLinesCost;

  return (
    <AppShell title="Estimates / BOQ" permission="estimate_view">
      <div className="space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex flex-wrap items-center gap-2">
            <input
              className="input w-48"
              placeholder={tr("Search estimates...")}
              value={search}
              onChange={(e) => { setSearch(e.target.value); setPage(1); }}
            />
            <select className="input w-40" value={statusFilter} onChange={(e) => { setStatusFilter(e.target.value); setPage(1); }}>
              <option value="none">{tr("All Statuses")}</option>
              <option value="0">{tr("Draft")}</option>
              <option value="1">{tr("Sent")}</option>
              <option value="2">{tr("Accepted")}</option>
              <option value="3">{tr("Rejected")}</option>
            </select>
            <select className="input w-40" value={leadFilter} onChange={(e) => { setLeadFilter(e.target.value); setPage(1); }}>
              <option value="">{tr("All Leads")}</option>
              {leads.map((l) => <option key={l.id} value={l.id}>{l.company}</option>)}
            </select>
            <select className="input w-40" value={clientFilter} onChange={(e) => { setClientFilter(e.target.value); setPage(1); }}>
              <option value="">{tr("All Clients")}</option>
              {clients.map((c) => <option key={c.id} value={c.id}>{c.full_name}</option>)}
            </select>
            <select className="input w-40" value={projectFilter} onChange={(e) => { setProjectFilter(e.target.value); setPage(1); }}>
              <option value="">{tr("All Projects")}</option>
              {projects.map((p) => <option key={p.id} value={p.id}>{p.title}</option>)}
            </select>
            <input type="date" className="input w-36" value={fromDate} onChange={(e) => { setFromDate(e.target.value); setPage(1); }} title={tr("From")} />
            <input type="date" className="input w-36" value={toDate} onChange={(e) => { setToDate(e.target.value); setPage(1); }} title={tr("To")} />
          </div>

          <div className="flex items-center gap-2 shrink-0">
            <ExportExcelButton endpoint="/api/estimates/export" params={buildFilterParams} />
            {canCreate && (
              <button
                onClick={() => {
                  const defaultLeadId = leadFilter ? Number(leadFilter) : (leads[0]?.id || 0);
                  const useLead = defaultLeadId > 0 || clients.length === 0;
                  setEditingId(null);
                  setForm({
                    title: "",
                    recipient_type: useLead ? "lead" : "client",
                    lead_id: useLead ? defaultLeadId : 0,
                    project_id: 0,
                    to_id: useLead ? 0 : (clients[0]?.id || 0),
                    estimate_date: new Date().toISOString().slice(0, 10),
                    due_date: new Date().toISOString().slice(0, 10),
                    status: 1,
                    overhead_pct: 0,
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
                <Plus className="w-4 h-4" /> {tr("Create BOQ Estimate")}
              </button>
            )}
          </div>
        </div>

        <div className="card overflow-x-auto">
          <table className="w-full text-sm text-left">
            <thead className="bg-slate-50 text-xs uppercase text-slate-500 border-b border-slate-200">
              <tr>
                <th className="px-4 py-3">{tr("Estimate ID")}</th>
                <th className="px-4 py-3">{tr("Title / Project")}</th>
                <th className="px-4 py-3">{tr("Lead / Client")}</th>
                <th className="px-4 py-3">{tr("Due Date")}</th>
                <th className="px-4 py-3">{tr("Est. Cost / Profit")}</th>
                <th className="px-4 py-3">{tr("Client Total")}</th>
                <th className="px-4 py-3">{tr("Status")}</th>
                <th className="px-4 py-3 text-right">{tr("Actions")}</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-slate-100">
              {estimates.map((est) => (
                <tr key={est.id} className="hover:bg-slate-50">
                  <td className="px-4 py-3 font-medium">
                    <Link href={`/portal/estimates/${est.id}`} className="text-primary hover:underline">
                      {est.estimate_id}
                    </Link>
                  </td>
                  <td className="px-4 py-3">
                    <div className="font-medium">{est.title || tr("BOQ Quotation")}</div>
                    {est.project_title && <div className="text-xs text-slate-500">{tr("Project")}: {est.project_title}</div>}
                    {est.lead_note && <div className="text-xs text-amber-600 dark:text-amber-400 mt-0.5 line-clamp-1">{tr("Lead Note")}: {est.lead_note}</div>}
                  </td>
                  <td className="px-4 py-3">
                    <div className="font-medium">{est.to_user}</div>
                    <div className="text-[11px] text-slate-400">
                      {est.lead_id ? tr("Lead (Pre-Contract)") : tr("Client")}
                    </div>
                  </td>
                  <td className="px-4 py-3 text-xs">{est.due_date}</td>
                  <td className="px-4 py-3 text-xs">
                    <div>{tr("Cost")}: {formatCurrency(est.internal_cost || 0, sym)}</div>
                    <div className={est.estimated_profit >= 0 ? "text-emerald-600 font-semibold" : "text-rose-600 font-semibold"}>
                      {tr("Profit")}: {formatCurrency(est.estimated_profit || 0, sym)} ({est.margin_pct || 0}%)
                    </div>
                  </td>
                  <td className="px-4 py-3 font-semibold">{formatCurrency(est.final_total, sym)}</td>
                  <td className="px-4 py-3">
                    <Badge variant={est.status === 2 ? "success" : est.status === 3 ? "danger" : "info"}>
                      {tr(est.status_label)}
                    </Badge>
                  </td>
                  <td className="px-4 py-3 text-right space-x-2 whitespace-nowrap">
                    <button onClick={() => shareLink(est.id)} className="text-emerald-600 hover:text-emerald-700" title={tr("Copy Share Link for Lead")}>
                      <Share2 className="w-4 h-4 inline" />
                    </button>
                    {est.share_token && (
                      <Link href={`/boq/${est.share_token}`} target="_blank" className="text-indigo-600 hover:text-indigo-700" title={tr("Open Shared BOQ")}>
                        <ExternalLink className="w-4 h-4 inline" />
                      </Link>
                    )}
                    <Link href={`/portal/estimates/${est.id}`} className="text-slate-600 hover:text-primary" title={tr("View")}><Eye className="w-4 h-4 inline" /></Link>
                    <a href={`/api/estimates/${est.id}/pdf`} target="_blank" rel="noreferrer" className="text-slate-600 hover:text-primary" title="PDF"><FileDown className="w-4 h-4 inline" /></a>
                    {canEdit && (
                      <button
                        onClick={() => {
                          const isLeadTarget = Boolean(est.lead_id && est.lead_id > 0);
                          setEditingId(est.id);
                          setForm({
                            title: est.title || "",
                            recipient_type: isLeadTarget ? "lead" : "client",
                            lead_id: est.lead_id || 0,
                            project_id: est.project_id || 0,
                            to_id: est.to_id || 0,
                            estimate_date: est.estimate_date,
                            due_date: est.due_date,
                            status: est.status,
                            overhead_pct: est.overhead_pct || 0,
                            products_id: est.products_id || [],
                            line_items: est.line_items?.length ? est.line_items : [EMPTY_LINE()],
                            tax: est.tax_ids || [],
                            note: est.note,
                            send_email_notification: false,
                          });
                          setModalOpen(true);
                        }}
                        className="text-sky-600"
                        title={tr("Edit")}
                      >
                        <Edit2 className="w-4 h-4 inline" />
                      </button>
                    )}
                    {isAdmin && est.to_id > 0 && (
                      <button onClick={() => convert(est.id)} className="text-amber-600" title={tr("Convert 100% to Invoice")}>
                        <ArrowRightLeft className="w-4 h-4 inline" />
                      </button>
                    )}
                    {canDelete && (
                      <button onClick={() => del(est.id)} className="text-rose-600" title={tr("Delete")}><Trash2 className="w-4 h-4 inline" /></button>
                    )}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
          {estimates.length === 0 && <div className="p-8 text-center text-sm text-slate-400">{tr("No estimates found.")}</div>}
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

      <Modal open={modalOpen} onClose={() => setModalOpen(false)} title={editingId ? tr("Edit BOQ Estimate") : tr("New Construction BOQ Estimate")} maxWidth="max-w-4xl">
        <form onSubmit={submit} className="space-y-4">
          <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
            <div className="sm:col-span-2">
              <label className="label">{tr("Estimate Title / Scope")}</label>
              <input className="input" value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} placeholder={tr("e.g. G+2 Residential Building BOQ")} />
            </div>
            <div>
              <label className="label">{tr("Linked Project (Optional)")}</label>
              <select className="input" value={form.project_id} onChange={(e) => setForm({ ...form, project_id: Number(e.target.value) })}>
                <option value={0}>{tr("None")}</option>
                {projects.map((p) => <option key={p.id} value={p.id}>{p.title}</option>)}
              </select>
            </div>
            <div>
              <label className="label">{tr("Recipient Type")}</label>
              <select
                className="input"
                value={form.recipient_type}
                onChange={(e) => {
                  const next = e.target.value as "lead" | "client";
                  setForm({
                    ...form,
                    recipient_type: next,
                    lead_id: next === "lead" ? (form.lead_id || leads[0]?.id || 0) : 0,
                    to_id: next === "client" ? (form.to_id || clients[0]?.id || 0) : 0,
                  });
                }}
              >
                <option value="lead">{tr("Lead (Pre-Contract Deal)")}</option>
                <option value="client">{tr("Existing Client")}</option>
              </select>
            </div>
            <div>
              <label className="label">{form.recipient_type === "lead" ? tr("Target Lead") : tr("Client")}</label>
              {form.recipient_type === "lead" ? (
                <select className="input" required value={form.lead_id} onChange={(e) => setForm({ ...form, lead_id: Number(e.target.value), to_id: 0 })}>
                  <option value={0}>{tr("Select Lead")}</option>
                  {leads.map((l) => <option key={l.id} value={l.id}>{l.company} ({l.email})</option>)}
                </select>
              ) : (
                <select className="input" required value={form.to_id} onChange={(e) => setForm({ ...form, to_id: Number(e.target.value), lead_id: 0 })}>
                  <option value={0}>{tr("Select Client")}</option>
                  {clients.map((c) => <option key={c.id} value={c.id}>{c.full_name}</option>)}
                </select>
              )}
            </div>
            <div>
              <label className="label">{tr("Status")}</label>
              <select className="input" value={form.status} onChange={(e) => setForm({ ...form, status: Number(e.target.value) })}>
                <option value={0}>{tr("Draft")}</option>
                <option value={1}>{tr("Sent to Lead")}</option>
                <option value={2}>{tr("Accepted")}</option>
                <option value={3}>{tr("Rejected")}</option>
              </select>
            </div>
            <div>
              <label className="label">{tr("Overhead / Margin (%)")}</label>
              <NumberInput min="0" step="0.01" className="input" value={form.overhead_pct} onValueChange={(val) => setForm({ ...form, overhead_pct: val })} />
            </div>
            <div>
              <label className="label">{tr("Estimate Date")}</label>
              <input type="date" className="input" required value={form.estimate_date} onChange={(e) => setForm({ ...form, estimate_date: e.target.value })} />
            </div>
            <div>
              <label className="label">{tr("Due Date")}</label>
              <input type="date" className="input" required value={form.due_date} onChange={(e) => setForm({ ...form, due_date: e.target.value })} />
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
          </div>

          <div className="space-y-2">
            <div className="flex items-center justify-between">
              <label className="label mb-0">{tr("BOQ Line Items (Internal Cost hidden from Client)")}</label>
              <button
                type="button"
                onClick={() => setForm({ ...form, line_items: [...form.line_items, EMPTY_LINE()] })}
                className="btn-secondary text-xs py-1 px-2.5"
              >
                <Plus className="w-3.5 h-3.5" /> {tr("Add Row")}
              </button>
            </div>
            <div className="overflow-x-auto border border-slate-200 rounded-lg">
              <table className="w-full text-xs">
                <thead className="bg-slate-50 text-slate-500 uppercase border-b border-slate-200">
                  <tr>
                    <th className="px-2 py-2">{tr("Section")}</th>
                    <th className="px-2 py-2">{tr("Category")}</th>
                    <th className="px-2 py-2">{tr("Work / Material Description")}</th>
                    <th className="px-2 py-2 w-16">{tr("Qty")}</th>
                    <th className="px-2 py-2 w-20">{tr("Unit")}</th>
                    <th className="px-2 py-2 w-24">{tr("Cost/Unit")}</th>
                    <th className="px-2 py-2 w-24">{tr("Client Rate")}</th>
                    <th className="px-2 py-2 w-24 text-right">{tr("Line Total")}</th>
                    <th className="px-2 py-2 w-8"></th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-100">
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
                        <input className="input py-1 px-2 text-xs" value={li.description} onChange={(e) => updateLine(idx, { description: e.target.value })} placeholder={tr("Description")} />
                      </td>
                      <td className="p-1.5">
                        <NumberInput min="0" step="0.01" className="input py-1 px-2 text-xs" value={li.quantity} onValueChange={(val) => updateLine(idx, { quantity: val })} />
                      </td>
                      <td className="p-1.5">
                        <input className="input py-1 px-2 text-xs" value={li.unit} onChange={(e) => updateLine(idx, { unit: e.target.value })} placeholder="m³" />
                      </td>
                      <td className="p-1.5">
                        <NumberInput min="0" step="0.01" className="input py-1 px-2 text-xs" value={li.unit_cost} onValueChange={(val) => updateLine(idx, { unit_cost: val })} />
                      </td>
                      <td className="p-1.5">
                        <NumberInput min="0" step="0.01" className="input py-1 px-2 text-xs" value={li.unit_price} onValueChange={(val) => updateLine(idx, { unit_price: val })} />
                      </td>
                      <td className="p-1.5 text-right font-semibold">
                        {formatCurrency((li.quantity || 0) * (li.unit_price || 0), sym)}
                      </td>
                      <td className="p-1.5 text-center">
                        <button
                          type="button"
                          onClick={() => setForm({ ...form, line_items: form.line_items.filter((_, i) => i !== idx) })}
                          className="text-rose-600"
                        >
                          <Trash2 className="w-3.5 h-3.5" />
                        </button>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3 p-3 rounded-lg bg-slate-50 border border-slate-200 text-xs">
            <div className="space-y-1">
              <div className="font-semibold text-slate-700">{tr("Contractor Internal View")}</div>
              <div>{tr("Internal Cost")}: <strong>{formatCurrency(liveLinesCost, sym)}</strong></div>
              <div>
                {tr("Est. Profit (pre-tax)")}:{" "}
                <strong className={liveEstProfit >= 0 ? "text-emerald-600" : "text-rose-600"}>
                  {formatCurrency(liveEstProfit, sym)}
                </strong>
              </div>
            </div>
            <div className="space-y-1 sm:text-right">
              <div className="font-semibold text-slate-700">{tr("Client Quote Preview")}</div>
              <div>{tr("BOQ Subtotal")}: <strong>{formatCurrency(liveSub, sym)}</strong></div>
              <div>{tr("Pre-Tax Quote")} (+{form.overhead_pct || 0}%): <strong>{formatCurrency(livePreTaxQuote, sym)}</strong></div>
            </div>
          </div>

          <div>
            <label className="label">{tr("Taxes")}</label>
            <div className="flex flex-wrap gap-3">
              {taxes.map((tx) => (
                <label key={tx.id} className="flex items-center gap-1.5 text-xs">
                  <input
                    type="checkbox"
                    checked={form.tax.includes(tx.id)}
                    onChange={() =>
                      setForm((prev) => ({
                        ...prev,
                        tax: prev.tax.includes(tx.id) ? prev.tax.filter((x) => x !== tx.id) : [...prev.tax, tx.id],
                      }))
                    }
                  />
                  {tx.title} ({tx.tax}%)
                </label>
              ))}
            </div>
          </div>

          <div>
            <label className="label">{tr("Terms / Note")}</label>
            <textarea className="input" rows={2} value={form.note} onChange={(e) => setForm({ ...form, note: e.target.value })} />
          </div>

          <div className="flex justify-end gap-2">
            <button type="button" onClick={() => setModalOpen(false)} className="btn-secondary">{tr("Cancel")}</button>
            <button type="submit" className="btn-primary">{editingId ? tr("Update BOQ") : tr("Create BOQ")}</button>
          </div>
        </form>
      </Modal>
    </AppShell>
  );
}
