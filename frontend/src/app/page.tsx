"use client";

import React, { useState } from "react";
import Link from "next/link";
import { PublicHeader, PublicFooter, usePublicBrand } from "@/components/PublicChrome";
import { PortfolioCaseStudyModal } from "@/components/PortfolioCaseStudyModal";
import { PortfolioProject, getProjectGallery } from "@/lib/finishingData";
import { useAuth } from "@/context/AuthContext";
import {
  ArrowRight,
  ArrowUpRight,
  CheckCircle2,
  ShieldCheck,
  Sparkles,
  Ruler,
  FileSpreadsheet,
  Hammer,
  Award,
  Star,
  ChevronDown,
  Maximize2,
  Images,
  Layers,
  MapPin,
} from "lucide-react";

const PROCESS_STEPS = [
  {
    step: "01",
    title: "Site Survey & Laser Take-Off",
    titleAm: "የሳይት ጥናት እና በሌዘር ልኬት",
    desc: "Our Site Engineers inspect slab tolerances, moisture levels, and MEP rough-ins to produce exact site measurements.",
    descAm: "የሳይት መሃንዲሶቻችን የወለል ደረጃ፣ እርጥበት እና የMEP መስመሮችን ፈትሸው ትክክለኛ ልኬት ያዘጋጃሉ።",
    icon: Ruler,
  },
  {
    step: "02",
    title: "Itemized BOQ Proposal",
    titleAm: "ዝርዝር የBOQ ዋጋ ግምት",
    desc: "Receive a section-by-section Bill of Quantities detailing materials, unit rates, and timelines with zero hidden costs.",
    descAm: "የቁሳቁስ፣ የአሃድ ዋጋ እና የጊዜ ሰሌዳ በግልጽ የያዘ ዝርዝር BOQ ያለምንም የተደበቀ ወጪ ያገኛሉ።",
    icon: FileSpreadsheet,
  },
  {
    step: "03",
    title: "Milestone Execution (IPC)",
    titleAm: "በደረጃ (IPC) የተደገፈ ትግበራ",
    desc: "Master crews execute gypsum, stone, joinery, and glazing with progress certified strictly by completed work stages.",
    descAm: "ባለሙያ ቡድኖቻችን ስራውን ያከናውናሉ፤ ክፍያም በተጠናቀቀ የስራ ደረጃ ብቻ ይጸድቃል።",
    icon: Hammer,
  },
  {
    step: "04",
    title: "Snag-Free Handover",
    titleAm: "ጉድለት አልባ ርክክብ እና ዋስትና",
    desc: "3-stage QA inspection, stone sealing, as-built schedules, and a 5-year structural finishing defect warranty.",
    descAm: "የ3-ደረጃ የጥራት ፍተሻ፣ የድንጋይ ሲሊንግ እና የ5-ዓመት የስራ ጥራት ዋስትና እንሰጣለን።",
    icon: Award,
  },
];

const MATERIAL_SWATCHES = [
  {
    name: "Calacatta Marble",
    nameAm: "ካላካታ ማርብል",
    spec: "Bookmatched · 20mm Slab",
    specAm: "ቡክ-ማችድ · 20ሚሜ ስላብ",
    swatchClass: "bg-gradient-to-br from-slate-100 via-white to-slate-300 border-slate-300",
  },
  {
    name: "Oiled American Walnut",
    nameAm: "የዋልነት እንጨት",
    spec: "CNC Fluted · 2K Matte UV",
    specAm: "CNC ፍሉትድ · 2K UV",
    swatchClass: "bg-gradient-to-br from-amber-900 via-amber-800 to-stone-900 border-amber-800",
  },
  {
    name: "Acoustic Gypsum",
    nameAm: "አኮስቲክ ጂፕሰም",
    spec: "Shadow-Gap · ±1.5mm Laser",
    specAm: "ሻዶው ጋፕ · ±1.5ሚሜ ሌዘር",
    swatchClass: "bg-gradient-to-br from-stone-200 via-stone-100 to-slate-200 border-stone-300",
  },
  {
    name: "Anodized Structural Black",
    nameAm: "ብላክ አሉሚኒየም",
    spec: "Thermal Break · STC 44 Glass",
    specAm: "ቴርማል ብሬክ · STC 44",
    swatchClass: "bg-gradient-to-br from-slate-800 via-slate-900 to-black border-slate-700",
  },
];

