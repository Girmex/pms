"use client";

import React, { useState, useEffect } from "react";
import Link from "next/link";
import { usePathname } from "next/navigation";
import { useAuth } from "@/context/AuthContext";
import { mergeWebsiteCMS, WebsiteCMSData } from "@/lib/finishingData";
import {
  Sun,
  Moon,
  Globe,
  Menu,
  X,
  ArrowRight,
  ArrowUpRight,
  ShieldCheck,
  Phone,
  MapPin,
  Mail,
  Clock,
  Building2,
} from "lucide-react";

const NAV_LINKS = [
  { href: "/", label: "Home", labelAm: "መነሻ" },
  { href: "/services", label: "Services", labelAm: "አገልግሎቶች" },
  { href: "/portfolio", label: "Portfolio", labelAm: "ፕሮጀክቶች" },
  { href: "/about", label: "About", labelAm: "ስለ እኛ" },
  { href: "/contact", label: "Contact", labelAm: "ያግኙን" },
];

export function usePublicBrand(): {
  cms: WebsiteCMSData;
  brandName: string;
  general: ReturnType<typeof useAuth>["general"];
  isAm: boolean;
} {
  const { general, currentLang, websiteCms } = useAuth();
  const isAm = currentLang === "amharic";
  const cms = mergeWebsiteCMS(websiteCms, isAm);
  const rawGen = (general.company_name || "").trim();
  const cmsSite = (cms.branding.site_name || "").trim();
  const brandName =
    cmsSite && cmsSite !== "TimWork Finishing" && cmsSite !== "ቲምዎርክ ፊኒሺንግ"
      ? cmsSite
      : !rawGen || rawGen.toLowerCase() === "timwork pms"
      ? cmsSite || (isAm ? "ኮንስት ፊኒሺንግ" : "Const PMS")
      : rawGen;
  return { cms, brandName, general, isAm };
}

