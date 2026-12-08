"use client";

import React from "react";
import Link from "next/link";
import { PublicHeader, PublicFooter, usePublicBrand } from "@/components/PublicChrome";
import { useAuth } from "@/context/AuthContext";
import { ShieldCheck, Users, ClipboardList, Award, ArrowRight, CheckCircle2 } from "lucide-react";

export default function AboutPage() {
  const { tr } = useAuth();
  const { cms, brandName, isAm } = usePublicBrand();

  return (
    <div className="min-h-screen flex flex-col bg-slate-50 dark:bg-slate-950 text-slate-800 dark:text-slate-100">
      <PublicHeader />

      <main className="flex-1">
        <section className="relative overflow-hidden bg-slate-950 text-white py-16">
          <img
            src="/images/hero-atrium.jpg"
            alt="Architectural finishing engineering team work"
            className="absolute inset-0 w-full h-full object-cover opacity-35"
          />
          <div className="absolute inset-0 bg-gradient-to-r from-slate-950/95 via-slate-950/85 to-slate-950/50" />
          <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 relative grid grid-cols-1 lg:grid-cols-12 gap-10 items-center">
            <div className="lg:col-span-7 space-y-5">
              <div className="text-xs font-bold uppercase tracking-[0.2em] secondary-text-light">
                {isAm ? `ስለ ${brandName}` : `About ${brandName}`}
              </div>
              <h1 className="text-3xl sm:text-5xl font-extrabold text-white leading-tight">
                {cms.about.banner_title}
              </h1>
              <p className="text-sm sm:text-base text-slate-300 leading-relaxed max-w-2xl">
                {cms.about.banner_description}
              </p>
              <div className="flex flex-wrap gap-3 pt-2">
                <Link href="/contact" className="btn-primary text-sm px-5 py-3">
                  {tr("Book Site Visit")} <ArrowRight className="w-4 h-4" />
                </Link>
                <Link
                  href="/portal/login"
                  className="inline-flex items-center gap-2 px-5 py-3 rounded-lg border border-white/25 bg-white/10 text-white text-sm font-medium hover:bg-white/20 transition"
                >
                  {tr("Client & Team Portal")}
                </Link>
              </div>
            </div>
            <div className="lg:col-span-5">
              <div className="rounded-2xl overflow-hidden border border-white/15 shadow-2xl">
                <img
                  src={cms.about.image}
                  alt="Stone and interior finishing craftsmanship"
                  className="w-full h-80 object-cover"
                />
              </div>
            </div>
          </div>
        </section>

        <section className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-16 space-y-14">
          <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-5">
            {(isAm
              ? [
                  {
                    icon: ClipboardList,
                    title: "ግልጽ የBOQ ዋጋ አሰራር",
                    desc: "ስራ ከመጀመሩ በፊት እያንዳንዱ የእቃ ደረጃ፣ የአሃድ ዋጋ እና ብዛት በየክፍሉ በዝርዝር ይቀርባል።",
                  },
                  {
                    icon: Users,
                    title: "ቋሚ ባለሙያ ቡድኖች",
                    desc: "በሳይት መሃንዲሶች የሚመሩ 28 የጂፕሰም፣ የማርብል፣ የእንጨት፣ የቀለም እና የMEP ቡድኖች።",
                  },
                  {
                    icon: ShieldCheck,
                    title: "የ3-ደረጃ የጥራት ፍተሻ",
                    desc: "እያንዳንዱ ደረጃ ከመዘጋቱ በፊት የወለል ዝግጅት፣ የውስጥ መስመር ሙከራ እና የመጨረሻ ፍተሻ ይደረጋል።",
                  },
                  {
                    icon: Award,
                    title: "የ5-ዓመት ዋስትና",
                    desc: "በሪቴንሽን የተደገፈ ውል እና ከርክክብ በኋላ የረጅም ጊዜ የጥራት ድጋፍ።",
                  },
                ]
              : [
                  {
                    icon: ClipboardList,
                    title: "Itemized BOQ Transparency",
                    desc: "Every material grade, unit rate, and quantity is detailed cleanly by floor and zone before work begins.",
                  },
                  {
                    icon: Users,
                    title: "In-House Master Crews",
                    desc: "28 specialized gypsum, marble, joinery, painting, and second-fix MEP teams managed by Site Engineers.",
                  },
                  {
                    icon: ShieldCheck,
                    title: "3-Stage QA Inspection",
                    desc: "Substrate readiness, concealed first-fix testing, and final finish sign-off prior to each milestone IPC.",
                  },
                  {
                    icon: Award,
                    title: "5-Year Liability Warranty",
                    desc: "Retention-backed contracts paired with long-term post-handover workmanship and hardware support.",
                  },
                ]
            ).map((item) => {
              const Icon = item.icon;
              return (
                <div key={item.title} className="card rounded-2xl p-6 space-y-3 hover:shadow-lg transition">
                  <div className="w-11 h-11 rounded-xl theme-tint flex items-center justify-center">
                    <Icon className="w-5 h-5" />
                  </div>
                  <h2 className="text-base font-bold text-slate-900 dark:text-white">{item.title}</h2>
                  <p className="text-xs sm:text-sm text-slate-600 dark:text-slate-300 leading-relaxed">{item.desc}</p>
                </div>
              );
            })}
          </div>

          {/* 3-Stage QA Standard */}
          <div className="card p-8 sm:p-10 grid grid-cols-1 lg:grid-cols-3 gap-8">
            <div className="space-y-2">
              <div className="text-xs font-bold uppercase tracking-widest text-secondary">{tr("Site Quality Control")}</div>
              <h2 className="text-2xl font-extrabold text-slate-900 dark:text-white">{tr("Our 3-Gate Inspection Standard")}</h2>
              <p className="text-xs sm:text-sm text-slate-600 dark:text-slate-300 leading-relaxed">
                {isAm
                  ? "የሳይት መሃንዲሳችን የጥራት ፍተሻውን ሳያረጋግጥ ማንኛውም ስራ አይሸፈንም።"
                  : "No trade proceeds to cover or seal a surface until our Site Engineer logs passing measurements on the checklist."}
              </p>
            </div>
            <div className="lg:col-span-2 grid grid-cols-1 sm:grid-cols-3 gap-5">
              {cms.about.qa_gates.map((g) => (
                <div key={g.gate} className="p-5 rounded-xl bg-slate-50 dark:bg-slate-800/60 border border-slate-100 dark:border-slate-800 space-y-3">
                  <div className="text-xs font-bold text-secondary">{g.gate}</div>
                  <ul className="space-y-2 text-xs text-slate-600 dark:text-slate-300">
                    {g.checks.map((c) => (
                      <li key={c} className="flex items-start gap-2">
                        <CheckCircle2 className="w-3.5 h-3.5 text-emerald-500 shrink-0 mt-0.5" />
                        <span>{c}</span>
                      </li>
                    ))}
                  </ul>
                </div>
              ))}
            </div>
          </div>
        </section>
      </main>

      <PublicFooter />
    </div>
  );
}
