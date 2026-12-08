"use client";

import React, { useEffect, useState, useCallback } from "react";
import Link from "next/link";
import { AppShell } from "@/components/AppShell";
import { useAuth } from "@/context/AuthContext";
import { apiFetch, DEFAULT_PAGE_SIZE, formatCurrency, type PaginationMeta } from "@/lib/api";
import { Badge, Pagination, ExportExcelButton } from "@/components/UI";
import { Check, X, ExternalLink } from "lucide-react";

interface Payment {
  id: number;
  invoice_id: string;
  to_user: string;
  amount: number;
  status: number;
  status_label: string;
  payment_type: string;
  payment_date: string;
  receipt: string;
}

export default function PaymentsPage() {
  const { isAdmin, isClient, general, tr } = useAuth();
  const [payments, setPayments] = useState<Payment[]>([]);
  const [search, setSearch] = useState("");
  const [statusFilter, setStatusFilter] = useState("none");
  const [paymentType, setPaymentType] = useState("");
  const [fromDate, setFromDate] = useState("");
  const [toDate, setToDate] = useState("");
  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(DEFAULT_PAGE_SIZE);
  const [pagination, setPagination] = useState<PaginationMeta | null>(null);

  const buildFilterParams = useCallback(() => {
    const qs = new URLSearchParams();
    if (statusFilter !== "none") qs.set("status", statusFilter);
    if (paymentType) qs.set("payment_type", paymentType);
    if (fromDate) qs.set("from", fromDate);
    if (toDate) qs.set("to", toDate);
    if (search) qs.set("search", search);
    return qs;
  }, [statusFilter, paymentType, fromDate, toDate, search]);

  const load = useCallback(async () => {
    if (!isAdmin && !isClient) return;
    const qs = buildFilterParams();
    qs.set("page", String(page));
    qs.set("per_page", String(perPage));
    const res = await apiFetch<Payment[]>(`/api/invoices/payments?${qs.toString()}`);
    setPayments(res.data || []);
    setPagination(res.pagination || null);
  }, [isAdmin, isClient, buildFilterParams, page, perPage]);

  useEffect(() => {
    load();
  }, [load]);

  const handleBank = async (id: number, action: "accept" | "reject") => {
    await apiFetch(`/api/invoices/${action}-bank`, {
      method: "POST",
      body: JSON.stringify({ id }),
    });
    await load();
  };

  const sym = general.currency_symbol || "Br ";

  return (
    <AppShell title={isAdmin ? "Payments / Income" : "Payments"} adminOrClientOnly>
      <div className="space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex flex-wrap items-center gap-2">
            <input
              className="input w-48"
              placeholder={tr("Search payments...")}
              value={search}
              onChange={(e) => { setSearch(e.target.value); setPage(1); }}
            />
            <select className="input w-36" value={statusFilter} onChange={(e) => { setStatusFilter(e.target.value); setPage(1); }}>
              <option value="none">{tr("All Statuses")}</option>
              <option value="0">{tr("Pending")}</option>
              <option value="1">{tr("Paid")}</option>
              <option value="3">{tr("Rejected")}</option>
            </select>
            <select className="input w-44" value={paymentType} onChange={(e) => { setPaymentType(e.target.value); setPage(1); }}>
              <option value="">{tr("All Payment Methods")}</option>
              <option value="Bank Transfer">Bank Transfer</option>
              <option value="Telebirr">Telebirr</option>
              <option value="Cash">Cash</option>
              <option value="Chapa">Chapa</option>
              <option value="Stripe">Stripe</option>
              <option value="PayPal">PayPal</option>
            </select>
            <input type="date" className="input w-36" value={fromDate} onChange={(e) => { setFromDate(e.target.value); setPage(1); }} title={tr("From")} />
            <input type="date" className="input w-36" value={toDate} onChange={(e) => { setToDate(e.target.value); setPage(1); }} title={tr("To")} />
          </div>
          <ExportExcelButton endpoint="/api/invoices/payments/export" params={buildFilterParams} />
        </div>

        <div className="card overflow-x-auto">
        <table className="w-full text-sm text-left">
          <thead className="bg-slate-50 text-xs uppercase text-slate-500 border-b border-slate-200">
            <tr>
              <th className="px-4 py-3">{tr("Invoice")}</th>
              <th className="px-4 py-3">{tr("Client")}</th>
              <th className="px-4 py-3">{tr("Amount")}</th>
              <th className="px-4 py-3">{tr("Method")}</th>
              <th className="px-4 py-3">{tr("Date")}</th>
              <th className="px-4 py-3">{tr("Receipt")}</th>
              <th className="px-4 py-3">{tr("Status")}</th>
              {isAdmin && <th className="px-4 py-3 text-right">{tr("Actions")}</th>}
            </tr>
          </thead>
          <tbody className="divide-y divide-slate-100">
            {payments.map((p) => (
              <tr key={p.id} className="hover:bg-slate-50">
                <td className="px-4 py-3 font-medium">
                  <Link href={`/portal/invoices/${p.id}`} className="text-primary hover:underline">
                    {p.invoice_id}
                  </Link>
                </td>
                <td className="px-4 py-3">{p.to_user}</td>
                <td className="px-4 py-3 font-semibold">{formatCurrency(p.amount, sym)}</td>
                <td className="px-4 py-3 text-xs">{p.payment_type}</td>
                <td className="px-4 py-3 text-xs text-slate-500">{p.payment_date || "-"}</td>
                <td className="px-4 py-3 text-xs">
                  {p.receipt ? (
                    <a href={`/uploads/receipt/${p.receipt}`} target="_blank" rel="noreferrer" className="text-primary inline-flex items-center gap-1">
                      {tr("View")} <ExternalLink className="w-3 h-3" />
                    </a>
                  ) : "-"}
                </td>
                <td className="px-4 py-3">
                  <Badge variant={p.status === 1 ? "success" : p.status === 3 ? "danger" : "warning"}>
                    {tr(p.status_label)}
                  </Badge>
                </td>
                {isAdmin && (
                  <td className="px-4 py-3 text-right space-x-2">
                    {(p.status === 0 || p.status === 2) && (p.receipt || p.payment_type === "Bank Transfer" || p.payment_type === "Telebirr") && (
                      <>
                        <button onClick={() => handleBank(p.id, "accept")} className="text-emerald-600" title="Approve">
                          <Check className="w-4 h-4 inline" />
                        </button>
                        <button onClick={() => handleBank(p.id, "reject")} className="text-rose-600" title="Reject">
                          <X className="w-4 h-4 inline" />
                        </button>
                      </>
                    )}
                  </td>
                )}
              </tr>
            ))}
          </tbody>
        </table>
        {payments.length === 0 && <div className="p-8 text-center text-sm text-slate-400">{tr("No payments recorded.")}</div>}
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
    </AppShell>
  );
}
