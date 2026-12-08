"use client";

import React, { useCallback, useEffect, useState } from "react";
import { useParams } from "next/navigation";
import { PublicHeader, PublicFooter } from "@/components/PublicChrome";
import { useAuth } from "@/context/AuthContext";
import { useToast } from "@/context/ToastContext";
import { apiFetch, formatCurrency } from "@/lib/api";
import { Badge } from "@/components/UI";
import { CheckCircle2, FileDown, XCircle, Building2, ShieldCheck, Calendar, FileText } from "lucide-react";

interface BOQLineItem {
  section: string;
  category: string;
  description: string;
  unit: string;
  quantity: number;
  unit_price: number;
  line_total: number;
}

interface PublicEstimate {
  id: number;
  estimate_id: string;
  title: string;
  project_title: string;
  from_user: string;
  to_user: string;
  lead_company?: string;
  lead_email?: string;
  lead_mobile?: string;
  estimate_date: string;
  due_date: string;
  status: number;
  status_label: string;
  amount: number;
  overhead_pct: number;
  overhead_amount: number;
  total_tax: number;
  final_total: number;
  note: string;
  lead_note?: string;
  line_items: BOQLineItem[];
  products: { id: number; name: string; unit: string; price: number }[];
  taxes: { id: number; title: string; tax: number; tax_amount: number }[];
}