export default function PublicLandingPage() {
  const { user, tr } = useAuth();
  const { cms, brandName, isAm } = usePublicBrand();
  const [selectedTier, setSelectedTier] = useState<"commercial" | "executive" | "luxury">("executive");
  const [openFaq, setOpenFaq] = useState<number>(0);
  const [activeProject, setActiveProject] = useState<PortfolioProject | null>(null);

  const activeTier = cms.tiers.find((t) => t.id === selectedTier) || cms.tiers[0];
  const featuredProject = cms.portfolio[0];
  const secondaryProjects = cms.portfolio.slice(1, 3);

  return (
    <div className="min-h-screen flex flex-col bg-slate-50 dark:bg-slate-950 text-slate-800 dark:text-slate-100">
      <PublicHeader />

      <main className="flex-1">
        {/* Cinematic Architectural Monograph Hero */}
        <section className="relative overflow-hidden bg-slate-950 text-white">
          <img
            src={cms.hero.hero_image || "/images/hero-atrium.jpg"}
            alt="Luxury architectural atrium and interior finishing"
            className="absolute inset-0 w-full h-full object-cover object-center scale-[1.02] opacity-60"
          />
          <div className="absolute inset-0 bg-gradient-to-r from-slate-950/95 via-slate-950/75 to-slate-950/35" />
          <div className="absolute inset-0 bg-gradient-to-t from-slate-950 via-transparent to-slate-950/30" />

          <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 pt-16 pb-14 lg:pt-24 lg:pb-20 relative">
            <div className="grid grid-cols-1 lg:grid-cols-12 gap-10 lg:gap-12 items-end">
              {/* Left Editorial Headline Block */}
              <div className="lg:col-span-7 space-y-6 animate-fade-up">
                <div className="inline-flex items-center gap-2 px-3.5 py-1.5 rounded-full bg-white/10 backdrop-blur-md border secondary-tint-border text-xs font-semibold secondary-text-light">
                  <Sparkles className="w-3.5 h-3.5 text-secondary" />
                  <span>{isAm ? cms.hero.badge_am : cms.hero.badge}</span>
                </div>

                <h1 className="text-4xl sm:text-5xl lg:text-[3.75rem] font-extrabold tracking-tight text-white leading-[1.06]">
                  {isAm ? (
                    cms.hero.title_am
                  ) : (
                    <>
                      {cms.hero.title_start}{" "}
                      <span className="font-display italic font-semibold text-primary">
                        {cms.hero.title_highlight}
                      </span>{" "}
                      {cms.hero.title_end}
                    </>
                  )}
                </h1>

                <p className="text-base sm:text-lg text-slate-200/95 leading-relaxed max-w-xl">
                  {isAm ? cms.hero.subtitle_am : cms.hero.subtitle}
                </p>

                <div className="flex flex-wrap items-center gap-3.5 pt-2">
                  <Link
                    href="/contact"
                    className="btn-primary px-6 py-3.5 text-sm font-semibold rounded-xl shadow-xl shadow-slate-950/40 hover:scale-[1.01] transition"
                  >
                    <span>{cms.hero.cta_primary}</span>
                    <ArrowRight className="w-4 h-4" />
                  </Link>
                  <Link
                    href="/portfolio"
                    className="inline-flex items-center justify-center gap-2 px-6 py-3.5 rounded-xl border border-white/25 bg-white/10 backdrop-blur-md text-white font-semibold text-sm hover:bg-white/20 transition"
                  >
                    <span>{cms.hero.cta_secondary}</span>
                    <ArrowUpRight className="w-4 h-4 opacity-80" />
                  </Link>
                </div>
              </div>

              {/* Right Floating Studio Brief & Live Portal Highlight Card */}
              <div className="lg:col-span-5 animate-fade-up-delay">
                <div className="rounded-2xl bg-slate-950/75 backdrop-blur-xl border border-white/15 overflow-hidden shadow-2xl">
                  <div className="h-[2px] w-full accent-divider" />
                  <div className="p-6 space-y-5">
                  <div className="flex items-center justify-between border-b border-white/10 pb-3.5">
                    <div>
                      <div className="text-[10px] font-bold uppercase tracking-[0.2em] secondary-text-light">
                        {isAm ? "የዲጂታል BOQ እና IPC አሰራር" : "PRE-CONTRACT TO HANDOVER"}
                      </div>
                      <div className="text-sm font-bold text-white mt-0.5">
                        {brandName} {isAm ? "የጥራት ደረጃ" : "Engineering Standard"}
                      </div>
                    </div>
                    <span className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full secondary-tint border secondary-tint-border text-[11px] font-semibold secondary-text-light">
                      <span className="w-1.5 h-1.5 rounded-full bg-secondary animate-pulse" />
                      {isAm ? "ቀጥታ ፖርታል" : "Live Portal"}
                    </span>
                  </div>

                  <div className="grid grid-cols-2 gap-3 text-xs">
                    <div className="p-3 rounded-xl bg-white/5 border border-white/10">
                      <div className="text-slate-400 text-[11px]">{isAm ? "የሌዘር ትክክለኛነት" : "Laser Tolerance"}</div>
                      <div className="text-white font-bold text-sm mt-0.5">±1.5 mm Datum</div>
                    </div>
                    <div className="p-3 rounded-xl bg-white/5 border border-white/10">
                      <div className="text-slate-400 text-[11px]">{isAm ? "የዋጋ ግልጽነት" : "BOQ Transparency"}</div>
                      <div className="text-white font-bold text-sm mt-0.5">{isAm ? "100% ዝርዝር" : "Itemized Pre-Deal"}</div>
                    </div>
                  </div>

                  <div className="flex items-center justify-between pt-1 text-xs">
                    <span className="text-slate-300">
                      {isAm ? "ከውል በፊት BOQ ይገምግሙ፣ በIPC ይክፈሉ" : "Agree itemized BOQ online before contracting"}
                    </span>
                    <Link
                      href={user ? "/portal" : "/portal/login"}
                      className="text-primary font-semibold hover:underline inline-flex items-center gap-1 shrink-0"
                    >
                      <span>{user ? (isAm ? "ፖርታል" : "Portal") : (isAm ? "ግባ" : "Sign In")}</span>
                      <ArrowRight className="w-3.5 h-3.5" />
                    </Link>
                  </div>
                  </div>
                </div>
              </div>
            </div>

            {/* Bottom Glassmorphic Credentials Ribbon */}
            <div className="mt-12 lg:mt-16 grid grid-cols-2 lg:grid-cols-4 divide-y lg:divide-y-0 lg:divide-x divide-white/10 rounded-2xl bg-slate-900/70 backdrop-blur-xl border border-white/15 overflow-hidden">
              {cms.hero.stats.map((st, idx) => (
                <div key={idx} className="p-5 sm:px-6">
                  <div
                    className={`text-2xl sm:text-3xl font-extrabold tracking-tight ${
                      st.accent === "primary"
                        ? "text-primary"
                        : st.accent === "emerald"
                        ? "secondary-text-light"
                        : "text-white"
                    }`}
                  >
                    {st.value}
                  </div>
                  <div className="text-xs text-slate-300 mt-1 font-medium">{st.label}</div>
                </div>
              ))}
            </div>
          </div>
        </section>

        {/* Architectural Craftsmanship & Materiality Bento Split */}
        <section className="relative bg-architectural-grid border-b border-slate-200/70 dark:border-slate-800/70">
          <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-20 lg:py-24 grid grid-cols-1 lg:grid-cols-12 gap-12 lg:gap-14 items-center">
            <div className="lg:col-span-6 relative">
              <div className="rounded-3xl overflow-hidden shadow-2xl border border-slate-200 dark:border-slate-800 bg-slate-900">
                <img
                  src={cms.about.image}
                  alt="Bookmatched stone cladding craftsmanship"
                  className="w-full h-[440px] object-cover hover:scale-105 transition-transform duration-700"
                />
              </div>
              <div className="hidden sm:flex items-center gap-3.5 card px-5 py-4 rounded-2xl absolute -bottom-6 right-6 shadow-2xl border-slate-200/90 dark:border-slate-700">
                <div
                  className="w-11 h-11 rounded-xl flex items-center justify-center text-white shrink-0 shadow-sm"
                  style={{ backgroundColor: "var(--secondary-color)" }}
                >
                  <ShieldCheck className="w-5 h-5" />
                </div>
                <div>
                  <div className="text-sm font-bold text-slate-900 dark:text-white">{cms.about.badge_title}</div>
                  <div className="text-xs text-slate-500">{cms.about.badge_subtitle}</div>
                </div>
              </div>
            </div>

            <div className="lg:col-span-6 space-y-6">
              <div className="inline-flex items-center gap-2 text-xs font-bold uppercase tracking-[0.2em] text-secondary">
                <Layers className="w-3.5 h-3.5" />
                <span>{cms.about.eyebrow}</span>
              </div>
              <h2 className="text-3xl sm:text-4xl font-extrabold tracking-tight text-slate-900 dark:text-white leading-[1.15]">
                {cms.about.title}
              </h2>
              <p className="text-sm sm:text-base text-slate-600 dark:text-slate-300 leading-relaxed">
                {cms.about.description}
              </p>

              {/* Material Palette Tactile Bento Strip */}
              <div className="grid grid-cols-2 sm:grid-cols-4 gap-2.5 pt-1">
                {MATERIAL_SWATCHES.map((m) => (
                  <div
                    key={m.name}
                    className="p-2.5 rounded-xl bg-white dark:bg-slate-900 border border-slate-200 dark:border-slate-800 shadow-sm space-y-2"
                  >
                    <div className={`h-8 w-full rounded-lg border ${m.swatchClass}`} />
                    <div>
                      <div className="text-[11px] font-bold text-slate-900 dark:text-white leading-tight">
                        {isAm ? m.nameAm : m.name}
                      </div>
                      <div className="text-[10px] text-slate-500 truncate mt-0.5">
                        {isAm ? m.specAm : m.spec}
                      </div>
                    </div>
                  </div>
                ))}
              </div>

              <div className="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-1 text-sm">
                {cms.about.highlights.map((pt) => (
                  <div key={pt} className="flex items-center gap-2.5 text-slate-700 dark:text-slate-200 font-medium">
                    <CheckCircle2 className="w-4 h-4 text-primary shrink-0" />
                    <span>{pt}</span>
                  </div>
                ))}
              </div>
              <div className="pt-2">
                <Link href="/about" className="btn-secondary text-xs font-semibold py-2.5 px-5 rounded-xl">
                  <span>{isAm ? "የምህንድስና እና የጥራት አሰራራችን" : "Our Engineering & QA Protocol"}</span>
                  <ArrowRight className="w-3.5 h-3.5" />
                </Link>
              </div>
            </div>
          </div>
        </section>

        {/* Six Specialized Architectural Finishing Trades */}
        <section className="bg-white dark:bg-slate-900/40 py-20 lg:py-24 border-b border-slate-200 dark:border-slate-800">
          <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 space-y-10">
            <div className="flex flex-wrap items-end justify-between gap-4">
              <div className="space-y-2 max-w-2xl">
                <div className="text-xs font-bold uppercase tracking-[0.2em] text-primary">
                  {isAm ? "የማጠናቀቂያ አገልግሎቶች" : "Architectural Finishing Trades"}
                </div>
                <h2 className="text-3xl sm:text-4xl font-extrabold tracking-tight text-slate-900 dark:text-white">
                  {isAm ? "ስድስት ልዩ የማጠናቀቂያ ዘርፎች በአንድ ቅንጅት" : "Six Specialized Trades. Executed In Sync."}
                </h2>
              </div>
              <Link href="/services" className="btn-secondary text-xs font-semibold py-2.5 px-4 rounded-xl">
                <span>{tr("Full Technical Specs")}</span>
                <ArrowRight className="w-3.5 h-3.5" />
              </Link>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
              {cms.services.map((srv, idx) => (
                <div
                  key={srv.id}
                  className="group card rounded-2xl overflow-hidden flex flex-col justify-between hover:shadow-2xl hover:-translate-y-0.5 transition-all duration-300"
                >
                  <div>
                    <div className="relative h-52 overflow-hidden bg-slate-900">
                      <img
                        src={srv.image}
                        alt={srv.title}
                        className={`w-full h-full object-cover ${srv.imagePos || "object-center"} group-hover:scale-105 transition-transform duration-700`}
                      />
                      <div className="absolute inset-0 bg-gradient-to-t from-slate-950/85 via-slate-950/20 to-transparent" />
                      <div className="absolute top-3.5 left-4 px-2.5 py-1 rounded-lg bg-slate-950/75 backdrop-blur-md border secondary-tint-border text-[11px] font-bold secondary-text-light">
                        0{idx + 1}
                      </div>
                      <div className="absolute bottom-3.5 left-4 right-4 flex items-center justify-between text-[11px] font-semibold text-white">
                        <span className="px-2.5 py-0.5 rounded-full bg-slate-950/75 backdrop-blur-sm border border-white/20">
                          {isAm ? "መለኪያ" : "Unit"}: {srv.unitLabel}
                        </span>
                        <span className="text-slate-200">{srv.leadTime}</span>
                      </div>
                    </div>
                    <div className="p-6 space-y-2.5">
                      <h3 className="text-lg font-bold text-slate-900 dark:text-white group-hover:text-primary transition-colors">
                        {srv.title}
                      </h3>
                      <p className="text-sm text-slate-600 dark:text-slate-300 leading-relaxed">
                        {srv.description}
                      </p>
                    </div>
                  </div>
                  <div className="px-6 py-3.5 border-t border-slate-100 dark:border-slate-800 flex items-center justify-between text-xs bg-slate-50/70 dark:bg-slate-900/60">
                    <Link href={`/services#${srv.id}`} className="font-semibold text-slate-600 dark:text-slate-300 hover:text-primary transition">
                      {tr("Inspect Specs")}
                    </Link>
                    <Link href={`/contact?service=${encodeURIComponent(srv.slug)}`} className="text-primary font-bold hover:underline">
                      {tr("Request BOQ →")}
                    </Link>
                  </div>
                </div>
              ))}
            </div>
          </div>
        </section>

        {/* Finish Grade Comparator & Execution Methodology */}
        <section className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-20 lg:py-24">
          <div className="grid grid-cols-1 lg:grid-cols-12 gap-10 lg:gap-12 items-start">
            <div className="lg:col-span-7 space-y-5">
              <div className="text-xs font-bold uppercase tracking-[0.2em] text-primary">{tr("Specification Matrix")}</div>
              <h2 className="text-3xl font-extrabold tracking-tight text-slate-900 dark:text-white">
                {tr("Compare Turnkey Finish Grades")}
              </h2>
              <p className="text-sm text-slate-600 dark:text-slate-300">
                {isAm
                  ? "በQS ቡድናችን የተዘጋጁትን የእቃ እና የማጠናቀቂያ ደረጃዎች ለማወዳደር ከታች አንዱን ይምረጡ።"
                  : "Select an asset class below to inspect typical material specifications and finishes prepared by our Quantity Surveying desk."}
              </p>

              <div className="flex flex-wrap gap-2">
                {cms.tiers.map((tier) => (
                  <button
                    key={tier.id}
                    type="button"
                    onClick={() => setSelectedTier(tier.id)}
                    className={`px-4 py-2.5 rounded-xl text-xs font-semibold border transition ${
                      selectedTier === tier.id
                        ? "bg-primary text-white border-transparent shadow-md"
                        : "bg-white dark:bg-slate-900 text-slate-700 dark:text-slate-300 border-slate-200 dark:border-slate-800 hover:bg-slate-50"
                    }`}
                  >
                    {tier.name}
                  </button>
                ))}
              </div>

              <div className="card rounded-2xl p-6 sm:p-7 space-y-5">
                <div className="flex flex-wrap items-center justify-between gap-2 border-b border-slate-100 dark:border-slate-800 pb-4">
                  <div>
                    <h3 className="text-lg font-bold text-slate-900 dark:text-white">{activeTier.name}</h3>
                    <div className="text-xs text-slate-500 mt-0.5">{activeTier.subtitle}</div>
                  </div>
                  <span className="text-xs font-semibold px-3 py-1 rounded-full secondary-tint border secondary-tint-border">
                    {activeTier.rateRange}
                  </span>
                </div>

                <p className="text-xs text-slate-500 dark:text-slate-400">{activeTier.idealFor}</p>

                <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                  {activeTier.specsTable.map((row) => (
                    <div key={row.trade} className="p-3.5 rounded-xl bg-slate-50 dark:bg-slate-800/60 border border-slate-100 dark:border-slate-800">
                      <div className="text-[11px] font-bold uppercase tracking-wider text-primary">{row.trade}</div>
                      <div className="text-xs text-slate-700 dark:text-slate-200 mt-1 font-medium">{row.detail}</div>
                    </div>
                  ))}
                </div>

                <div className="pt-1 flex flex-wrap items-center justify-between gap-3">
                  <span className="text-xs text-slate-400">
                    {isAm ? "ስራ ከመጀመሩ በፊት የእቃ ናሙናዎች ይቀርባሉ" : "Custom material samples presented before mobilization"}
                  </span>
                  <Link href={`/contact?service=${encodeURIComponent(activeTier.name)}`} className="btn-primary text-xs py-2.5 px-5 rounded-xl">
                    {isAm ? `የ${activeTier.name} ዋጋ ይጠይቁ` : `Request ${activeTier.name} Quote`} <ArrowRight className="w-3.5 h-3.5" />
                  </Link>
                </div>
              </div>
            </div>

            <div className="lg:col-span-5 space-y-5">
              <div className="text-xs font-bold uppercase tracking-[0.2em] text-primary">{tr("Execution Methodology")}</div>
              <h2 className="text-3xl font-extrabold tracking-tight text-slate-900 dark:text-white">
                {tr("How Every Project Runs")}
              </h2>
              <div className="space-y-3.5">
                {PROCESS_STEPS.map((st) => {
                  const Icon = st.icon;
                  return (
                    <div key={st.step} className="card rounded-2xl p-4 flex items-start gap-4 hover:shadow-md transition">
                      <div className="w-11 h-11 rounded-xl theme-tint flex items-center justify-center shrink-0">
                        <Icon className="w-5 h-5" />
                      </div>
                      <div>
                        <div className="flex items-center gap-2">
                          <span className="text-[11px] font-bold text-secondary tracking-wider">
                            {isAm ? `ደረጃ ${st.step}` : `STEP ${st.step}`}
                          </span>
                          <h3 className="text-sm font-bold text-slate-900 dark:text-white">{isAm ? st.titleAm : st.title}</h3>
                        </div>
                        <p className="text-xs text-slate-500 dark:text-slate-400 mt-1 leading-relaxed">{isAm ? st.descAm : st.desc}</p>
                      </div>
                    </div>
                  );
                })}
              </div>
            </div>
          </div>
        </section>

        {/* Curated Architectural Portfolio Mosaic */}
        <section className="border-y border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900/40 py-20 lg:py-24">
          <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 space-y-10">
            <div className="flex flex-wrap items-end justify-between gap-4">
              <div className="space-y-2">
                <div className="text-xs font-bold uppercase tracking-[0.2em] text-primary">{tr("Selected Works")}</div>
                <h2 className="text-3xl sm:text-4xl font-extrabold tracking-tight text-slate-900 dark:text-white">
                  {tr("Delivered Corporate, Residential & Hospitality Spaces")}
                </h2>
              </div>
              <Link href="/portfolio" className="btn-secondary text-xs font-semibold py-2.5 px-4 rounded-xl">
                {isAm ? `ሁሉንም ${cms.portfolio.length} ፕሮጀክቶች ይመልከቱ` : `View All ${cms.portfolio.length} Projects`} <ArrowRight className="w-3.5 h-3.5" />
              </Link>
            </div>

            {featuredProject && (
              <div className="grid grid-cols-1 lg:grid-cols-12 gap-6 items-stretch">
                {/* Featured Landmark Project Bento Card */}
                <button
                  key={featuredProject.id}
                  type="button"
                  onClick={() => setActiveProject(featuredProject)}
                  className="lg:col-span-7 group card rounded-3xl overflow-hidden text-left flex flex-col hover:shadow-2xl transition duration-300"
                >
                  <div className="relative h-72 sm:h-96 w-full overflow-hidden bg-slate-900">
                    <img
                      src={featuredProject.image}
                      alt={featuredProject.title}
                      className={`w-full h-full object-cover ${featuredProject.imagePos || "object-center"} group-hover:scale-105 transition-transform duration-700`}
                    />
                    <div className="absolute inset-0 bg-gradient-to-t from-slate-950/90 via-slate-950/25 to-transparent" />
                    {getProjectGallery(featuredProject).length > 1 && (
                      <div className="absolute top-4 left-4 inline-flex items-center gap-1.5 px-3 py-1 rounded-full bg-slate-950/75 text-white text-[11px] font-semibold backdrop-blur-md border border-white/15">
                        <Images className="w-3.5 h-3.5 text-secondary" />
                        <span>{getProjectGallery(featuredProject).length} {isAm ? "ፎቶዎች" : "Photos"}</span>
                      </div>
                    )}
                    <div className="absolute top-4 right-4 p-2.5 rounded-xl bg-slate-950/65 text-white opacity-0 group-hover:opacity-100 transition">
                      <Maximize2 className="w-4 h-4" />
                    </div>
                    <div className="absolute bottom-5 left-6 right-6 text-white space-y-1.5">
                      <span className="inline-block text-[11px] font-bold uppercase tracking-[0.18em] secondary-text-light">
                        {tr(featuredProject.sector)} · {featuredProject.year} · {featuredProject.areaSqm.toLocaleString()} {isAm ? "ሜ²" : "m²"}
                      </span>
                      <h3 className="text-2xl font-extrabold leading-tight">{featuredProject.title}</h3>
                    </div>
                  </div>
                  <div className="p-6 flex-1 flex flex-col justify-between space-y-4 w-full">
                    <p className="text-sm text-slate-600 dark:text-slate-300 leading-relaxed">{featuredProject.summary}</p>
                    <div className="flex flex-wrap items-center justify-between gap-3 pt-3 border-t border-slate-100 dark:border-slate-800 text-xs">
                      <span className="inline-flex items-center gap-1.5 text-slate-500">
                        <MapPin className="w-3.5 h-3.5 text-primary" /> {featuredProject.location}
                      </span>
                      <span className="font-bold text-primary inline-flex items-center gap-1">
                        {isAm ? "ዝርዝር ጉዳይ ጥናት" : "Inspect Full Case Study"} <ArrowRight className="w-3.5 h-3.5" />
                      </span>
                    </div>
                  </div>
                </button>

                {/* Stacked Secondary Portfolio Cards */}
                <div className="lg:col-span-5 grid grid-cols-1 gap-6">
                  {secondaryProjects.map((proj) => (
                    <button
                      key={proj.id}
                      type="button"
                      onClick={() => setActiveProject(proj)}
                      className="group card rounded-2xl overflow-hidden text-left grid grid-cols-1 sm:grid-cols-12 hover:shadow-xl transition duration-300"
                    >
                      <div className="sm:col-span-5 relative min-h-[170px] overflow-hidden bg-slate-900">
                        <img
                          src={proj.image}
                          alt={proj.title}
                          className={`w-full h-full object-cover ${proj.imagePos || "object-center"} group-hover:scale-105 transition-transform duration-700`}
                        />
                        <div className="absolute inset-0 bg-gradient-to-t from-slate-950/70 via-transparent to-transparent" />
                        {getProjectGallery(proj).length > 1 && (
                          <div className="absolute top-2.5 left-2.5 inline-flex items-center gap-1 px-2 py-0.5 rounded-full bg-slate-950/75 text-white text-[10px] font-semibold">
                            <Images className="w-3 h-3 text-secondary" />
                            <span>{getProjectGallery(proj).length}</span>
                          </div>
                        )}
                      </div>
                      <div className="sm:col-span-7 p-5 flex flex-col justify-between space-y-3">
                        <div className="space-y-1.5">
                          <span className="text-[11px] font-bold uppercase tracking-wider text-secondary">
                            {tr(proj.sector)} · {proj.year}
                          </span>
                          <h3 className="text-base font-bold text-slate-900 dark:text-white leading-snug group-hover:text-primary transition-colors">
                            {proj.title}
                          </h3>
                          <p className="text-xs text-slate-600 dark:text-slate-300 line-clamp-2 leading-relaxed">
                            {proj.summary}
                          </p>
                        </div>
                        <div className="flex items-center justify-between text-[11px] text-slate-400 pt-2 border-t border-slate-100 dark:border-slate-800">
                          <span className="truncate">{proj.location}</span>
                          <span className="font-semibold text-primary shrink-0">
                            {proj.areaSqm.toLocaleString()} {isAm ? "ሜ²" : "m²"} →
                          </span>
                        </div>
                      </div>
                    </button>
                  ))}
                </div>
              </div>
            )}
          </div>
        </section>

        {/* Client Testimonials & FAQ */}
        <section className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-20 lg:py-24 space-y-20">
          <div className="space-y-10">
            <div className="text-center max-w-2xl mx-auto space-y-2">
              <div className="text-xs font-bold uppercase tracking-[0.2em] text-primary">{tr("Client Feedback")}</div>
              <h2 className="text-3xl font-extrabold tracking-tight text-slate-900 dark:text-white">
                {tr("Trusted by Developers, Architects & Owners")}
              </h2>
            </div>
            <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
              {cms.testimonials.map((tm) => (
                <div key={tm.author} className="card rounded-2xl p-6 flex flex-col justify-between space-y-5 hover:shadow-lg transition">
                  <div className="space-y-3">
                    <div className="flex gap-1 text-secondary">
                      {[1, 2, 3, 4, 5].map((n) => (
                        <Star key={n} className="w-4 h-4 fill-current" />
                      ))}
                    </div>
                    <p className="text-sm text-slate-700 dark:text-slate-200 leading-relaxed">“{tm.quote}”</p>
                  </div>
                  <div className="pt-4 border-t border-slate-100 dark:border-slate-800">
                    <div className="text-sm font-bold text-slate-900 dark:text-white">{tm.author}</div>
                    <div className="text-xs text-slate-500">{tm.role} · {tm.project}</div>
                  </div>
                </div>
              ))}
            </div>
          </div>

          <div className="grid grid-cols-1 lg:grid-cols-12 gap-10 items-start">
            <div className="lg:col-span-5 space-y-3">
              <div className="text-xs font-bold uppercase tracking-[0.2em] text-primary">{tr("Common Questions")}</div>
              <h2 className="text-3xl font-extrabold tracking-tight text-slate-900 dark:text-white">
                {tr("Before You Award Your Finishing Contract")}
              </h2>
              <p className="text-sm text-slate-600 dark:text-slate-300 leading-relaxed">
                {isAm
                  ? "ግልጽ ውል፣ የእቃ ናሙና ማጽደቅ እና የዋስትና አሰራር ካፒታልዎን እና የርክክብ ጊዜዎን ይጠብቃል።"
                  : "Clear contracting, material sampling, and retention terms protect both your capital and handover date."}
              </p>
            </div>
            <div className="lg:col-span-7 space-y-3">
              {cms.faqs.map((item, idx) => {
                const isOpen = openFaq === idx;
                return (
                  <div key={item.q} className="card rounded-2xl overflow-hidden">
                    <button
                      type="button"
                      onClick={() => setOpenFaq(isOpen ? -1 : idx)}
                      className="w-full px-5 py-4 flex items-center justify-between text-left gap-4"
                    >
                      <span className="text-sm font-bold text-slate-900 dark:text-white">{item.q}</span>
                      <ChevronDown className={`w-4 h-4 text-primary shrink-0 transition-transform ${isOpen ? "rotate-180" : ""}`} />
                    </button>
                    {isOpen && (
                      <div className="px-5 pb-4 text-xs sm:text-sm text-slate-600 dark:text-slate-300 leading-relaxed border-t border-slate-100 dark:border-slate-800 pt-3">
                        {item.a}
                      </div>
                    )}
                  </div>
                );
              })}
            </div>
          </div>
        </section>

        {/* High-Contrast Architectural Consultation CTA Banner */}
        <section className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 pb-20">
          <div className="relative overflow-hidden rounded-3xl p-8 sm:p-14 bg-slate-950 text-white border border-slate-800 shadow-2xl">
            <div
              className="pointer-events-none absolute -top-28 -right-28 w-[420px] h-[420px] rounded-full opacity-25 blur-3xl"
              style={{ backgroundColor: "var(--theme-color)" }}
            />
            <div
              className="pointer-events-none absolute -bottom-28 -left-24 w-[320px] h-[320px] rounded-full opacity-20 blur-3xl"
              style={{ backgroundColor: "var(--secondary-color)" }}
            />
            <div className="relative flex flex-col lg:flex-row items-start lg:items-center justify-between gap-8">
              <div className="space-y-3 max-w-2xl">
                <div className="text-xs font-bold uppercase tracking-[0.2em] secondary-text-light">
                  {cms.cta_banner.eyebrow}
                </div>
                <h2 className="text-2xl sm:text-4xl font-extrabold tracking-tight leading-tight">
                  {cms.cta_banner.title}
                </h2>
                <p className="text-sm sm:text-base text-slate-300 leading-relaxed">
                  {cms.cta_banner.description}
                </p>
              </div>
              <div className="flex flex-wrap gap-3.5 shrink-0">
                <Link href="/contact" className="btn-primary text-sm font-semibold px-6 py-3.5 rounded-xl shadow-lg">
                  {cms.cta_banner.primary_label} <ArrowRight className="w-4 h-4" />
                </Link>
                <Link
                  href={user ? "/portal" : "/portal/login"}
                  className="inline-flex items-center gap-2 px-6 py-3.5 rounded-xl border border-white/25 bg-white/10 text-white text-sm font-semibold hover:bg-white/20 transition"
                >
                  {cms.cta_banner.secondary_label}
                </Link>
              </div>
            </div>
          </div>
        </section>
      </main>

      <PublicFooter />

      <PortfolioCaseStudyModal project={activeProject} onClose={() => setActiveProject(null)} />
    </div>
  );
}