export function PublicHeader() {
  const pathname = usePathname();
  const { user, languages, setLanguage, darkMode, toggleDarkMode } = useAuth();
  const { cms, brandName, general, isAm } = usePublicBrand();
  const [mobileOpen, setMobileOpen] = useState(false);
  const [scrolled, setScrolled] = useState(false);

  useEffect(() => {
    const onScroll = () => setScrolled(window.scrollY > 18);
    onScroll();
    window.addEventListener("scroll", onScroll, { passive: true });
    return () => window.removeEventListener("scroll", onScroll);
  }, []);

  return (
    <header className="sticky top-0 z-40">
      <div className="h-[2px] w-full accent-divider" />
      {/* Slim Architectural Desk Utility Ribbon */}
      <div className="hidden lg:block bg-slate-950 text-slate-300 border-b border-white/10 text-[11px] tracking-wide">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 h-9 flex items-center justify-between">
          <div className="flex items-center gap-6">
            <span className="flex items-center gap-1.5 text-slate-300/90">
              <MapPin className="w-3.5 h-3.5 text-secondary" />
              {cms.branding.address}
            </span>
            <span className="flex items-center gap-1.5 text-slate-300/90">
              <Phone className="w-3.5 h-3.5 text-secondary" />
              {cms.branding.phone}
            </span>
            <span className="flex items-center gap-1.5 text-slate-400">
              <Clock className="w-3.5 h-3.5 text-secondary" />
              {cms.branding.hours}
            </span>
          </div>
          <div className="flex items-center gap-5">
            <span className="text-slate-400">
              {isAm ? "ሙሉ የውስጥ እና የህንጻ ማጠናቀቂያ ስራዎች" : "Turnkey Interior & Architectural Finishing"}
            </span>
            <Link
              href={user ? "/portal" : "/portal/login"}
              className="inline-flex items-center gap-1.5 font-semibold text-white hover:text-primary transition"
            >
              <ShieldCheck className="w-3.5 h-3.5 text-primary" />
              <span>{user ? (isAm ? "የደንበኛ ፖርታል ክፈት" : "Open Client Portal") : (isAm ? "የደንበኞች እና ቡድን ፖርታል" : "Client & Team Portal")}</span>
              <ArrowUpRight className="w-3 h-3 opacity-70" />
            </Link>
          </div>
        </div>
      </div>

      {/* Main Sticky Glass Navigation */}
      <div
        className={`transition-all duration-300 border-b ${
          scrolled
            ? "bg-white/95 dark:bg-slate-950/95 backdrop-blur-xl border-slate-200/90 dark:border-slate-800/90 shadow-md shadow-slate-950/5"
            : "bg-white/85 dark:bg-slate-950/85 backdrop-blur-md border-slate-200/70 dark:border-slate-800/70"
        }`}
      >
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 h-[68px] flex items-center justify-between gap-4">
          <Link href="/" className="flex items-center gap-3 group shrink-0">
            {general.full_logo ? (
              <img src={`/uploads/logos/${general.full_logo}`} alt={brandName} className="h-9 object-contain" />
            ) : (
              <>
                <span
                  className="w-10 h-10 rounded-xl flex items-center justify-center text-white text-sm font-extrabold shadow-md ring-1 ring-white/20 group-hover:scale-105 transition-transform"
                  style={{ backgroundColor: "var(--theme-color)" }}
                >
                  {brandName.slice(0, 2).toUpperCase()}
                </span>
                <div className="leading-tight">
                  <span className="tracking-tight font-extrabold text-base sm:text-lg text-slate-900 dark:text-white block">
                    {brandName}
                  </span>
                  <span className="text-[10px] font-semibold uppercase tracking-[0.18em] text-slate-400 hidden sm:block">
                    {cms.branding.tagline}
                  </span>
                </div>
              </>
            )}
          </Link>

          {/* Desktop Centered Nav Pill */}
          <nav className="hidden md:flex items-center gap-1 p-1 rounded-full bg-slate-100/80 dark:bg-slate-900/90 border border-slate-200/70 dark:border-slate-800">
            {NAV_LINKS.map((item) => {
              const active = item.href === "/" ? pathname === "/" : pathname.startsWith(item.href);
              return (
                <Link
                  key={item.href}
                  href={item.href}
                  className={`inline-flex items-center gap-1.5 px-4 py-1.5 rounded-full text-xs sm:text-[13px] font-semibold transition-all ${
                    active
                      ? "bg-white dark:bg-slate-800 text-primary shadow-sm"
                      : "text-slate-600 dark:text-slate-300 hover:text-slate-900 dark:hover:text-white"
                  }`}
                >
                  {active && <span className="w-1.5 h-1.5 rounded-full bg-secondary shrink-0" />}
                  {isAm ? item.labelAm : item.label}
                </Link>
              );
            })}
          </nav>

          {/* Right Controls */}
          <div className="flex items-center gap-2">
            {languages.length > 0 && (
              <button
                type="button"
                onClick={() => setLanguage(isAm ? "english" : "amharic")}
                className="hidden sm:inline-flex items-center gap-1.5 px-3 py-2 rounded-xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 text-xs font-semibold text-slate-700 dark:text-slate-200 hover:bg-slate-50 dark:hover:bg-slate-800 transition"
                title={isAm ? "ቋንቋ ቀይር" : "Switch Language"}
              >
                <Globe className="w-3.5 h-3.5 text-primary" />
                <span>{isAm ? "EN" : "አማ"}</span>
              </button>
            )}

            <button
              type="button"
              onClick={toggleDarkMode}
              className="p-2.5 rounded-xl border border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300 hover:bg-slate-50 dark:hover:bg-slate-800 transition"
              title={darkMode ? (isAm ? "ወደ ብርሃን ሁነታ ቀይር" : "Switch to Light Mode") : (isAm ? "ወደ ጨለማ ሁነታ ቀይር" : "Switch to Dark Mode")}
              aria-label={darkMode ? (isAm ? "ወደ ብርሃን ሁነታ ቀይር" : "Switch to Light Mode") : (isAm ? "ወደ ጨለማ ሁነታ ቀይር" : "Switch to Dark Mode")}
            >
              {darkMode ? <Sun className="w-4 h-4 text-amber-400" /> : <Moon className="w-4 h-4" />}
            </button>

            <Link
              href={user ? "/portal" : "/portal/login"}
              className="md:hidden inline-flex btn-secondary text-xs py-2 px-3 rounded-xl"
            >
              <ShieldCheck className="w-3.5 h-3.5 text-primary" />
              <span>{user ? (isAm ? "ፖርታል" : "Portal") : (isAm ? "ግባ" : "Login")}</span>
            </Link>

            <Link
              href="/contact"
              className="hidden md:inline-flex btn-primary text-xs font-semibold py-2.5 px-4 rounded-xl shadow-md hover:shadow-lg transition"
            >
              <span>{isAm ? "ቀጠሮ ይያዙ" : "Book Site Visit"}</span>
              <ArrowRight className="w-3.5 h-3.5" />
            </Link>

            <button
              type="button"
              onClick={() => setMobileOpen(!mobileOpen)}
              className="md:hidden p-2 rounded-xl text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800"
              aria-label="Toggle navigation menu"
            >
              {mobileOpen ? <X className="w-5 h-5" /> : <Menu className="w-5 h-5" />}
            </button>
          </div>
        </div>
      </div>

      {/* Mobile Drawer */}
      {mobileOpen && (
        <div className="md:hidden border-b border-slate-200 dark:border-slate-800 bg-white dark:bg-slate-950 px-4 py-4 space-y-2 shadow-lg">
          {NAV_LINKS.map((item) => {
            const active = item.href === "/" ? pathname === "/" : pathname.startsWith(item.href);
            return (
              <Link
                key={item.href}
                href={item.href}
                onClick={() => setMobileOpen(false)}
                className={`block px-3.5 py-2.5 rounded-xl text-sm font-medium ${
                  active ? "theme-tint font-semibold" : "text-slate-700 dark:text-slate-200"
                }`}
              >
                {isAm ? item.labelAm : item.label}
              </Link>
            );
          })}
          <div className="pt-3 border-t border-slate-100 dark:border-slate-800 flex flex-wrap gap-2">
            {languages.length > 0 && (
              <button
                type="button"
                onClick={() => setLanguage(isAm ? "english" : "amharic")}
                className="btn-secondary text-xs py-2 px-3"
              >
                <Globe className="w-3.5 h-3.5" /> {isAm ? "English" : "አማርኛ"}
              </button>
            )}
            <Link href={user ? "/portal" : "/portal/login"} onClick={() => setMobileOpen(false)} className="btn-secondary text-xs py-2 px-3 flex-1">
              {user ? "Open Portal" : "Portal Login"}
            </Link>
            <Link href="/contact" onClick={() => setMobileOpen(false)} className="btn-primary text-xs py-2 px-3 flex-1">
              {isAm ? "ቀጠሮ ይያዙ" : "Book Site Visit"}
            </Link>
          </div>
        </div>
      )}
    </header>
  );
}

