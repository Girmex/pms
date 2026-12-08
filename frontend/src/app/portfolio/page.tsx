"use client";

import React, { useState } from "react";
import Link from "next/link";
import { PublicHeader, PublicFooter, usePublicBrand } from "@/components/PublicChrome";
import { PortfolioCaseStudyModal } from "@/components/PortfolioCaseStudyModal";
import { useAuth } from "@/context/AuthContext";
import { PortfolioProject, getProjectGallery } from "@/lib/finishingData";
import { MapPin, Ruler, Clock, ArrowRight, Maximize2, Images } from "lucide-react";

const SECTORS = ["All", "Commercial", "Residential", "Hospitality"] as const;

export default function PortfolioPage() {
  const { tr } = useAuth();
  const { cms, isAm } = usePublicBrand();
  const [sector, setSector] = useState<(typeof SECTORS)[number]>("All");
  const [activeProject, setActiveProject] = useState<PortfolioProject | null>(null);

  const filtered =
    sector === "All"
      ? cms.portfolio
      : cms.portfolio.filter((p) => p.sector === sector);

  return (
    <div className="min-h-screen flex flex-col bg-slate-50 dark:bg-slate-950 text-slate-800 dark:text-slate-100">
      <PublicHeader />

      <main className="flex-1">
        <section className="relative overflow-hidden bg-slate-950 text-white py-16">
          <img
            src="/images/craft-stone.jpg"
            alt="Architectural finishing portfolio showcase"
            className="absolute inset-0 w-full h-full object-cover opacity-35"
          />
          <div className="absolute inset-0 bg-gradient-to-r from-slate-950/95 via-slate-950/80 to-slate-950/50" />
          <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 relative flex flex-col md:flex-row md:items-end justify-between gap-6">
            <div className="space-y-3 max-w-2xl">
              <div className="text-xs font-bold uppercase tracking-[0.2em] secondary-text-light">{tr("Delivered Landmarks")}</div>
              <h1 className="text-3xl sm:text-5xl font-extrabold text-white">
                {tr("Architectural Finishing Portfolio")}
              </h1>
              <p className="text-sm sm:text-base text-slate-300">
                {isAm
                  ? "በመላው ኢትዮጵያ በከፍተኛ ትክክለኛነት የተጠናቀቁ የንግድ ህንጻዎችን፣ መኖሪያ ቤቶችን እና ሆቴሎችን ይመልከቱ።"
                  : "Inspect completed corporate headquarters, luxury villas, and hospitality lounges delivered with precision tolerances across Ethiopia."}
              </p>
            </div>
            <div className="flex flex-wrap gap-2">
              {SECTORS.map((sec) => (
                <button
                  key={sec}
                  type="button"
                  onClick={() => setSector(sec)}
                  className={`px-4 py-2 rounded-lg text-xs font-semibold border transition ${
                    sector === sec
                      ? "bg-primary text-white border-transparent shadow-sm"
                      : "bg-white/10 text-white border-white/20 hover:bg-white/20"
                  }`}
                >
                  {tr(sec)}
                </button>
              ))}
            </div>
          </div>
        </section>

        <section className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-14 grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-7">
          {filtered.map((proj) => (
            <article key={proj.id} className="group card rounded-2xl overflow-hidden flex flex-col hover:shadow-2xl hover:-translate-y-0.5 transition-all duration-300">
              <button
                type="button"
                onClick={() => setActiveProject(proj)}
                className="relative h-60 w-full overflow-hidden text-left"
              >
                <img
                  src={proj.image}
                  alt={proj.title}
                  className={`w-full h-full object-cover ${proj.imagePos || "object-center"} group-hover:scale-105 transition-transform duration-700`}
                />
                <div className="absolute inset-0 bg-gradient-to-t from-slate-950/85 via-slate-950/20 to-transparent" />
                {getProjectGallery(proj).length > 1 && (
                  <div className="absolute top-3 left-3 inline-flex items-center gap-1 px-2.5 py-1 rounded-full bg-slate-950/75 text-white text-[11px] font-semibold backdrop-blur-sm border border-white/15">
                    <Images className="w-3 h-3 text-secondary" />
                    <span>{getProjectGallery(proj).length} {isAm ? "ፎቶዎች" : "Photos"}</span>
                  </div>
                )}
                <div className="absolute top-3 right-3 p-2 rounded-lg bg-slate-950/65 text-white opacity-0 group-hover:opacity-100 transition">
                  <Maximize2 className="w-4 h-4" />
                </div>
                <div className="absolute bottom-3 left-4 right-4 text-white">
                  <span className="text-[11px] font-bold uppercase tracking-wider secondary-text-light">
                    {tr(proj.sector)} · {proj.year}
                  </span>
                  <h2 className="text-lg font-bold leading-snug mt-0.5">{proj.title}</h2>
                </div>
              </button>

              <div className="p-6 flex-1 flex flex-col justify-between space-y-5">
                <div className="space-y-3">
                  <p className="text-sm text-slate-600 dark:text-slate-300 leading-relaxed">{proj.summary}</p>
                  <div className="grid grid-cols-3 gap-2 pt-2 text-xs text-slate-500">
                    <div className="flex items-center gap-1"><MapPin className="w-3.5 h-3.5 text-primary shrink-0" /> <span className="truncate">{proj.location}</span></div>
                    <div className="flex items-center gap-1"><Ruler className="w-3.5 h-3.5 text-primary shrink-0" /> <span>{proj.areaSqm.toLocaleString()} {isAm ? "ሜ²" : "m²"}</span></div>
                    <div className="flex items-center gap-1"><Clock className="w-3.5 h-3.5 text-primary shrink-0" /> <span>{proj.duration}</span></div>
                  </div>
                </div>
                <div className="pt-4 border-t border-slate-100 dark:border-slate-800 space-y-3">
                  <div className="flex flex-wrap gap-1.5">
                    {proj.scopes.map((sc) => (
                      <span key={sc} className="px-2 py-0.5 rounded bg-slate-100 dark:bg-slate-800 text-[11px] text-slate-600 dark:text-slate-300">
                        {sc}
                      </span>
                    ))}
                  </div>
                  <div className="flex items-center justify-between pt-1">
                    <button
                      type="button"
                      onClick={() => setActiveProject(proj)}
                      className="text-xs font-semibold text-slate-700 dark:text-slate-200 hover:text-primary"
                    >
                      {tr("Inspect Case Study")}
                    </button>
                    <Link
                      href={`/contact?service=${encodeURIComponent(proj.sector + " Fit-Out")}`}
                      className="text-xs font-semibold text-primary hover:underline inline-flex items-center gap-1"
                    >
                      {tr("Quote Similar")} <ArrowRight className="w-3.5 h-3.5" />
                    </Link>
                  </div>
                </div>
              </div>
            </article>
          ))}
        </section>
      </main>

      <PublicFooter />

      <PortfolioCaseStudyModal project={activeProject} onClose={() => setActiveProject(null)} />
    </div>
  );
}
