"use client";

import React from "react";
import Link from "next/link";
import { PublicHeader, PublicFooter, usePublicBrand } from "@/components/PublicChrome";
import { useAuth } from "@/context/AuthContext";
import { ArrowRight, CheckCircle2, ClipboardCheck, ShieldCheck } from "lucide-react";

export default function ServicesPage() {
  const { tr } = useAuth();
  const { cms, isAm } = usePublicBrand();

  return (
    <div className="min-h-screen flex flex-col bg-slate-50 dark:bg-slate-950 text-slate-800 dark:text-slate-100">
      <PublicHeader />

      <main className="flex-1">
        {/* Page Banner */}
        <section className="relative overflow-hidden bg-slate-950 text-white py-16">
          <img
            src="/images/craft-joinery.jpg"
            alt="Architectural interior finishing services"
            className="absolute inset-0 w-full h-full object-cover opacity-35"
          />
          <div className="absolute inset-0 bg-gradient-to-r from-slate-950/95 via-slate-950/80 to-slate-950/50" />
          <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 relative space-y-5">
            <div className="text-xs font-bold uppercase tracking-[0.2em] secondary-text-light">
              {isAm ? "አገልግሎቶቻችን" : "Technical Scopes & Specifications"}
            </div>
            <h1 className="text-3xl sm:text-5xl font-extrabold text-white max-w-3xl leading-tight">
              {isAm
                ? "ከመሰረታዊ ፕላስተር እስከ ዘመናዊ የውስጥ ማጠናቀቂያ"
                : "Architectural Finishing & Turnkey Interior Fit-Out Disciplines"}
            </h1>
            <p className="text-sm sm:text-base text-slate-300 max-w-2xl leading-relaxed">
              {isAm
                ? "እያንዳንዱ የማጠናቀቂያ ስራ በመደበኛ የBOQ አሃድ ዋጋ (ሜ²፣ ሜ³፣ በሜትር ወይም በቁጥር) ተሰልቶ በጥብቅ የሌዘር ልኬት ቁጥጥር ይከናወናል።"
                : "Every trade is quantified using standardized unit-rate BOQs (m², m³, lm, or pcs), inspected against strict laser tolerances, and certified cleanly across milestone IPCs."}
            </p>
            <div className="flex flex-wrap gap-2 pt-2">
              {cms.services.map((s) => (
                <a
                  key={s.id}
                  href={`#${s.id}`}
                  className="px-3 py-1.5 rounded-lg bg-white/10 hover:bg-white/20 border border-white/15 text-xs font-medium text-white transition"
                >
                  {isAm ? s.title : s.slug}
                </a>
              ))}
            </div>
          </div>
        </section>

        {/* Detailed Alternating Trade Blocks */}
        <section className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-14 space-y-10">
          {cms.services.map((srv, idx) => (
            <div
              id={srv.id}
              key={srv.id}
              className="card rounded-2xl overflow-hidden grid grid-cols-1 lg:grid-cols-12 items-stretch scroll-mt-28 hover:shadow-xl transition"
            >
              <div className={`lg:col-span-5 relative min-h-[260px] ${idx % 2 === 1 ? "lg:order-2" : ""}`}>
                <img
                  src={srv.image}
                  alt={srv.title}
                  className={`w-full h-full object-cover ${srv.imagePos || "object-center"}`}
                />
                <div className="absolute top-4 left-4 px-3 py-1 rounded-full bg-slate-950/75 border secondary-tint-border secondary-text-light text-xs font-semibold backdrop-blur-sm">
                  0{idx + 1} · {isAm ? "መለኪያ" : "Unit"}: {srv.unitLabel}
                </div>
              </div>

              <div className="lg:col-span-7 p-7 sm:p-9 flex flex-col justify-between space-y-5">
                <div className="space-y-3">
                  <div className="flex flex-wrap items-center justify-between gap-2">
                    <span className="text-xs font-bold uppercase tracking-wider text-secondary">
                      {srv.tagline}
                    </span>
                    <span className="text-xs text-slate-400">
                      {isAm ? "የስራ ጊዜ" : "Typical Schedule"}: {srv.leadTime}
                    </span>
                  </div>
                  <h2 className="text-2xl font-bold text-slate-900 dark:text-white">
                    {srv.title}
                  </h2>
                  <p className="text-sm text-slate-600 dark:text-slate-300 leading-relaxed">
                    {srv.description}
                  </p>

                  <div className="pt-2 space-y-2.5">
                    <div className="text-xs font-bold uppercase tracking-wider text-slate-400 flex items-center gap-1.5">
                      <ClipboardCheck className="w-3.5 h-3.5 text-primary" />
                      <span>{tr("Material & Installation Standard")}</span>
                    </div>
                    <div className="grid grid-cols-1 sm:grid-cols-2 gap-2 text-xs text-slate-600 dark:text-slate-300">
                      {srv.specs.map((sp) => (
                        <div key={sp} className="flex items-start gap-2">
                          <CheckCircle2 className="w-3.5 h-3.5 text-emerald-500 shrink-0 mt-0.5" />
                          <span>{sp}</span>
                        </div>
                      ))}
                    </div>
                  </div>
                </div>

                <div className="pt-4 border-t border-slate-100 dark:border-slate-800 flex flex-wrap items-center justify-between gap-3">
                  <div className="flex items-center gap-2 text-xs text-slate-500">
                    <ShieldCheck className="w-4 h-4 text-primary shrink-0" />
                    <span>{isAm ? "የጥራት ፍተሻ" : "QA Protocol"}: {srv.qaCheck}</span>
                  </div>
                  <Link
                    href={`/contact?service=${encodeURIComponent(srv.slug)}`}
                    className="btn-primary text-xs py-2.5 px-4 shrink-0"
                  >
                    <span>{tr("Request BOQ Quote")}</span>
                    <ArrowRight className="w-3.5 h-3.5" />
                  </Link>
                </div>
              </div>
            </div>
          ))}
        </section>
      </main>

      <PublicFooter />
    </div>
  );
}