export function PublicFooter() {
  const { cms, brandName, general, isAm } = usePublicBrand();
  const footerNote =
    general.footer_text && !general.footer_text.toLowerCase().includes("timwork pms")
      ? general.footer_text
      : isAm
      ? `© ${new Date().getFullYear()} ${brandName}። መብቱ በህግ የተጠበቀ ነው።`
      : `© ${new Date().getFullYear()} ${brandName}. All Rights Reserved.`;

  return (
    <footer className="bg-slate-950 text-slate-300 border-t border-slate-800/80">
      <div className="h-[2px] w-full accent-divider opacity-80" />
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-16 grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-12 gap-10 text-sm">
        <div className="lg:col-span-4 space-y-5">
          <div className="flex items-center gap-3 font-extrabold text-lg text-white">
            <span
              className="w-9 h-9 rounded-xl flex items-center justify-center text-white text-xs font-extrabold shadow-md"
              style={{ backgroundColor: "var(--theme-color)" }}
            >
              {brandName.slice(0, 2).toUpperCase()}
            </span>
            <div>
              <span className="block leading-tight">{brandName}</span>
              <span className="text-[10px] font-semibold uppercase tracking-[0.2em] text-slate-400 block">
                {cms.branding.tagline}
              </span>
            </div>
          </div>
          <p className="text-slate-400 leading-relaxed text-xs sm:text-sm max-w-sm">
            {isAm ? cms.branding.footer_bio_am : cms.branding.footer_bio}
          </p>
          <div className="inline-flex items-center gap-2 px-3 py-1.5 rounded-lg bg-white/5 border secondary-tint-border text-[11px] text-slate-200">
            <Building2 className="w-3.5 h-3.5 text-secondary" />
            <span>{cms.branding.warranty_badge}</span>
          </div>
        </div>

        <div className="lg:col-span-2 space-y-3">
          <div className="text-[11px] font-bold uppercase tracking-[0.18em] text-slate-400">
            {isAm ? "አሰሳ" : "Navigation"}
          </div>
          <ul className="space-y-2.5 text-xs sm:text-sm">
            <li><Link href="/" className="text-slate-300 hover:text-white transition">{isAm ? "መነሻ" : "Home"}</Link></li>
            <li><Link href="/services" className="text-slate-300 hover:text-white transition">{isAm ? "አገልግሎቶች" : "Finishing Trades"}</Link></li>
            <li><Link href="/portfolio" className="text-slate-300 hover:text-white transition">{isAm ? "ፕሮጀክቶች" : "Selected Works"}</Link></li>
            <li><Link href="/about" className="text-slate-300 hover:text-white transition">{isAm ? "ስለ እኛ" : "Engineering & QA"}</Link></li>
            <li><Link href="/contact" className="text-slate-300 hover:text-white transition">{isAm ? "ያግኙን" : "Request Site Survey"}</Link></li>
          </ul>
        </div>

        <div className="lg:col-span-3 space-y-3">
          <div className="text-[11px] font-bold uppercase tracking-[0.18em] text-slate-400">
            {isAm ? "የማጠናቀቂያ ዘርፎች" : "Core Disciplines"}
          </div>
          <ul className="space-y-2.5 text-xs sm:text-sm text-slate-400">
            <li><Link href="/services#stone-tiling" className="hover:text-white transition">Bookmatched Marble & Porcelain</Link></li>
            <li><Link href="/services#gypsum-ceilings" className="hover:text-white transition">Acoustic Gypsum & LED Coves</Link></li>
            <li><Link href="/services#custom-millwork" className="hover:text-white transition">Architectural Walnut Millwork</Link></li>
            <li><Link href="/services#glazing-partitions" className="hover:text-white transition">Structural Aluminum & Glazing</Link></li>
            <li><Link href="/portal/login" className="text-primary font-semibold hover:underline inline-flex items-center gap-1 pt-1">
              {isAm ? "የደንበኞች እና ቡድን ፖርታል" : "Client & Team Portal"} <ArrowUpRight className="w-3.5 h-3.5" />
            </Link></li>
          </ul>
        </div>

        <div className="lg:col-span-3 space-y-3">
          <div className="text-[11px] font-bold uppercase tracking-[0.18em] text-secondary">
            {isAm ? "ማሳያ እና ቢሮ" : "Showroom & Desk"}
          </div>
          <ul className="space-y-3 text-xs sm:text-sm text-slate-300">
            <li className="flex items-start gap-2.5">
              <MapPin className="w-4 h-4 text-secondary shrink-0 mt-0.5" />
              <span>{cms.branding.address}</span>
            </li>
            <li className="flex items-center gap-2.5">
              <Phone className="w-4 h-4 text-secondary shrink-0" />
              <span>{cms.branding.phone}</span>
            </li>
            <li className="flex items-center gap-2.5">
              <Mail className="w-4 h-4 text-secondary shrink-0" />
              <span>{cms.branding.email}</span>
            </li>
            <li className="flex items-center gap-2.5 text-slate-400">
              <Clock className="w-4 h-4 text-secondary shrink-0" />
              <span>{cms.branding.hours}</span>
            </li>
          </ul>
        </div>
      </div>

      <div className="border-t border-white/10">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-5 flex flex-wrap items-center justify-between gap-4 text-xs text-slate-400">
          <span>{footerNote}</span>
          <span>{isAm ? "በግልጽ BOQ እና የ3-ደረጃ QA የታገዘ አሰራር" : "Itemized BOQ Transparency · 3-Stage QA Sign-Off"}</span>
        </div>
      </div>
    </footer>
  );
}
