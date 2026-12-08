"use client";

import React, { useEffect, useState, useCallback } from "react";
import { useParams, useRouter } from "next/navigation";
import Link from "next/link";
import { AppShell } from "@/components/AppShell";
import { useAuth } from "@/context/AuthContext";
import { useToast } from "@/context/ToastContext";
import { apiFetch, formatCurrency } from "@/lib/api";
import { Badge, Modal, NumberInput } from "@/components/UI";
import { ArrowLeft, FileDown, Layers, Share2, ExternalLink, Copy } from "lucide-react";

interface BOQLineItem {
  section: string;
  category: string;
  description: string;
  unit: string;
  quantity: number;
  unit_cost: number;
  unit_price: number;
  line_cost: number;
  line_total: number;
}

interface EstimateDetail {
  id: number;
  estimate_id: string;
  to_id: number;
  lead_id: number | null;
  share_token?: string;
  lead_note?: string;
  title: string;
  project_title: string;
  from_user: string;
  to_user: string;
  estimate_date: string;
  due_date: string;
  status: number;
  amount: number;
  overhead_pct: number;
  overhead_amount: number;
  total_tax: number;
  final_total: number;
  internal_cost: number;
  estimated_profit: number;
  margin_pct: number;
  note: string;
  line_items: BOQLineItem[];
  products: { id: number; name: string; unit: string; price: number }[];
  taxes: { id: number; title: string; tax: number; tax_amount: number }[];
}

