"use client";

import React, { useEffect, useState } from "react";
import { AppShell } from "@/components/AppShell";
import { useAuth } from "@/context/AuthContext";
import { useToast } from "@/context/ToastContext";
import { apiFetch } from "@/lib/api";

export default function CompanyPage() {
  const { tr } = useAuth();
  const [form, setForm] = useState({
    company_name: "",
    address: "",
    city: "",
    state: "",
  });
  const toast = useToast();

  useEffect(() => {
    apiFetch<typeof form>("/api/users/company")
      .then((res) => {
        if (res.data) setForm((prev) => ({ ...prev, ...res.data }));
      })
      .catch(() => {});
  }, []);

  const save = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      await apiFetch("/api/settings/company", {
        method: "POST",
        body: JSON.stringify(form),
      });
      toast.success(tr("Company details saved."));
    } catch (e: unknown) {
      toast.error(e instanceof Error ? e.message : tr("Failed to save company details"));
    }
  };

  return (
    <AppShell title="Company Details">
      <form onSubmit={save} className="max-w-2xl card p-6 space-y-4">
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div className="sm:col-span-2">
            <label className="label">{tr("Company Name")}</label>
            <input className="input" required value={form.company_name} onChange={(e) => setForm({ ...form, company_name: e.target.value })} />
          </div>
          <div className="sm:col-span-2">
            <label className="label">{tr("Address")}</label>
            <input className="input" value={form.address} onChange={(e) => setForm({ ...form, address: e.target.value })} />
          </div>
          <div>
            <label className="label">{tr("City")}</label>
            <input className="input" value={form.city} onChange={(e) => setForm({ ...form, city: e.target.value })} placeholder="Addis Ababa" />
          </div>
          <div>
            <label className="label">{tr("Region")}</label>
            <input className="input" value={form.state} onChange={(e) => setForm({ ...form, state: e.target.value })} placeholder="Addis Ababa / Oromia" />
          </div>
        </div>
        <div className="flex justify-end">
          <button type="submit" className="btn-primary">{tr("Save Changes")}</button>
        </div>
      </form>
    </AppShell>
  );
}
