"use client";

import React, { Suspense, useEffect, useState } from "react";
import { useSearchParams } from "next/navigation";
import { PublicHeader, PublicFooter, usePublicBrand } from "@/components/PublicChrome";
import { useAuth } from "@/context/AuthContext";
import { useToast } from "@/context/ToastContext";
import { apiFetch } from "@/lib/api";
import { Mail, MapPin, Phone, Clock, Send, ShieldCheck } from "lucide-react";

function ContactFormBody() {
  const { tr } = useAuth();
  const toast = useToast();
  const { cms, isAm } = usePublicBrand();
  const searchParams = useSearchParams();
  const initialService = searchParams.get("service") || "Turnkey Interior Finishing";

  const [form, setForm] = useState({
    name: "",
    email: "",
    phone: "",
    service: initialService,
    budget: "",
    location: "",
    notes: "",
  });
  const [selectedScopes, setSelectedScopes] = useState<string[]>([]);
  const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    const svc = searchParams.get("service");
    if (svc) {
      setForm((prev) => ({ ...prev, service: svc }));
    }
  }, [searchParams]);

  const toggleScope = (slug: string) => {
    setSelectedScopes((prev) =>
      prev.includes(slug) ? prev.filter((s) => s !== slug) : [...prev, slug]
    );
  };

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    setSubmitting(true);
    try {
      const scopesList = selectedScopes.length > 0 ? selectedScopes : [form.service.trim()];
      const res = await apiFetch<{ id: number }>("/api/public/contact", {
        method: "POST",
        body: JSON.stringify({
          name: form.name.trim(),
          email: form.email.trim(),
          phone: form.phone.trim(),
          service: form.service.trim(),
          scopes: scopesList.filter(Boolean),
          location: form.location.trim(),
          budget: form.budget.trim() || "0",
          message: form.notes.trim(),
        }),
      });
      toast.success(
        res.message || tr("Thank you! Your site visit & BOQ request has been registered with our Quantity Surveying desk.")
      );
      setForm({
        name: "",
        email: "",
        phone: "",
        service: "Turnkey Interior Finishing",
        budget: "",
        location: "",
        notes: "",
      });
      setSelectedScopes([]);
    } catch (err) {
      toast.error(err instanceof Error ? err.message : tr("Failed to submit quote request"));
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-14 grid grid-cols-1 lg:grid-cols-12 gap-10">
      <div className="lg:col-span-5 space-y-6">
        <div className="text-xs font-bold uppercase tracking-widest text-secondary">{tr("Get In Touch")}</div>
        <h1 className="text-3xl sm:text-4xl font-extrabold text-slate-900 dark:text-white leading-tight">
          {tr("Book a Site Survey & Request Your BOQ Estimate")}
        </h1>
        <p className="text-sm text-slate-600 dark:text-slate-300 leading-relaxed">
          {isAm
            ? "የፕሮጀክትዎን ወሰን፣ የወለል ስፋት ወይም ንድፍ ያጋሩን። የሳይት ምህንድስና እና የQS ቡድናችን በ24 የስራ ሰዓታት ውስጥ ምላሽ ይሰጣል።"
            : "Share your project scope, floor area, or architectural drawings. Our Site Engineering and Quantity Surveying desk responds within 24 business hours."}
        </p>

        <div className="card p-6 space-y-4 text-sm">
          <div className="flex items-start gap-3">
            <MapPin className="w-4 h-4 text-secondary shrink-0 mt-1" />
            <div>
              <div className="font-semibold text-slate-900 dark:text-white">
                {isAm ? "ዋና መሥሪያ ቤት እና ማሳያ" : "Head Office & Material Showroom"}
              </div>
              <div className="text-xs text-slate-500">{cms.branding.address}</div>
            </div>
          </div>
          <div className="flex items-start gap-3">
            <Phone className="w-4 h-4 text-secondary shrink-0 mt-1" />
            <div>
              <div className="font-semibold text-slate-900 dark:text-white">
                {isAm ? "የምህንድስና እና ግምት ቢሮ" : "Engineering & Estimating Desk"}
              </div>
              <div className="text-xs text-slate-500">{cms.branding.phone}</div>
            </div>
          </div>
          <div className="flex items-start gap-3">
            <Mail className="w-4 h-4 text-secondary shrink-0 mt-1" />
            <div>
              <div className="font-semibold text-slate-900 dark:text-white">{tr("Email Address")}</div>
              <div className="text-xs text-slate-500">{cms.branding.email}</div>
            </div>
          </div>
          <div className="flex items-start gap-3">
            <Clock className="w-4 h-4 text-secondary shrink-0 mt-1" />
            <div>
              <div className="font-semibold text-slate-900 dark:text-white">
                {isAm ? "የስራ እና የጉብኝት ሰዓት" : "Showroom & Site Visits"}
              </div>
              <div className="text-xs text-slate-500">{cms.branding.hours}</div>
            </div>
          </div>
        </div>

        <div className="p-5 rounded-2xl theme-tint border theme-tint-border flex items-start gap-3 text-xs">
          <ShieldCheck className="w-5 h-5 text-primary shrink-0 mt-0.5" />
          <div className="text-slate-700 dark:text-slate-200 leading-relaxed">
            {isAm
              ? <><strong>ቀጥተኛ የምህንድስና ግምገማ:</strong> ጥያቄዎች በቀጥታ ወደ ዋናው የQS ቡድናችን እና ወደ ፖርታል ይደርሳሉ።</>
              : <><strong>Direct Engineering Review:</strong> Inquiries route straight to our Lead Quantity Surveyor and appear inside our project intake desk — no call-center delays.</>}
          </div>
        </div>
      </div>

      <div className="lg:col-span-7">
        <div className="card rounded-2xl p-6 sm:p-8 space-y-6 shadow-md">
          <div>
            <h2 className="text-xl font-bold text-slate-900 dark:text-white">{tr("Project Scope & Inquiry Form")}</h2>
            <p className="text-xs text-slate-500 mt-1">
              {isAm ? "የሚፈልጉትን የማጠናቀቂያ ዘርፍ ይምረጡ ወይም አጠቃላይ ጥቅል ይምረጡ።" : "Select the finishing trades you need or pick an overall fit-out package."}
            </p>
          </div>

          <form onSubmit={submit} className="space-y-5">
            <div>
              <label className="label">
                {isAm ? "የማጠናቀቂያ ዘርፎችን ይምረጡ (ብዙ መምረጥ ይቻላል)" : "Select Finishing Trades (Optional Multi-Select)"}
              </label>
              <div className="flex flex-wrap gap-2 mt-1">
                {cms.services.map((srv) => {
                  const active = selectedScopes.includes(srv.slug);
                  return (
                    <button
                      key={srv.id}
                      type="button"
                      onClick={() => toggleScope(srv.slug)}
                      className={`px-3 py-1.5 rounded-lg text-xs font-medium border transition ${
                        active
                          ? "bg-primary text-white border-transparent"
                          : "bg-slate-50 dark:bg-slate-800 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-700 hover:bg-slate-100"
                      }`}
                    >
                      {isAm ? srv.title : srv.slug}
                    </button>
                  );
                })}
              </div>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div>
                <label className="label">{tr("Full Name / Company")}</label>
                <input
                  required
                  className="input"
                  placeholder={isAm ? "ለምሳሌ፡ ዳዊት በቀለ" : "e.g. Dawit Bekele / Atlas Properties"}
                  value={form.name}
                  onChange={(e) => setForm({ ...form, name: e.target.value })}
                />
              </div>
              <div>
                <label className="label">{tr("Phone Number")}</label>
                <input
                  required
                  className="input"
                  placeholder="+251 9..."
                  value={form.phone}
                  onChange={(e) => setForm({ ...form, phone: e.target.value })}
                />
              </div>
              <div>
                <label className="label">{tr("Email Address")}</label>
                <input
                  type="email"
                  required
                  className="input"
                  placeholder="client@company.com"
                  value={form.email}
                  onChange={(e) => setForm({ ...form, email: e.target.value })}
                />
              </div>
              <div>
                <label className="label">{tr("Package / Engagement Type")}</label>
                <select
                  className="input"
                  value={form.service}
                  onChange={(e) => setForm({ ...form, service: e.target.value })}
                >
                  <option value="Turnkey Interior Finishing">{isAm ? "ሙሉ የውስጥ ማጠናቀቂያ (Turnkey)" : "Turnkey Interior Finishing"}</option>
                  {cms.services.map((s) => (
                    <option key={s.id} value={s.slug}>
                      {s.title}
                    </option>
                  ))}
                  <option value="Commercial Fit-Out">{isAm ? "የንግድ ማጠናቀቂያ" : "Commercial Fit-Out"}</option>
                  <option value="Executive Residence">{isAm ? "ዘመናዊ መኖሪያ ቤት" : "Executive Residence"}</option>
                  <option value="Luxury Flagship / Hospitality">{isAm ? "ላግዠሪ / ሆቴል" : "Luxury Flagship / Hospitality"}</option>
                </select>
              </div>
              <div>
                <label className="label">{tr("Site Location")}</label>
                <input
                  className="input"
                  placeholder={isAm ? "ቦሌ፣ ካዛንቺስ..." : "e.g. Bole, Kazanchis, Old Airport"}
                  value={form.location}
                  onChange={(e) => setForm({ ...form, location: e.target.value })}
                />
              </div>
              <div>
                <label className="label">{tr("Target Budget (Optional)")}</label>
                <input
                  type="number"
                  min="0"
                  className="input"
                  placeholder="1500000"
                  value={form.budget}
                  onChange={(e) => setForm({ ...form, budget: e.target.value })}
                />
              </div>
            </div>

            <div>
              <label className="label">{tr("Project Notes & Approximate Floor Area (m²)")}</label>
              <textarea
                rows={3}
                className="input"
                placeholder={isAm ? "የህንጻውን አይነት፣ ስፋት በሜ² ወይም የሚፈልጉትን ቁሳቁስ ይግለጹ..." : "Share building type, floor area in m², target handover date, or material preferences..."}
                value={form.notes}
                onChange={(e) => setForm({ ...form, notes: e.target.value })}
              />
            </div>

            <button type="submit" disabled={submitting} className="btn-primary w-full sm:w-auto px-6 py-3 text-sm">
              <Send className="w-4 h-4" />
              <span>{submitting ? tr("Submitting Request...") : tr("Request Site Survey & BOQ")}</span>
            </button>
          </form>
        </div>
      </div>
    </div>
  );
}

export default function ContactPage() {
  return (
    <div className="min-h-screen flex flex-col bg-slate-50 dark:bg-slate-950 text-slate-800 dark:text-slate-100">
      <PublicHeader />
      <main className="flex-1">
        <Suspense fallback={<div className="p-12 text-center text-sm text-slate-400">Loading inquiry form...</div>}>
          <ContactFormBody />
        </Suspense>
      </main>
      <PublicFooter />
    </div>
  );
}