export default function EstimateDetailPage() {
  const params = useParams();
  const router = useRouter();
  const id = Number(params.id);
  const { isAdmin, isClient, hasPermission, general, tr } = useAuth();
  const toast = useToast();
  const canView = isAdmin || (!isClient && hasPermission("estimate_view"));
  const [est, setEst] = useState<EstimateDetail | null>(null);
  const [loading, setLoading] = useState(true);
  const [loadErr, setLoadErr] = useState("");
  const [shareUrl, setShareUrl] = useState("");
  const [ipcOpen, setIpcOpen] = useState(false);
  const [ipcForm, setIpcForm] = useState({
    title: "",
    milestone_pct: 30,
    retention_pct: 5,
    invoice_date: new Date().toISOString().slice(0, 10),
    due_date: new Date(Date.now() + 14 * 86400000).toISOString().slice(0, 10),
    note: "",
  });

  const load = useCallback(async () => {
    if (!id || !canView) return;
    setLoading(true);
    setLoadErr("");
    try {
      const res = await apiFetch<EstimateDetail>(`/api/estimates/${id}`);
      setEst(res.data || null);
    } catch (err) {
      setLoadErr(err instanceof Error ? err.message : tr("Failed to load estimate"));
      setEst(null);
    } finally {
      setLoading(false);
    }
  }, [id, canView, tr]);

  useEffect(() => {
    load();
  }, [load]);

  const handleShare = async () => {
    try {
      const res = await apiFetch<{ share_token: string; share_url: string }>(`/api/estimates/${id}/share`, { method: "POST" });
      const tok = res.data?.share_token || est?.share_token || "";
      const url = typeof window !== "undefined" && tok ? `${window.location.origin}/boq/${tok}` : res.data?.share_url || "";
      setShareUrl(url);
      if (url && typeof navigator !== "undefined" && navigator.clipboard) {
        await navigator.clipboard.writeText(url).catch(() => {});
      }
      toast.success(tr("Shareable BOQ link copied to clipboard."));
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : tr("Failed to generate share link"));
    }
  };

  const issueMilestone = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      const res = await apiFetch<{ id: number }>(`/api/estimates/${id}/milestone-invoice`, {
        method: "POST",
        body: JSON.stringify(ipcForm),
      });
      setIpcOpen(false);
      toast.success(tr("Milestone invoice issued."));
      if (res.data?.id) {
        router.push(`/portal/invoices/${res.data.id}`);
      }
    } catch (err) {
      toast.error(err instanceof Error ? err.message : tr("Failed to create milestone invoice"));
    }
  };

  const sym = general.currency_symbol || "Br ";
  const lineItems = est?.line_items ?? [];
  const prodItems = est?.products ?? [];
  const taxItems = est?.taxes ?? [];
  const activeShareUrl =
    shareUrl ||
    (est?.share_token && typeof window !== "undefined" ? `${window.location.origin}/boq/${est.share_token}` : est?.share_token ? `/boq/${est.share_token}` : "");

  return (
    <AppShell title={est ? est.estimate_id : "Estimate"} permission="estimate_view">
      <div className="max-w-4xl space-y-5">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <Link href="/portal/estimates" className="btn-secondary text-xs">
            <ArrowLeft className="w-4 h-4" /> {tr("Back to Estimates")}
          </Link>
          <div className="flex flex-wrap gap-2">
            <button onClick={handleShare} className="btn-secondary text-xs">
              <Share2 className="w-4 h-4" /> {tr("Share BOQ with Lead")}
            </button>
            <a href={`/api/estimates/${id}/pdf`} target="_blank" rel="noreferrer" className="btn-secondary text-xs">
              <FileDown className="w-4 h-4" /> {tr("Download PDF")}
            </a>
            {isAdmin && est && (
              <button
                onClick={() => {
                  if (!est.to_id || est.to_id <= 0) {
                    toast.error(tr("Convert this Lead to a Client first before issuing a milestone invoice."));
                    return;
                  }
                  setIpcForm({
                    title: `${est.estimate_id} - Milestone Payment`,
                    milestone_pct: 30,
                    retention_pct: 5,
                    invoice_date: new Date().toISOString().slice(0, 10),
                    due_date: new Date(Date.now() + 14 * 86400000).toISOString().slice(0, 10),
                    note: "",
                  });
                  setIpcOpen(true);
                }}
                className="btn-primary text-xs"
              >
                <Layers className="w-4 h-4" /> {tr("Issue Milestone Invoice (IPC)")}
              </button>
            )}
          </div>
        </div>

        {activeShareUrl && est && (
          <div className="card p-4 flex flex-wrap items-center justify-between gap-3 bg-emerald-50/70 dark:bg-emerald-950/20 border-emerald-200 dark:border-emerald-900">
            <div className="min-w-0 flex-1">
              <div className="text-xs font-semibold uppercase text-emerald-700 dark:text-emerald-300">{tr("Public Lead BOQ Share Link")}</div>
              <div className="text-xs font-mono text-slate-700 dark:text-slate-300 truncate mt-0.5">{activeShareUrl}</div>
            </div>
            <div className="flex items-center gap-2 shrink-0">
              <button
                type="button"
                onClick={() => {
                  if (typeof navigator !== "undefined" && navigator.clipboard) {
                    navigator.clipboard.writeText(activeShareUrl).catch(() => {});
                  }
                  toast.success(tr("Shareable BOQ link copied to clipboard."));
                }}
                className="btn-secondary text-xs"
              >
                <Copy className="w-3.5 h-3.5" /> {tr("Copy Link")}
              </button>
              {est.share_token && (
                <Link href={`/boq/${est.share_token}`} target="_blank" className="btn-primary text-xs">
                  <ExternalLink className="w-3.5 h-3.5" /> {tr("Open Lead View")}
                </Link>
              )}
            </div>
          </div>
        )}

        {est?.lead_note && (
          <div className="card p-4 border-amber-200 dark:border-amber-800 bg-amber-50/70 dark:bg-amber-950/20 text-xs">
            <div className="font-semibold uppercase text-amber-800 dark:text-amber-300 mb-1">{tr("Lead Decision / Feedback Note")}</div>
            <div className="text-slate-700 dark:text-slate-200 whitespace-pre-line">{est.lead_note}</div>
          </div>
        )}

        {loadErr && <div className="card p-6 text-center text-sm text-rose-600 dark:text-rose-400">{loadErr}</div>}
        {loading && !est && !loadErr && (
          <div className="card p-8 flex justify-center">
            <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary" />
          </div>
        )}

        {est && !isClient && (
          <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
            <div className="card p-4">
              <div className="text-xs uppercase text-slate-500">{tr("Internal Contractor Cost")}</div>
              <div className="text-lg font-bold mt-1">{formatCurrency(est.internal_cost || 0, sym)}</div>
            </div>
            <div className="card p-4">
              <div className="text-xs uppercase text-slate-500">{tr("Estimated Profit (Pre-Tax)")}</div>
              <div className={`text-lg font-bold mt-1 ${est.estimated_profit >= 0 ? "text-emerald-600" : "text-rose-600"}`}>
                {formatCurrency(est.estimated_profit || 0, sym)}
              </div>
            </div>
            <div className="card p-4">
              <div className="text-xs uppercase text-slate-500">{tr("Gross Margin")}</div>
              <div className="text-lg font-bold mt-1 text-primary">{est.margin_pct || 0}%</div>
            </div>
          </div>
        )}

        {est && (
          <div className="card p-8 space-y-6">
            <div className="flex justify-between items-start border-b border-slate-200 dark:border-slate-800 pb-6">
              <div>
                <h2 className="text-2xl font-bold text-slate-900 dark:text-slate-100">{est.estimate_id}</h2>
                {est.title && <div className="text-sm font-medium text-slate-700 dark:text-slate-200 mt-0.5">{est.title}</div>}
                {est.project_title && <div className="text-xs text-slate-500">{tr("Project")}: {est.project_title}</div>}
                <div className="text-xs text-slate-500 mt-1">
                  {tr("Date")}: {est.estimate_date} · {tr("Valid Until")}: {est.due_date}
                </div>
              </div>
              <Badge variant={est.status === 2 ? "success" : est.status === 3 ? "danger" : "info"}>
                {est.status === 0 ? tr("Draft") : est.status === 1 ? tr("Sent") : est.status === 2 ? tr("Accepted") : tr("Rejected")}
              </Badge>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-6 text-sm">
              <div>
                <div className="text-xs uppercase text-slate-400 font-semibold">{tr("From")}</div>
                <div className="font-semibold text-slate-900 dark:text-slate-100">{est.from_user}</div>
              </div>
              <div className="sm:text-right">
                <div className="text-xs uppercase text-slate-400 font-semibold">{tr("To")}</div>
                <div className="font-semibold text-slate-900 dark:text-slate-100">{est.to_user}</div>
              </div>
            </div>

            {(lineItems.length > 0 || prodItems.length > 0) && (
              <div className="overflow-x-auto">
                <table className="w-full text-sm">
                  <thead className="bg-slate-50 dark:bg-slate-800/60 text-xs uppercase text-slate-500 border-y border-slate-200 dark:border-slate-700">
                    <tr>
                      <th className="py-2.5 px-3 text-left">{tr("Section / Description")}</th>
                      <th className="py-2.5 px-3 text-right">{tr("Qty")}</th>
                      <th className="py-2.5 px-3 text-center">{tr("Unit")}</th>
                      {!isClient && <th className="py-2.5 px-3 text-right">{tr("Int. Cost")}</th>}
                      <th className="py-2.5 px-3 text-right">{tr("Unit Rate")}</th>
                      <th className="py-2.5 px-3 text-right">{tr("Total")}</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-slate-100 dark:divide-slate-800">
                    {lineItems.map((li, idx) => (
                      <tr key={`boq-${idx}`}>
                        <td className="py-2.5 px-3">
                          <div className="font-medium text-slate-900 dark:text-slate-100">{li.description}</div>
                          {li.section && <div className="text-xs text-slate-400">{li.section} · {tr(li.category)}</div>}
                        </td>
                        <td className="py-2.5 px-3 text-right">{li.quantity}</td>
                        <td className="py-2.5 px-3 text-center text-xs">{li.unit}</td>
                        {!isClient && <td className="py-2.5 px-3 text-right text-slate-500">{formatCurrency(li.line_cost, sym)}</td>}
                        <td className="py-2.5 px-3 text-right">{formatCurrency(li.unit_price, sym)}</td>
                        <td className="py-2.5 px-3 text-right font-medium">{formatCurrency(li.line_total, sym)}</td>
                      </tr>
                    ))}
                    {prodItems.map((pr) => (
                      <tr key={`prod-${pr.id}`}>
                        <td className="py-2.5 px-3">{pr.name}</td>
                        <td className="py-2.5 px-3 text-right">1</td>
                        <td className="py-2.5 px-3 text-center text-xs">{pr.unit || tr("pcs")}</td>
                        {!isClient && <td className="py-2.5 px-3 text-right text-slate-400">-</td>}
                        <td className="py-2.5 px-3 text-right">{formatCurrency(pr.price, sym)}</td>
                        <td className="py-2.5 px-3 text-right font-medium">{formatCurrency(pr.price, sym)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}

            <div className="flex flex-col items-end space-y-1 text-sm pt-4 border-t border-slate-200 dark:border-slate-800">
              <div className="flex justify-between w-64">
                <span className="text-slate-500">{tr("BOQ Subtotal")}:</span>
                <span>{formatCurrency(est.amount, sym)}</span>
              </div>
              {est.overhead_pct > 0 && (
                <div className="flex justify-between w-64 text-xs text-slate-500">
                  <span>{tr("Overhead / Markup")} ({est.overhead_pct}%):</span>
                  <span>{formatCurrency(est.overhead_amount, sym)}</span>
                </div>
              )}
              {taxItems.map((tx) => (
                <div key={tx.id} className="flex justify-between w-64 text-xs text-slate-500">
                  <span>{tx.title} ({tx.tax}%):</span>
                  <span>{formatCurrency(tx.tax_amount, sym)}</span>
                </div>
              ))}
              <div className="flex justify-between w-64 text-base font-bold pt-2 border-t border-slate-200 dark:border-slate-800">
                <span>{tr("Total Quote")}:</span>
                <span>{formatCurrency(est.final_total, sym)}</span>
              </div>
            </div>
            {est.note && <div className="p-3 bg-slate-50 dark:bg-slate-800/60 rounded-lg text-xs text-slate-600 dark:text-slate-300">{est.note}</div>}
          </div>
        )}
      </div>

      <Modal open={ipcOpen} onClose={() => setIpcOpen(false)} title={tr("Issue Milestone / Progress Invoice (IPC)")}>
        <form onSubmit={issueMilestone} className="space-y-4">
          <div>
            <label className="label">{tr("Milestone / IPC Title")}</label>
            <input className="input" required value={ipcForm.title} onChange={(e) => setIpcForm({ ...ipcForm, title: e.target.value })} placeholder={tr("e.g. IPC #1 - 30% Advance Payment")} />
          </div>
          <div className="grid grid-cols-2 gap-3">
            <div>
              <label className="label">{tr("Billing Percentage (%)")}</label>
              <NumberInput step="0.01" min="1" max="100" className="input" required value={ipcForm.milestone_pct} onValueChange={(val) => setIpcForm({ ...ipcForm, milestone_pct: val })} />
            </div>
            <div>
              <label className="label">{tr("Retention Deduction (%)")}</label>
              <NumberInput step="0.01" min="0" max="50" className="input" value={ipcForm.retention_pct} onValueChange={(val) => setIpcForm({ ...ipcForm, retention_pct: val })} />
            </div>
            <div>
              <label className="label">{tr("Invoice Date")}</label>
              <input type="date" className="input" required value={ipcForm.invoice_date} onChange={(e) => setIpcForm({ ...ipcForm, invoice_date: e.target.value })} />
            </div>
            <div>
              <label className="label">{tr("Due Date")}</label>
              <input type="date" className="input" required value={ipcForm.due_date} onChange={(e) => setIpcForm({ ...ipcForm, due_date: e.target.value })} />
            </div>
          </div>
          <div>
            <label className="label">{tr("Note")}</label>
            <textarea className="input" rows={2} value={ipcForm.note} onChange={(e) => setIpcForm({ ...ipcForm, note: e.target.value })} />
          </div>
          <div className="flex justify-end gap-2">
            <button type="button" onClick={() => setIpcOpen(false)} className="btn-secondary">{tr("Cancel")}</button>
            <button type="submit" className="btn-primary">{tr("Create Milestone Invoice")}</button>
          </div>
        </form>
      </Modal>
    </AppShell>
  );
}