export default function PublicBOQPage() {
  const params = useParams();
  const token = String(params.token || "");
  const { tr } = useAuth();
  const toast = useToast();

  const [est, setEst] = useState<PublicEstimate | null>(null);
  const [sym, setSym] = useState("Br ");
  const [loading, setLoading] = useState(true);
  const [errorMsg, setErrorMsg] = useState("");
  const [note, setNote] = useState("");
  const [submitting, setSubmitting] = useState(false);

  const load = useCallback(async () => {
    if (!token) return;
    setLoading(true);
    setErrorMsg("");
    try {
      const res = await apiFetch<{ estimate: PublicEstimate; currency_symbol: string }>(`/api/public/boq/${token}`);
      if (res.data?.estimate) {
        setEst(res.data.estimate);
        setNote(res.data.estimate.lead_note || "");
      }
      if (res.data?.currency_symbol) {
        setSym(res.data.currency_symbol);
      }
    } catch (err) {
      setErrorMsg(err instanceof Error ? err.message : tr("This BOQ proposal link is invalid or has expired."));
      setEst(null);
    } finally {
      setLoading(false);
    }
  }, [token, tr]);

  useEffect(() => {
    load();
  }, [load]);

  const submitDecision = async (action: "accept" | "reject") => {
    if (!est) return;
    setSubmitting(true);
    try {
      await apiFetch(`/api/public/boq/${token}/respond`, {
        method: "POST",
        body: JSON.stringify({ action, note }),
      });
      toast.success(
        action === "accept"
          ? tr("Deal agreed! Our team will proceed to contract & client onboarding.")
          : tr("Revision request sent to our estimating team.")
      );
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : tr("Failed to submit response"));
    } finally {
      setSubmitting(false);
    }
  };

  const lineItems = est?.line_items ?? [];
  const prodItems = est?.products ?? [];
  const taxItems = est?.taxes ?? [];

  return (
    <div className="min-h-screen flex flex-col bg-slate-50 dark:bg-slate-950 text-slate-900 dark:text-slate-100">
      <PublicHeader />

      <main className="flex-1 max-w-5xl w-full mx-auto px-4 sm:px-6 py-10 space-y-6">
        {loading && (
          <div className="card p-12 flex flex-col items-center justify-center gap-3">
            <div className="animate-spin rounded-full h-9 w-9 border-b-2 border-primary" />
            <p className="text-sm text-slate-500">{tr("Loading BOQ Proposal...")}</p>
          </div>
        )}

        {!loading && errorMsg && (
          <div className="card p-10 text-center space-y-3 border-rose-200 dark:border-rose-900">
            <XCircle className="w-10 h-10 text-rose-500 mx-auto" />
            <h1 className="text-xl font-bold">{tr("BOQ Proposal Unavailable")}</h1>
            <p className="text-sm text-slate-500 max-w-md mx-auto">{errorMsg}</p>
          </div>
        )}

        {!loading && est && (
          <>
            <div className="relative overflow-hidden flex flex-wrap items-center justify-between gap-4 bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 rounded-2xl p-6 shadow-sm">
              <div className="absolute inset-x-0 top-0 h-[2px] accent-divider" />
              <div className="space-y-1">
                <div className="inline-flex items-center gap-2 text-xs font-semibold uppercase tracking-wider text-secondary">
                  <ShieldCheck className="w-4 h-4" /> {tr("Bill of Quantities Proposal (Pre-Contract)")}
                </div>
                <h1 className="text-2xl sm:text-3xl font-bold tracking-tight">
                  {est.title || est.estimate_id}
                </h1>
                <div className="flex flex-wrap items-center gap-4 text-xs text-slate-500 pt-1">
                  <span className="inline-flex items-center gap-1.5 font-mono font-semibold text-slate-700 dark:text-slate-300">
                    <FileText className="w-3.5 h-3.5" /> {est.estimate_id}
                  </span>
                  <span className="inline-flex items-center gap-1.5">
                    <Calendar className="w-3.5 h-3.5" /> {tr("Issued")}: {est.estimate_date} · {tr("Valid Until")}: {est.due_date}
                  </span>
                </div>
              </div>

              <div className="flex flex-wrap items-center gap-3">
                <Badge variant={est.status === 2 ? "success" : est.status === 3 ? "danger" : "info"}>
                  {est.status === 2 ? tr("Deal Agreed") : est.status === 3 ? tr("Revision Requested") : est.status === 0 ? tr("Draft") : tr("Pending Review")}
                </Badge>
                <a
                  href={`/api/public/boq/${token}/pdf`}
                  target="_blank"
                  rel="noreferrer"
                  className="btn-secondary text-xs"
                >
                  <FileDown className="w-4 h-4" /> {tr("Download BOQ PDF")}
                </a>
              </div>
            </div>

            <div className="card p-6 sm:p-8 space-y-6">
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-6 pb-6 border-b border-slate-200 dark:border-slate-800 text-sm">
                <div>
                  <div className="text-xs uppercase font-semibold text-slate-400">{tr("Prepared By")}</div>
                  <div className="font-semibold text-base mt-1 flex items-center gap-2">
                    <Building2 className="w-4 h-4 text-primary" /> {est.from_user}
                  </div>
                </div>
                <div className="sm:text-right">
                  <div className="text-xs uppercase font-semibold text-slate-400">{tr("Prepared For (Prospective Client)")}</div>
                  <div className="font-semibold text-base mt-1">{est.lead_company || est.to_user}</div>
                  {(est.lead_email || est.lead_mobile) && (
                    <div className="text-xs text-slate-500 mt-0.5">
                      {[est.lead_email, est.lead_mobile].filter(Boolean).join(" · ")}
                    </div>
                  )}
                </div>
              </div>

              <div className="overflow-x-auto">
                <table className="w-full text-sm">
                  <thead className="bg-slate-50 dark:bg-slate-800/60 text-xs uppercase text-slate-500 border-y border-slate-200 dark:border-slate-700">
                    <tr>
                      <th className="py-3 px-3 text-left">#</th>
                      <th className="py-3 px-3 text-left">{tr("Section / Scope Description")}</th>
                      <th className="py-3 px-3 text-right">{tr("Qty")}</th>
                      <th className="py-3 px-3 text-center">{tr("Unit")}</th>
                      <th className="py-3 px-3 text-right">{tr("Unit Rate")}</th>
                      <th className="py-3 px-3 text-right">{tr("Line Total")}</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-slate-100 dark:divide-slate-800">
                    {lineItems.map((li, idx) => (
                      <tr key={`li-${idx}`}>
                        <td className="py-3 px-3 text-xs text-slate-400">{idx + 1}</td>
                        <td className="py-3 px-3">
                          <div className="font-medium text-slate-900 dark:text-slate-100">{li.description}</div>
                          {(li.section || li.category) && (
                            <div className="text-xs text-slate-500 mt-0.5">
                              {[li.section, li.category ? tr(li.category) : ""].filter(Boolean).join(" · ")}
                            </div>
                          )}
                        </td>
                        <td className="py-3 px-3 text-right font-mono">{li.quantity}</td>
                        <td className="py-3 px-3 text-center text-xs">{li.unit}</td>
                        <td className="py-3 px-3 text-right font-mono">{formatCurrency(li.unit_price, sym)}</td>
                        <td className="py-3 px-3 text-right font-semibold font-mono">{formatCurrency(li.line_total, sym)}</td>
                      </tr>
                    ))}
                    {prodItems.map((pr, idx) => (
                      <tr key={`pr-${pr.id}`}>
                        <td className="py-3 px-3 text-xs text-slate-400">{lineItems.length + idx + 1}</td>
                        <td className="py-3 px-3 font-medium">{pr.name}</td>
                        <td className="py-3 px-3 text-right font-mono">1</td>
                        <td className="py-3 px-3 text-center text-xs">{pr.unit || tr("pcs")}</td>
                        <td className="py-3 px-3 text-right font-mono">{formatCurrency(pr.price, sym)}</td>
                        <td className="py-3 px-3 text-right font-semibold font-mono">{formatCurrency(pr.price, sym)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>

              <div className="flex flex-col items-end space-y-1.5 text-sm pt-4 border-t border-slate-200 dark:border-slate-800">
                <div className="flex justify-between w-72">
                  <span className="text-slate-500">{tr("BOQ Subtotal")}:</span>
                  <span className="font-mono">{formatCurrency(est.amount, sym)}</span>
                </div>
                {est.overhead_pct > 0 && (
                  <div className="flex justify-between w-72 text-xs text-slate-500">
                    <span>{tr("Overhead & Supervision")} ({est.overhead_pct}%):</span>
                    <span className="font-mono">{formatCurrency(est.overhead_amount, sym)}</span>
                  </div>
                )}
                {taxItems.map((tx) => (
                  <div key={tx.id} className="flex justify-between w-72 text-xs text-slate-500">
                    <span>{tx.title} ({tx.tax}%):</span>
                    <span className="font-mono">{formatCurrency(tx.tax_amount, sym)}</span>
                  </div>
                ))}
                <div className="flex justify-between w-72 text-lg font-bold pt-2 border-t border-slate-200 dark:border-slate-700">
                  <span>{tr("Total Quote")}:</span>
                  <span className="text-primary font-mono">{formatCurrency(est.final_total, sym)}</span>
                </div>
              </div>

              {est.note && (
                <div className="p-4 rounded-xl bg-slate-50 dark:bg-slate-800/60 border border-slate-200 dark:border-slate-700 text-xs text-slate-600 dark:text-slate-300 space-y-1">
                  <div className="font-semibold uppercase text-slate-500">{tr("Terms & Conditions")}</div>
                  <div className="whitespace-pre-line">{est.note}</div>
                </div>
              )}
            </div>

            <div className="card p-6 sm:p-8 space-y-4">
              {est.status === 2 ? (
                <div className="flex items-start gap-3 p-4 rounded-xl bg-emerald-50 dark:bg-emerald-950/30 border border-emerald-200 dark:border-emerald-900">
                  <CheckCircle2 className="w-6 h-6 text-emerald-600 shrink-0 mt-0.5" />
                  <div className="space-y-1">
                    <div className="font-bold text-emerald-800 dark:text-emerald-300">{tr("Deal Agreed & BOQ Accepted")}</div>
                    <p className="text-xs text-emerald-700 dark:text-emerald-400">
                      {tr("Thank you! Your agreement has been recorded. Our project team is now finalizing client onboarding and kickoff.")}
                    </p>
                    {est.lead_note && (
                      <div className="text-xs text-slate-700 dark:text-slate-300 pt-1">
                        <strong>{tr("Your Note")}:</strong> {est.lead_note}
                      </div>
                    )}
                  </div>
                </div>
              ) : (
                <>
                  <div>
                    <h2 className="text-lg font-bold">{tr("Review & Confirm BOQ Agreement")}</h2>
                    <p className="text-xs text-slate-500 mt-0.5">
                      {tr("Please review the scope, quantities, and pricing above. Agree to lock the BOQ deal before project contracting, or send revision comments.")}
                    </p>
                  </div>
                  <div>
                    <label className="label">{tr("Comments / Requested Adjustments (Optional)")}</label>
                    <textarea
                      className="input"
                      rows={3}
                      value={note}
                      onChange={(e) => setNote(e.target.value)}
                      placeholder={tr("Enter approval remarks, schedule expectations, or scope change requests...")}
                    />
                  </div>
                  <div className="flex flex-wrap items-center justify-end gap-3">
                    <button
                      type="button"
                      disabled={submitting}
                      onClick={() => submitDecision("reject")}
                      className="btn-danger"
                    >
                      <XCircle className="w-4 h-4" /> {tr("Request Revision")}
                    </button>
                    <button
                      type="button"
                      disabled={submitting}
                      onClick={() => submitDecision("accept")}
                      className="btn-primary"
                    >
                      <CheckCircle2 className="w-4 h-4" /> {tr("Accept & Deal")}
                    </button>
                  </div>
                </>
              )}
            </div>
          </>
        )}
      </main>

      <PublicFooter />
    </div>
  );
}
