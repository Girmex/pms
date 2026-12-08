"use client";

import React, { Suspense, useEffect, useRef, useState, useCallback } from "react";
import { useParams, useSearchParams } from "next/navigation";
import Link from "next/link";
import { AppShell } from "@/components/AppShell";
import { useAuth } from "@/context/AuthContext";
import { useToast } from "@/context/ToastContext";
import { apiFetch, formatCurrency } from "@/lib/api";
import { Badge, Modal } from "@/components/UI";
import { ArrowLeft, FileDown, CreditCard, Smartphone, Upload } from "lucide-react";

interface BOQLineItem {
  section: string;
  category: string;
  description: string;
  unit: string;
  quantity: number;
  unit_price: number;
  line_total?: number;
}

interface InvoiceDetail {
  id: number;
  invoice_id: string;
  from_user: string;
  to_user: string;
  project_id: number | null;
  project_title: string;
  title: string;
  invoice_date: string;
  due_date: string;
  status: number;
  status_label: string;
  line_items: BOQLineItem[];
  overhead_pct: number;
  overhead_amount: number;
  retention_pct: number;
  retention_amount: number;
  amount: number;
  total_tax: number;
  final_total: number;
  payable_total: number;
  paid_amount: number;
  balance_due: number;
  milestone_pct: number;
  source_estimate_id: number | null;
  note: string;
  payment_type: string;
  payment_date: string;
  receipt: string;
  items: { id: number; title: string; budget: number }[];
  products: { id: number; name: string; price: number }[];
  taxes: { id: number; title: string; tax: number; tax_amount: number }[];
  invoice_from: Record<string, string>;
  invoice_to: Record<string, string>;
  payment_config: {
    chapa_enabled?: boolean;
    chapa_public_key?: string;
    telebirr_enabled?: boolean;
    telebirr_short_code?: string;
    telebirr_merchant_name?: string;
    offline_bank_transfer?: string | number;
    bank_details?: string;
  };
}

function InvoiceDetailContent() {
  const params = useParams();
  const searchParams = useSearchParams();
  const id = Number(params.id);
  const { isAdmin, isClient, general, tr } = useAuth();
  const toast = useToast();
  const verifiedRef = useRef<string | null>(null);
  const [inv, setInv] = useState<InvoiceDetail | null>(null);
  const [loading, setLoading] = useState(true);
  const [loadErr, setLoadErr] = useState("");
  const [bankOpen, setBankOpen] = useState(false);
  const [telebirrOpen, setTelebirrOpen] = useState(false);
  const [receiptFile, setReceiptFile] = useState<File | null>(null);
  const [telebirrReceipt, setTelebirrReceipt] = useState<File | null>(null);
  const [payAmount, setPayAmount] = useState<string>("");

  const load = useCallback(async () => {
    if (!id || (!isAdmin && !isClient)) return;
    setLoading(true);
    setLoadErr("");
    try {
      const txRef = searchParams.get("chapa_tx_ref");
      if (txRef && verifiedRef.current !== txRef) {
        verifiedRef.current = txRef;
        await apiFetch(`/api/invoices/chapa-verify?tx_ref=${encodeURIComponent(txRef)}`)
          .then(() => toast.success(tr("Chapa payment verified successfully.")))
          .catch(() => {});
      }
      const res = await apiFetch<InvoiceDetail>(`/api/invoices/${id}`);
      setInv(res.data || null);
      if (res.data) {
        const rem = res.data.balance_due > 0 ? res.data.balance_due : res.data.payable_total || res.data.final_total;
        setPayAmount(String(Number((rem || 0).toFixed(2))));
      }
    } catch (err) {
      setLoadErr(err instanceof Error ? err.message : tr("Failed to load invoice"));
      setInv(null);
    } finally {
      setLoading(false);
    }
  }, [id, isAdmin, isClient, searchParams, tr, toast]);

  useEffect(() => {
    load();
  }, [load]);

  const payChapa = async () => {
    try {
      const res = await apiFetch<{ data?: { checkout_url?: string }; checkout_url?: string }>(`/api/invoices/${id}/chapa-checkout`, { method: "POST" });
      const checkoutUrl = res.data?.data?.checkout_url || res.data?.checkout_url;
      if (checkoutUrl) {
        window.location.href = checkoutUrl;
      }
    } catch (err) {
      toast.error(err instanceof Error ? err.message : tr("Failed to initialize Chapa payment"));
    }
  };

  const submitTelebirr = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      const parsedAmount = Number(payAmount) || 0;
      if (telebirrReceipt) {
        const fd = new FormData();
        fd.append("invoices_id", String(id));
        fd.append("payment_type", "Telebirr");
        if (parsedAmount > 0) fd.append("amount", String(parsedAmount));
        fd.append("receipt", telebirrReceipt);
        await apiFetch("/api/invoices/order-completed", { method: "POST", body: fd });
        toast.success(tr("Telebirr receipt uploaded and awaiting admin approval."));
      } else {
        await apiFetch("/api/invoices/order-completed", {
          method: "POST",
          body: JSON.stringify({
            invoices_id: id,
            payment_type: "Telebirr",
            amount: parsedAmount > 0 ? parsedAmount : undefined,
          }),
        });
        toast.success(tr("Telebirr payment recorded successfully."));
      }
      setTelebirrOpen(false);
      setTelebirrReceipt(null);
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : tr("Telebirr payment failed"));
    }
  };

  const submitBankTransfer = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!receiptFile) return;
    try {
      const fd = new FormData();
      fd.append("invoices_id", String(id));
      fd.append("payment_type", "Bank");
      fd.append("receipt", receiptFile);
      await apiFetch("/api/invoices/order-completed", { method: "POST", body: fd });
      setBankOpen(false);
      setReceiptFile(null);
      toast.success(tr("Payment receipt uploaded and awaiting admin approval."));
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : tr("Receipt upload failed"));
    }
  };

  const sym = general.currency_symbol || "Br ";
  const lineItems = inv?.line_items ?? [];
  const projItems = inv?.items ?? [];
  const prodItems = inv?.products ?? [];
  const taxItems = inv?.taxes ?? [];

  return (
    <AppShell title={inv ? inv.invoice_id : "Invoice"} adminOrClientOnly>
      <div className="max-w-4xl space-y-5">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <Link href="/portal/invoices" className="btn-secondary text-xs">
            <ArrowLeft className="w-4 h-4" /> {tr("Back to Invoices")}
          </Link>
          <div className="flex flex-wrap gap-2">
            <a href={`/api/invoices/${id}/pdf`} target="_blank" rel="noreferrer" className="btn-secondary text-xs">
              <FileDown className="w-4 h-4" /> {tr("Download PDF")}
            </a>
            {inv && inv.status !== 1 && (
              <>
                {inv.payment_config?.chapa_enabled && (
                  <button onClick={payChapa} className="btn-primary text-xs">
                    <CreditCard className="w-4 h-4" /> {tr("Pay with Chapa")}
                  </button>
                )}
                {inv.payment_config?.telebirr_enabled && (
                  <button onClick={() => setTelebirrOpen(true)} className="btn-primary text-xs">
                    <Smartphone className="w-4 h-4" /> {tr("Pay with Telebirr")}
                  </button>
                )}
                {String(inv.payment_config?.offline_bank_transfer) === "1" && (
                  <button onClick={() => setBankOpen(true)} className="btn-secondary text-xs">
                    <Upload className="w-4 h-4" /> {tr("Upload Payment Receipt")}
                  </button>
                )}
              </>
            )}
          </div>
        </div>

        {loadErr && <div className="card p-6 text-center text-sm text-rose-600 dark:text-rose-400">{loadErr}</div>}
        {loading && !inv && !loadErr && (
          <div className="card p-8 flex justify-center">
            <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary" />
          </div>
        )}

        {inv && (
          <div className="card p-8 space-y-6">
            <div className="flex justify-between items-start border-b border-slate-200 dark:border-slate-800 pb-6">
              <div>
                <h2 className="text-2xl font-bold text-slate-900 dark:text-slate-100">{inv.invoice_id}</h2>
                {inv.title && <div className="text-sm font-medium text-slate-700 dark:text-slate-200 mt-0.5">{inv.title}</div>}
                <div className="text-xs text-slate-500 mt-1 flex flex-wrap gap-2 items-center">
                  <span>{tr("Date")}: {inv.invoice_date} · {tr("Due")}: {inv.due_date}</span>
                  {inv.project_title && <span>· {tr("Project")}: <strong>{inv.project_title}</strong></span>}
                  {inv.milestone_pct > 0 && <span className="text-sky-600 dark:text-sky-400 font-medium">· {tr("IPC")} {inv.milestone_pct}%</span>}
                  {inv.source_estimate_id && (
                    <Link href={`/portal/estimates/${inv.source_estimate_id}`} className="text-primary hover:underline">
                      · {tr("Source BOQ")} #{inv.source_estimate_id}
                    </Link>
                  )}
                </div>
              </div>
              <Badge variant={inv.status === 1 ? "success" : inv.status_label === "Partial" ? "info" : inv.status === 0 ? "warning" : "danger"}>
                {tr(inv.status_label || (inv.status === 1 ? "Paid" : inv.status === 0 ? "Due" : "Overdue"))}
              </Badge>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-6 text-sm">
              <div>
                <div className="text-xs uppercase text-slate-400 font-semibold mb-1">{tr("From")}</div>
                <div className="font-semibold">{inv.invoice_from?.company_name || inv.from_user}</div>
                <div className="text-xs text-slate-500">
                  {inv.invoice_from?.address} {inv.invoice_from?.city} {inv.invoice_from?.country}
                </div>
              </div>
              <div className="sm:text-right">
                <div className="text-xs uppercase text-slate-400 font-semibold mb-1">{tr("Bill To")}</div>
                <div className="font-semibold">{inv.invoice_to?.company_name || inv.to_user}</div>
                <div className="text-xs text-slate-500">
                  {inv.invoice_to?.address} {inv.invoice_to?.city} {inv.invoice_to?.country}
                </div>
              </div>
            </div>

            {lineItems.length > 0 && (
              <div className="overflow-x-auto">
                <table className="w-full text-sm">
                  <thead className="bg-slate-50 dark:bg-slate-800/60 text-xs uppercase text-slate-500 border-y border-slate-200 dark:border-slate-700">
                    <tr>
                      <th className="py-2.5 px-3 text-left">{tr("Section / Description")}</th>
                      <th className="py-2.5 px-3 text-right">{tr("Qty")}</th>
                      <th className="py-2.5 px-3 text-left">{tr("Unit")}</th>
                      <th className="py-2.5 px-3 text-right">{tr("Rate")}</th>
                      <th className="py-2.5 px-3 text-right">{tr("Total")}</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-slate-100 dark:divide-slate-800">
                    {lineItems.map((li, idx) => (
                      <tr key={idx}>
                        <td className="py-2.5 px-3">
                          <div className="font-medium">{li.description}</div>
                          {(li.section || li.category) && (
                            <div className="text-xs text-slate-400">
                              {[li.section, li.category].filter(Boolean).join(" · ")}
                            </div>
                          )}
                        </td>
                        <td className="py-2.5 px-3 text-right">{li.quantity}</td>
                        <td className="py-2.5 px-3 text-xs text-slate-500">{li.unit}</td>
                        <td className="py-2.5 px-3 text-right">{formatCurrency(li.unit_price, sym)}</td>
                        <td className="py-2.5 px-3 text-right font-medium">
                          {formatCurrency(li.line_total ?? li.quantity * li.unit_price, sym)}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}

            {(projItems.length > 0 || prodItems.length > 0) && (
              <div className="overflow-x-auto">
                <table className="w-full text-sm">
                  <thead className="bg-slate-50 dark:bg-slate-800/60 text-xs uppercase text-slate-500 border-y border-slate-200 dark:border-slate-700">
                    <tr>
                      <th className="py-2.5 px-3 text-left">{tr("Item")}</th>
                      <th className="py-2.5 px-3 text-right">{tr("Amount")}</th>
                    </tr>
                  </thead>
                  <tbody className="divide-y divide-slate-100 dark:divide-slate-800">
                    {projItems.map((it) => (
                      <tr key={`proj-${it.id}`}>
                        <td className="py-2.5 px-3">{it.title} <span className="text-xs text-slate-400">({tr("Project")})</span></td>
                        <td className="py-2.5 px-3 text-right">{formatCurrency(it.budget, sym)}</td>
                      </tr>
                    ))}
                    {prodItems.map((pr) => (
                      <tr key={`prod-${pr.id}`}>
                        <td className="py-2.5 px-3">{pr.name}</td>
                        <td className="py-2.5 px-3 text-right">{formatCurrency(pr.price, sym)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
            )}

            <div className="flex flex-col items-end space-y-1.5 text-sm pt-4 border-t border-slate-200 dark:border-slate-800">
              <div className="flex justify-between w-72">
                <span className="text-slate-500">{tr("Subtotal")}:</span>
                <span>{formatCurrency(inv.amount, sym)}</span>
              </div>
              {inv.overhead_amount > 0 && (
                <div className="flex justify-between w-72 text-xs text-slate-500">
                  <span>{tr("Overhead")} ({inv.overhead_pct}%):</span>
                  <span>{formatCurrency(inv.overhead_amount, sym)}</span>
                </div>
              )}
              {taxItems.map((tx) => (
                <div key={tx.id} className="flex justify-between w-72 text-xs text-slate-500">
                  <span>{tx.title} ({tx.tax}%):</span>
                  <span>{formatCurrency(tx.tax_amount, sym)}</span>
                </div>
              ))}
              {inv.retention_amount > 0 ? (
                <>
                  <div className="flex justify-between w-72 text-xs text-slate-500">
                    <span>{tr("Gross Total")}:</span>
                    <span>{formatCurrency(inv.final_total, sym)}</span>
                  </div>
                  <div className="flex justify-between w-72 text-xs text-amber-600 dark:text-amber-400">
                    <span>{tr("Retention Held")} ({inv.retention_pct}%):</span>
                    <span>-{formatCurrency(inv.retention_amount, sym)}</span>
                  </div>
                </>
              ) : null}
              <div className="flex justify-between w-72 text-base font-bold pt-2 border-t border-slate-200 dark:border-slate-800">
                <span>{tr("Payable Total:")}</span>
                <span>{formatCurrency(inv.payable_total > 0 ? inv.payable_total : inv.final_total, sym)}</span>
              </div>
              {(inv.paid_amount > 0 || inv.balance_due > 0) && (
                <>
                  <div className="flex justify-between w-72 text-xs text-emerald-600 dark:text-emerald-400">
                    <span>{tr("Paid to Date:")}</span>
                    <span>{formatCurrency(inv.paid_amount || 0, sym)}</span>
                  </div>
                  <div className="flex justify-between w-72 text-sm font-semibold text-primary">
                    <span>{tr("Balance Due:")}</span>
                    <span>{formatCurrency(inv.balance_due, sym)}</span>
                  </div>
                </>
              )}
            </div>

            {(inv.payment_type || inv.payment_date || inv.receipt) && (
              <div className="p-3 rounded-lg bg-slate-50 dark:bg-slate-800/60 text-xs text-slate-600 dark:text-slate-300 flex flex-wrap items-center justify-between gap-2">
                <div>
                  {inv.payment_type && <span><strong>{tr("Method")}:</strong> {inv.payment_type}</span>}
                  {inv.payment_date && <span className="ml-3"><strong>{tr("Date")}:</strong> {inv.payment_date}</span>}
                </div>
                {inv.receipt && (
                  <a
                    href={`/uploads/receipt/${inv.receipt}`}
                    target="_blank"
                    rel="noreferrer"
                    className="text-primary hover:underline font-medium"
                  >
                    {tr("View Receipt")}
                  </a>
                )}
              </div>
            )}

            {inv.note && (
              <div className="p-3 rounded-lg bg-slate-50 dark:bg-slate-800/50 text-xs text-slate-600 dark:text-slate-300">
                <strong>{tr("Note")}:</strong> {inv.note}
              </div>
            )}
          </div>
        )}
      </div>

      <Modal open={telebirrOpen} onClose={() => setTelebirrOpen(false)} title={tr("Pay with Telebirr")}>
        <form onSubmit={submitTelebirr} className="space-y-4">
          <div className="p-3 rounded-lg bg-slate-50 dark:bg-slate-800/60 text-xs text-slate-700 dark:text-slate-300 space-y-1">
            {inv?.payment_config?.telebirr_merchant_name && (
              <div><strong>{tr("Merchant")}:</strong> {inv.payment_config.telebirr_merchant_name}</div>
            )}
            {inv?.payment_config?.telebirr_short_code && (
              <div><strong>{tr("Telebirr Short Code / Number")}:</strong> {inv.payment_config.telebirr_short_code}</div>
            )}
            <div>
              <strong>{tr("Remaining Balance Due")}:</strong>{" "}
              {inv ? formatCurrency(inv.balance_due > 0 ? inv.balance_due : inv.payable_total || inv.final_total, sym) : ""}
            </div>
          </div>
          <div>
            <label className="label">{tr("Payment Amount")} ({sym}) — {tr("full or partial installment")}</label>
            <input
              type="number"
              step="0.01"
              min="0.01"
              required
              className="input"
              value={payAmount}
              onChange={(e) => setPayAmount(e.target.value)}
            />
          </div>
          <div>
            <label className="label">{tr("Upload Telebirr Payment Receipt (Optional — for admin verification)")}</label>
            <input type="file" accept=".jpg,.jpeg,.png,.pdf,.webp" className="input" onChange={(e) => setTelebirrReceipt(e.target.files?.[0] || null)} />
          </div>
          <div className="flex justify-end gap-2">
            <button type="button" onClick={() => setTelebirrOpen(false)} className="btn-secondary">{tr("Cancel")}</button>
            <button type="submit" className="btn-primary">{telebirrReceipt ? tr("Upload Telebirr Receipt") : tr("Confirm Telebirr Payment")}</button>
          </div>
        </form>
      </Modal>

      <Modal open={bankOpen} onClose={() => setBankOpen(false)} title={tr("Upload Payment Receipt")}>
        <form onSubmit={submitBankTransfer} className="space-y-4">
          {inv?.payment_config?.bank_details && (
            <pre className="p-3 rounded-lg bg-slate-50 dark:bg-slate-800 text-xs text-slate-700 dark:text-slate-200 whitespace-pre-wrap">
              {inv.payment_config.bank_details}
            </pre>
          )}
          <div>
            <label className="label">{tr("Upload Payment Receipt")}</label>
            <input type="file" required accept=".jpg,.jpeg,.png,.pdf,.webp" className="input" onChange={(e) => setReceiptFile(e.target.files?.[0] || null)} />
          </div>
          <div className="flex justify-end gap-2">
            <button type="button" onClick={() => setBankOpen(false)} className="btn-secondary">{tr("Cancel")}</button>
            <button type="submit" className="btn-primary">{tr("Submit Receipt")}</button>
          </div>
        </form>
      </Modal>
    </AppShell>
  );
}

export default function InvoiceDetailPage() {
  return (
    <Suspense fallback={<div className="p-8 text-center">Loading invoice...</div>}>
      <InvoiceDetailContent />
    </Suspense>
  );
}
