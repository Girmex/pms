"use client";

import React, { useEffect, useState } from "react";
import Link from "next/link";
import { AppShell } from "@/components/AppShell";
import { useAuth } from "@/context/AuthContext";
import { useToast } from "@/context/ToastContext";
import { apiFetch } from "@/lib/api";
import { Modal, NumberInput } from "@/components/UI";
import {
  DEFAULT_WEBSITE_CMS,
  mergeWebsiteCMS,
  getProjectGallery,
  WebsiteCMSData,
  FinishingService,
  PortfolioProject,
  Testimonial,
  FAQItem,
} from "@/lib/finishingData";
import {
  Save,
  RotateCcw,
  ExternalLink,
  Upload,
  Plus,
  Edit2,
  Trash2,
  Globe,
  Sparkles,
  Wrench,
  Briefcase,
  Layers,
  MessageSquareQuote,
  Building2,
  Inbox,
} from "lucide-react";

type CMSTab = "branding" | "hero" | "about" | "services" | "portfolio" | "tiers" | "social";

const EMPTY_SERVICE = (): FinishingService => ({
  id: `service-${Date.now()}`,
  slug: "",
  title: "",
  titleAm: "",
  tagline: "",
  taglineAm: "",
  description: "",
  unitLabel: "m²",
  image: "/images/hero-finishing.jpg",
  imagePos: "object-center",
  specs: ["Supply & install per approved sample board"],
  qaCheck: "Site Engineer laser level & finish inspection",
  leadTime: "2–4 weeks",
});

const EMPTY_PROJECT = (): PortfolioProject => ({
  id: `project-${Date.now()}`,
  title: "",
  clientType: "Commercial Developer",
  sector: "Commercial",
  location: "Addis Ababa",
  areaSqm: 500,
  duration: "8 Weeks",
  year: String(new Date().getFullYear()),
  image: "/images/hero-finishing.jpg",
  gallery: ["/images/hero-finishing.jpg"],
  imagePos: "object-center",
  summary: "",
  challenge: "",
  deliverables: ["Turnkey finishing & QA handover"],
  scopes: ["Stone & Tiling", "Gypsum Ceilings"],
});

export default function WebsiteManagementPage() {
  const { websiteCms, refresh, tr } = useAuth();
  const toast = useToast();
  const [cms, setCms] = useState<WebsiteCMSData>(() => mergeWebsiteCMS(websiteCms));
  const [tab, setTab] = useState<CMSTab>("branding");
  const [saving, setSaving] = useState(false);
  const [uploadingKey, setUploadingKey] = useState("");

  // Modals for Services & Portfolio items
  const [srvModalOpen, setSrvModalOpen] = useState(false);
  const [editingSrvIdx, setEditingSrvIdx] = useState<number | null>(null);
  const [srvForm, setSrvForm] = useState<FinishingService>(EMPTY_SERVICE());
  const [srvSpecsText, setSrvSpecsText] = useState("");

  const [projModalOpen, setProjModalOpen] = useState(false);
  const [editingProjIdx, setEditingProjIdx] = useState<number | null>(null);
  const [projForm, setProjForm] = useState<PortfolioProject>(EMPTY_PROJECT());
  const [projDelivText, setProjDelivText] = useState("");
  const [projScopesText, setProjScopesText] = useState("");
  const [newGalleryUrl, setNewGalleryUrl] = useState("");

  useEffect(() => {
    setCms(mergeWebsiteCMS(websiteCms));
  }, [websiteCms]);

  const uploadImage = async (file: File, onUrl: (url: string) => void, key: string) => {
    setUploadingKey(key);
    try {
      const fd = new FormData();
      fd.append("image", file);
      const res = await apiFetch<{ url: string }>("/api/settings/website/upload", {
        method: "POST",
        body: fd,
      });
      if (res.data?.url) {
        onUrl(res.data.url);
        toast.success(tr("Image uploaded."));
      }
    } catch (e) {
      toast.error(e instanceof Error ? e.message : tr("Image upload failed"));
    } finally {
      setUploadingKey("");
    }
  };

  const saveCMS = async (nextData?: WebsiteCMSData) => {
    const payload = nextData || cms;
    setSaving(true);
    try {
      await apiFetch("/api/settings/website", {
        method: "PUT",
        body: JSON.stringify(payload),
      });
      await refresh();
      toast.success(tr("Public website content saved and published live."));
    } catch (e) {
      toast.error(e instanceof Error ? e.message : tr("Failed to save website content"));
    } finally {
      setSaving(false);
    }
  };

  const resetDefaults = async () => {
    if (!confirm(tr("Reset all public website text, services, portfolio, and FAQs back to the default template?"))) return;
    setSaving(true);
    try {
      await apiFetch("/api/settings/website", {
        method: "PUT",
        body: JSON.stringify({}),
      });
      await refresh();
      setCms(DEFAULT_WEBSITE_CMS);
      toast.success(tr("Website content restored to defaults."));
    } catch (e) {
      toast.error(e instanceof Error ? e.message : tr("Failed to reset website content"));
    } finally {
      setSaving(false);
    }
  };

  // Service Modal helpers
  const openServiceModal = (idx: number | null) => {
    setEditingSrvIdx(idx);
    const target = idx !== null ? cms.services[idx] : EMPTY_SERVICE();
    setSrvForm({ ...target });
    setSrvSpecsText((target.specs || []).join("\n"));
    setSrvModalOpen(true);
  };

  const saveServiceModal = (e: React.FormEvent) => {
    e.preventDefault();
    const cleanedSpecs = srvSpecsText.split("\n").map((s) => s.trim()).filter(Boolean);
    const item: FinishingService = {
      ...srvForm,
      slug: srvForm.slug.trim() || srvForm.title.trim(),
      id: srvForm.id.trim() || srvForm.title.toLowerCase().replace(/[^a-z0-9]+/g, "-"),
      specs: cleanedSpecs.length ? cleanedSpecs : ["Itemized BOQ supply & installation"],
    };
    const nextServices = [...cms.services];
    if (editingSrvIdx !== null) nextServices[editingSrvIdx] = item;
    else nextServices.push(item);
    setCms({ ...cms, services: nextServices });
    setSrvModalOpen(false);
  };

  // Portfolio Modal helpers
  const openProjectModal = (idx: number | null) => {
    setEditingProjIdx(idx);
    const target = idx !== null ? cms.portfolio[idx] : EMPTY_PROJECT();
    const gallery = getProjectGallery(target);
    setProjForm({ ...target, image: gallery[0] || target.image, gallery });
    setProjDelivText((target.deliverables || []).join("\n"));
    setProjScopesText((target.scopes || []).join(", "));
    setNewGalleryUrl("");
    setProjModalOpen(true);
  };

  const uploadProjectGalleryFiles = async (files: FileList | null) => {
    if (!files || files.length === 0) return;
    setUploadingKey("proj-gallery");
    try {
      const uploaded: string[] = [];
      for (const file of Array.from(files)) {
        const fd = new FormData();
        fd.append("image", file);
        const res = await apiFetch<{ url: string }>("/api/settings/website/upload", {
          method: "POST",
          body: fd,
        });
        if (res.data?.url) uploaded.push(res.data.url);
      }
      if (uploaded.length > 0) {
        setProjForm((prev) => {
          const nextGallery = Array.from(new Set([...(prev.gallery || []), ...uploaded]));
          return {
            ...prev,
            image: prev.image || nextGallery[0],
            gallery: nextGallery,
          };
        });
        toast.success(tr("Gallery images uploaded."));
      }
    } catch (e) {
      toast.error(e instanceof Error ? e.message : tr("Image upload failed"));
    } finally {
      setUploadingKey("");
    }
  };

  const saveProjectModal = (e: React.FormEvent) => {
    e.preventDefault();
    const gallery = Array.from(new Set((projForm.gallery || []).filter(Boolean)));
    const cover = gallery[0] || projForm.image || "/images/hero-finishing.jpg";
    const item: PortfolioProject = {
      ...projForm,
      image: cover,
      gallery: gallery.length > 0 ? gallery : [cover],
      id: projForm.id.trim() || projForm.title.toLowerCase().replace(/[^a-z0-9]+/g, "-"),
      deliverables: projDelivText.split("\n").map((s) => s.trim()).filter(Boolean),
      scopes: projScopesText.split(",").map((s) => s.trim()).filter(Boolean),
    };
    const nextPortfolio = [...cms.portfolio];
    if (editingProjIdx !== null) nextPortfolio[editingProjIdx] = item;
    else nextPortfolio.push(item);
    setCms({ ...cms, portfolio: nextPortfolio });
    setProjModalOpen(false);
  };

  const tabs: { id: CMSTab; label: string; icon: React.ComponentType<{ className?: string }> }[] = [
    { id: "branding", label: tr("Site Info & Footer"), icon: Globe },
    { id: "hero", label: tr("Hero & Metrics"), icon: Sparkles },
    { id: "about", label: tr("About & QA Gates"), icon: Building2 },
    { id: "services", label: `${tr("Services")} (${cms.services.length})`, icon: Wrench },
    { id: "portfolio", label: `${tr("Portfolio")} (${cms.portfolio.length})`, icon: Briefcase },
    { id: "tiers", label: tr("Finish Packages"), icon: Layers },
    { id: "social", label: tr("Testimonials, FAQs & CTA"), icon: MessageSquareQuote },
  ];

  return (
    <AppShell title="Website Management (CMS)" adminOnly>
      <div className="space-y-5 max-w-6xl">
        {/* Top Action Toolbar */}
        <div className="card p-4 flex flex-wrap items-center justify-between gap-3">
          <div>
            <h2 className="text-sm font-bold text-slate-900 dark:text-white">{tr("Public Website Content Manager")}</h2>
            <p className="text-xs text-slate-500">
              {tr("Edit public pages directly from the portal and publish changes live.")}
            </p>
          </div>
          <div className="flex flex-wrap items-center gap-2">
            <Link href="/portal/contact-messages" className="btn-secondary text-xs">
              <Inbox className="w-3.5 h-3.5" /> {tr("Contact Messages")}
            </Link>
            <a href="/" target="_blank" rel="noreferrer" className="btn-secondary text-xs">
              <ExternalLink className="w-3.5 h-3.5" /> {tr("View Website")}
            </a>
            <button type="button" onClick={resetDefaults} disabled={saving} className="btn-secondary text-xs">
              <RotateCcw className="w-3.5 h-3.5" /> {tr("Reset Defaults")}
            </button>
            <button type="button" onClick={() => saveCMS()} disabled={saving} className="btn-primary text-xs">
              <Save className="w-3.5 h-3.5" /> {saving ? tr("Publishing...") : tr("Save & Publish")}
            </button>
          </div>
        </div>

        {/* Tabs */}
        <div className="flex flex-wrap gap-2">
          {tabs.map((tb) => {
            const Icon = tb.icon;
            const active = tab === tb.id;
            return (
              <button
                key={tb.id}
                type="button"
                onClick={() => setTab(tb.id)}
                className={`inline-flex items-center gap-2 px-3.5 py-2 rounded-lg text-xs font-semibold border transition ${
                  active
                    ? "bg-primary text-white border-transparent shadow-sm"
                    : "bg-white dark:bg-slate-900 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-slate-800 hover:bg-slate-50"
                }`}
              >
                <Icon className="w-3.5 h-3.5" />
                <span>{tb.label}</span>
              </button>
            );
          })}
        </div>

        {/* Tab 1: Branding & Contact */}
        {tab === "branding" && (
          <div className="card p-6 space-y-4">
            <h3 className="text-sm font-bold text-slate-900 dark:text-white">{tr("Brand Header, Office Contact & Footer")}</h3>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              <div>
                <label className="label">{tr("Public Brand Name")}</label>
                <input className="input" value={cms.branding.site_name} onChange={(e) => setCms({ ...cms, branding: { ...cms.branding, site_name: e.target.value } })} />
              </div>
              <div>
                <label className="label">{tr("Header Subtitle / Tagline")}</label>
                <input className="input" value={cms.branding.tagline} onChange={(e) => setCms({ ...cms, branding: { ...cms.branding, tagline: e.target.value } })} />
              </div>
              <div>
                <label className="label">{tr("Office Phone")}</label>
                <input className="input" value={cms.branding.phone} onChange={(e) => setCms({ ...cms, branding: { ...cms.branding, phone: e.target.value } })} />
              </div>
              <div>
                <label className="label">{tr("Public Inquiry Email")}</label>
                <input className="input" value={cms.branding.email} onChange={(e) => setCms({ ...cms, branding: { ...cms.branding, email: e.target.value } })} />
              </div>
              <div>
                <label className="label">{tr("Office Address")}</label>
                <input className="input" value={cms.branding.address} onChange={(e) => setCms({ ...cms, branding: { ...cms.branding, address: e.target.value } })} />
              </div>
              <div>
                <label className="label">{tr("Business & Site Visit Hours")}</label>
                <input className="input" value={cms.branding.hours} onChange={(e) => setCms({ ...cms, branding: { ...cms.branding, hours: e.target.value } })} />
              </div>
              <div className="md:col-span-2">
                <label className="label">{tr("Footer Warranty / License Credential Strip")}</label>
                <input className="input" value={cms.branding.warranty_badge} onChange={(e) => setCms({ ...cms, branding: { ...cms.branding, warranty_badge: e.target.value } })} />
              </div>
              <div>
                <label className="label">{tr("Footer Bio (English)")}</label>
                <textarea rows={3} className="input" value={cms.branding.footer_bio} onChange={(e) => setCms({ ...cms, branding: { ...cms.branding, footer_bio: e.target.value } })} />
              </div>
              <div>
                <label className="label">{tr("Footer Bio (Amharic)")}</label>
                <textarea rows={3} className="input" value={cms.branding.footer_bio_am} onChange={(e) => setCms({ ...cms, branding: { ...cms.branding, footer_bio_am: e.target.value } })} />
              </div>
            </div>
          </div>
        )}

        {/* Tab 2: Hero & Metrics */}
        {tab === "hero" && (
          <div className="space-y-4">
            <div className="card p-6 space-y-4">
              <h3 className="text-sm font-bold text-slate-900 dark:text-white">{tr("Landing Hero Section")}</h3>
              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div>
                  <label className="label">{tr("Eyebrow Badge (English)")}</label>
                  <input className="input" value={cms.hero.badge} onChange={(e) => setCms({ ...cms, hero: { ...cms.hero, badge: e.target.value } })} />
                </div>
                <div>
                  <label className="label">{tr("Eyebrow Badge (Amharic)")}</label>
                  <input className="input" value={cms.hero.badge_am} onChange={(e) => setCms({ ...cms, hero: { ...cms.hero, badge_am: e.target.value } })} />
                </div>
                <div className="md:col-span-2 grid grid-cols-1 sm:grid-cols-3 gap-3">
                  <div>
                    <label className="label">{tr("Headline Part 1")}</label>
                    <input className="input" value={cms.hero.title_start} onChange={(e) => setCms({ ...cms, hero: { ...cms.hero, title_start: e.target.value } })} />
                  </div>
                  <div>
                    <label className="label">{tr("Highlighted Word (Accent Color)")}</label>
                    <input className="input" value={cms.hero.title_highlight} onChange={(e) => setCms({ ...cms, hero: { ...cms.hero, title_highlight: e.target.value } })} />
                  </div>
                  <div>
                    <label className="label">{tr("Headline Part 3")}</label>
                    <input className="input" value={cms.hero.title_end} onChange={(e) => setCms({ ...cms, hero: { ...cms.hero, title_end: e.target.value } })} />
                  </div>
                </div>
                <div className="md:col-span-2">
                  <label className="label">{tr("Full Headline (Amharic)")}</label>
                  <input className="input" value={cms.hero.title_am} onChange={(e) => setCms({ ...cms, hero: { ...cms.hero, title_am: e.target.value } })} />
                </div>
                <div>
                  <label className="label">{tr("Hero Subtitle (English)")}</label>
                  <textarea rows={3} className="input" value={cms.hero.subtitle} onChange={(e) => setCms({ ...cms, hero: { ...cms.hero, subtitle: e.target.value } })} />
                </div>
                <div>
                  <label className="label">{tr("Hero Subtitle (Amharic)")}</label>
                  <textarea rows={3} className="input" value={cms.hero.subtitle_am} onChange={(e) => setCms({ ...cms, hero: { ...cms.hero, subtitle_am: e.target.value } })} />
                </div>
                <div>
                  <label className="label">{tr("Primary Button Label")}</label>
                  <input className="input" value={cms.hero.cta_primary} onChange={(e) => setCms({ ...cms, hero: { ...cms.hero, cta_primary: e.target.value } })} />
                </div>
                <div>
                  <label className="label">{tr("Secondary Button Label")}</label>
                  <input className="input" value={cms.hero.cta_secondary} onChange={(e) => setCms({ ...cms, hero: { ...cms.hero, cta_secondary: e.target.value } })} />
                </div>
                <div className="md:col-span-2 flex flex-wrap items-center gap-4 pt-2 border-t border-slate-100 dark:border-slate-800">
                  <img src={cms.hero.hero_image} alt="Hero preview" className="w-36 h-20 object-cover rounded-lg border border-slate-200 dark:border-slate-700" />
                  <div className="flex-1 min-w-[220px] space-y-2">
                    <label className="label">{tr("Hero Background Photo URL or Upload")}</label>
                    <div className="flex gap-2">
                      <input className="input flex-1" value={cms.hero.hero_image} onChange={(e) => setCms({ ...cms, hero: { ...cms.hero, hero_image: e.target.value } })} />
                      <label className="btn-secondary text-xs cursor-pointer shrink-0">
                        <Upload className="w-3.5 h-3.5" />
                        <span>{uploadingKey === "hero" ? tr("Uploading...") : tr("Upload")}</span>
                        <input
                          type="file"
                          accept="image/*"
                          className="hidden"
                          onChange={(e) => {
                            const f = e.target.files?.[0];
                            if (f) uploadImage(f, (url) => setCms((p) => ({ ...p, hero: { ...p.hero, hero_image: url } })), "hero");
                          }}
                        />
                      </label>
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <div className="card p-6 space-y-4">
              <h3 className="text-sm font-bold text-slate-900 dark:text-white">{tr("Hero Credentials Strip (4 Metrics)")}</h3>
              <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-3">
                {cms.hero.stats.map((st, idx) => (
                  <div key={idx} className="p-3 rounded-lg bg-slate-50 dark:bg-slate-800/60 space-y-2 border border-slate-200 dark:border-slate-700">
                    <label className="label">{tr("Metric")} {idx + 1} {tr("Value")}</label>
                    <input
                      className="input"
                      value={st.value}
                      onChange={(e) => {
                        const next = [...cms.hero.stats];
                        next[idx] = { ...next[idx], value: e.target.value };
                        setCms({ ...cms, hero: { ...cms.hero, stats: next } });
                      }}
                    />
                    <label className="label">{tr("Label")}</label>
                    <input
                      className="input text-xs"
                      value={st.label}
                      onChange={(e) => {
                        const next = [...cms.hero.stats];
                        next[idx] = { ...next[idx], label: e.target.value };
                        setCms({ ...cms, hero: { ...cms.hero, stats: next } });
                      }}
                    />
                  </div>
                ))}
              </div>
            </div>
          </div>
        )}

        {/* Tab 3: About & QA Gates */}
        {tab === "about" && (
          <div className="space-y-4">
            <div className="card p-6 space-y-4">
              <h3 className="text-sm font-bold text-slate-900 dark:text-white">{tr("Who We Are & About Page Story")}</h3>
              <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                <div>
                  <label className="label">{tr("Section Eyebrow")}</label>
                  <input className="input" value={cms.about.eyebrow} onChange={(e) => setCms({ ...cms, about: { ...cms.about, eyebrow: e.target.value } })} />
                </div>
                <div>
                  <label className="label">{tr("Floating Photo Badge Title")}</label>
                  <input className="input" value={cms.about.badge_title} onChange={(e) => setCms({ ...cms, about: { ...cms.about, badge_title: e.target.value } })} />
                </div>
                <div className="md:col-span-2">
                  <label className="label">{tr("Home Manifesto Headline")}</label>
                  <input className="input" value={cms.about.title} onChange={(e) => setCms({ ...cms, about: { ...cms.about, title: e.target.value } })} />
                </div>
                <div className="md:col-span-2">
                  <label className="label">{tr("Home Manifesto Description")}</label>
                  <textarea rows={3} className="input" value={cms.about.description} onChange={(e) => setCms({ ...cms, about: { ...cms.about, description: e.target.value } })} />
                </div>
                <div className="md:col-span-2">
                  <label className="label">{tr("4 Bullet Highlights (one per line)")}</label>
                  <textarea
                    rows={4}
                    className="input"
                    value={cms.about.highlights.join("\n")}
                    onChange={(e) => setCms({ ...cms, about: { ...cms.about, highlights: e.target.value.split("\n") } })}
                  />
                </div>
                <div className="md:col-span-2 flex flex-wrap items-center gap-4 pt-2 border-t border-slate-100 dark:border-slate-800">
                  <img src={cms.about.image} alt="About preview" className="w-32 h-20 object-cover rounded-lg border border-slate-200 dark:border-slate-700" />
                  <div className="flex-1 min-w-[220px] space-y-2">
                    <label className="label">{tr("Craftsmanship Showcase Image URL or Upload")}</label>
                    <div className="flex gap-2">
                      <input className="input flex-1" value={cms.about.image} onChange={(e) => setCms({ ...cms, about: { ...cms.about, image: e.target.value } })} />
                      <label className="btn-secondary text-xs cursor-pointer shrink-0">
                        <Upload className="w-3.5 h-3.5" />
                        <span>{uploadingKey === "about" ? tr("Uploading...") : tr("Upload")}</span>
                        <input
                          type="file"
                          accept="image/*"
                          className="hidden"
                          onChange={(e) => {
                            const f = e.target.files?.[0];
                            if (f) uploadImage(f, (url) => setCms((p) => ({ ...p, about: { ...p.about, image: url } })), "about");
                          }}
                        />
                      </label>
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <div className="card p-6 space-y-4">
              <h3 className="text-sm font-bold text-slate-900 dark:text-white">{tr("3-Gate Quality Inspection Checkpoints (/about)")}</h3>
              <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                {cms.about.qa_gates.map((g, idx) => (
                  <div key={idx} className="p-4 rounded-lg bg-slate-50 dark:bg-slate-800/60 border border-slate-200 dark:border-slate-700 space-y-2">
                    <label className="label">{tr("Gate Title")}</label>
                    <input
                      className="input text-xs"
                      value={g.gate}
                      onChange={(e) => {
                        const next = [...cms.about.qa_gates];
                        next[idx] = { ...next[idx], gate: e.target.value };
                        setCms({ ...cms, about: { ...cms.about, qa_gates: next } });
                      }}
                    />
                    <label className="label">{tr("Checklist Items (one per line)")}</label>
                    <textarea
                      rows={4}
                      className="input text-xs"
                      value={g.checks.join("\n")}
                      onChange={(e) => {
                        const next = [...cms.about.qa_gates];
                        next[idx] = { ...next[idx], checks: e.target.value.split("\n") };
                        setCms({ ...cms, about: { ...cms.about, qa_gates: next } });
                      }}
                    />
                  </div>
                ))}
              </div>
            </div>
          </div>
        )}

        {/* Tab 4: Services Manager */}
        {tab === "services" && (
          <div className="card p-6 space-y-4">
            <div className="flex items-center justify-between">
              <div>
                <h3 className="text-sm font-bold text-slate-900 dark:text-white">{tr("Finishing Services Catalog")}</h3>
                <p className="text-xs text-slate-500">{tr("Shown on landing trades grid, Services page, and Contact inquiry options.")}</p>
              </div>
              <button type="button" onClick={() => openServiceModal(null)} className="btn-primary text-xs">
                <Plus className="w-4 h-4" /> {tr("Add Service")}
              </button>
            </div>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              {cms.services.map((srv, idx) => (
                <div key={srv.id + idx} className="p-4 rounded-xl border border-slate-200 dark:border-slate-800 flex gap-4 items-start">
                  <img src={srv.image} alt={srv.title} className="w-20 h-20 rounded-lg object-cover shrink-0" />
                  <div className="flex-1 min-w-0 space-y-1">
                    <div className="text-xs font-bold text-primary">{tr("Unit")}: {srv.unitLabel} · {srv.leadTime}</div>
                    <div className="font-bold text-sm text-slate-900 dark:text-white truncate">{srv.title}</div>
                    <p className="text-xs text-slate-500 line-clamp-2">{srv.description}</p>
                    <div className="flex gap-2 pt-2">
                      <button type="button" onClick={() => openServiceModal(idx)} className="text-xs text-sky-600 font-medium inline-flex items-center gap-1">
                        <Edit2 className="w-3.5 h-3.5" /> {tr("Edit")}
                      </button>
                      <button
                        type="button"
                        onClick={() => setCms({ ...cms, services: cms.services.filter((_, i) => i !== idx) })}
                        className="text-xs text-rose-600 font-medium inline-flex items-center gap-1"
                      >
                        <Trash2 className="w-3.5 h-3.5" /> {tr("Remove")}
                      </button>
                    </div>
                  </div>
                </div>
              ))}
            </div>
          </div>
        )}

        {/* Tab 5: Portfolio Manager */}
        {tab === "portfolio" && (
          <div className="card p-6 space-y-4">
            <div className="flex items-center justify-between">
              <div>
                <h3 className="text-sm font-bold text-slate-900 dark:text-white">{tr("Completed Projects & Case Studies")}</h3>
                <p className="text-xs text-slate-500">{tr("Top 3 items also feature on the landing page Selected Works grid.")}</p>
              </div>
              <button type="button" onClick={() => openProjectModal(null)} className="btn-primary text-xs">
                <Plus className="w-4 h-4" /> {tr("Add Case Study")}
              </button>
            </div>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
              {cms.portfolio.map((proj, idx) => (
                <div key={proj.id + idx} className="p-4 rounded-xl border border-slate-200 dark:border-slate-800 flex gap-4 items-start">
                  <img src={proj.image} alt={proj.title} className="w-24 h-20 rounded-lg object-cover shrink-0" />
                  <div className="flex-1 min-w-0 space-y-1">
                    <div className="text-xs font-bold text-primary">
                      {tr(proj.sector)} · {proj.areaSqm} {tr("m²")} · {getProjectGallery(proj).length} {tr("photo(s)")}
                    </div>
                    <div className="font-bold text-sm text-slate-900 dark:text-white truncate">{proj.title}</div>
                    <div className="text-xs text-slate-400">{proj.location}</div>
                    <div className="flex gap-2 pt-2">
                      <button type="button" onClick={() => openProjectModal(idx)} className="text-xs text-sky-600 font-medium inline-flex items-center gap-1">
                        <Edit2 className="w-3.5 h-3.5" /> {tr("Edit")}
                      </button>
                      <button
                        type="button"
                        onClick={() => setCms({ ...cms, portfolio: cms.portfolio.filter((_, i) => i !== idx) })}
                        className="text-xs text-rose-600 font-medium inline-flex items-center gap-1"
                      >
                        <Trash2 className="w-3.5 h-3.5" /> {tr("Remove")}
                      </button>
                    </div>
                  </div>
                </div>
              ))}
            </div>
          </div>
        )}

        {/* Tab 6: Finish Tiers */}
        {tab === "tiers" && (
          <div className="grid grid-cols-1 lg:grid-cols-3 gap-4">
            {cms.tiers.map((tier, tIdx) => (
              <div key={tier.id} className="card p-5 space-y-3">
                <div>
                  <label className="label">{tr("Tier Name")}</label>
                  <input
                    className="input"
                    value={tier.name}
                    onChange={(e) => {
                      const next = [...cms.tiers];
                      next[tIdx] = { ...next[tIdx], name: e.target.value };
                      setCms({ ...cms, tiers: next });
                    }}
                  />
                </div>
                <div>
                  <label className="label">{tr("Subtitle")}</label>
                  <input
                    className="input text-xs"
                    value={tier.subtitle}
                    onChange={(e) => {
                      const next = [...cms.tiers];
                      next[tIdx] = { ...next[tIdx], subtitle: e.target.value };
                      setCms({ ...cms, tiers: next });
                    }}
                  />
                </div>
                <div>
                  <label className="label">{tr("Rate Badge")}</label>
                  <input
                    className="input text-xs"
                    value={tier.rateRange}
                    onChange={(e) => {
                      const next = [...cms.tiers];
                      next[tIdx] = { ...next[tIdx], rateRange: e.target.value };
                      setCms({ ...cms, tiers: next });
                    }}
                  />
                </div>
                <div className="space-y-2 pt-2 border-t border-slate-100 dark:border-slate-800">
                  <label className="label">{tr("Trade Spec Matrix")}</label>
                  {tier.specsTable.map((row, rIdx) => (
                    <div key={rIdx} className="grid grid-cols-3 gap-1.5">
                      <input
                        className="input text-xs py-1 px-2"
                        value={row.trade}
                        onChange={(e) => {
                          const next = [...cms.tiers];
                          const tbl = [...next[tIdx].specsTable];
                          tbl[rIdx] = { ...tbl[rIdx], trade: e.target.value };
                          next[tIdx] = { ...next[tIdx], specsTable: tbl };
                          setCms({ ...cms, tiers: next });
                        }}
                      />
                      <input
                        className="input text-xs py-1 px-2 col-span-2"
                        value={row.detail}
                        onChange={(e) => {
                          const next = [...cms.tiers];
                          const tbl = [...next[tIdx].specsTable];
                          tbl[rIdx] = { ...tbl[rIdx], detail: e.target.value };
                          next[tIdx] = { ...next[tIdx], specsTable: tbl };
                          setCms({ ...cms, tiers: next });
                        }}
                      />
                    </div>
                  ))}
                </div>
              </div>
            ))}
          </div>
        )}

        {/* Tab 7: Testimonials, FAQs & CTA Banner */}
        {tab === "social" && (
          <div className="space-y-5">
            <div className="card p-6 space-y-4">
              <div className="flex items-center justify-between">
                <h3 className="text-sm font-bold text-slate-900 dark:text-white">{tr("Client Testimonials")}</h3>
                <button
                  type="button"
                  onClick={() =>
                    setCms({
                      ...cms,
                      testimonials: [...cms.testimonials, { quote: "", author: "", role: "", project: "" } as Testimonial],
                    })
                  }
                  className="btn-secondary text-xs"
                >
                  <Plus className="w-3.5 h-3.5" /> {tr("Add Testimonial")}
                </button>
              </div>
              <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
                {cms.testimonials.map((tm, idx) => (
                  <div key={idx} className="p-4 rounded-lg bg-slate-50 dark:bg-slate-800/60 border border-slate-200 dark:border-slate-700 space-y-2">
                    <textarea
                      rows={3}
                      className="input text-xs"
                      placeholder={tr("Client quote...")}
                      value={tm.quote}
                      onChange={(e) => {
                        const next = [...cms.testimonials];
                        next[idx] = { ...next[idx], quote: e.target.value };
                        setCms({ ...cms, testimonials: next });
                      }}
                    />
                    <input
                      className="input text-xs"
                      placeholder={tr("Author Name")}
                      value={tm.author}
                      onChange={(e) => {
                        const next = [...cms.testimonials];
                        next[idx] = { ...next[idx], author: e.target.value };
                        setCms({ ...cms, testimonials: next });
                      }}
                    />
                    <div className="grid grid-cols-2 gap-1.5">
                      <input
                        className="input text-xs"
                        placeholder={tr("Role")}
                        value={tm.role}
                        onChange={(e) => {
                          const next = [...cms.testimonials];
                          next[idx] = { ...next[idx], role: e.target.value };
                          setCms({ ...cms, testimonials: next });
                        }}
                      />
                      <input
                        className="input text-xs"
                        placeholder={tr("Project")}
                        value={tm.project}
                        onChange={(e) => {
                          const next = [...cms.testimonials];
                          next[idx] = { ...next[idx], project: e.target.value };
                          setCms({ ...cms, testimonials: next });
                        }}
                      />
                    </div>
                    <button
                      type="button"
                      onClick={() => setCms({ ...cms, testimonials: cms.testimonials.filter((_, i) => i !== idx) })}
                      className="text-xs text-rose-600 hover:underline"
                    >
                      {tr("Remove")}
                    </button>
                  </div>
                ))}
              </div>
            </div>

            <div className="card p-6 space-y-4">
              <div className="flex items-center justify-between">
                <h3 className="text-sm font-bold text-slate-900 dark:text-white">{tr("FAQ Accordion Items")}</h3>
                <button
                  type="button"
                  onClick={() => setCms({ ...cms, faqs: [...cms.faqs, { q: "", a: "" } as FAQItem] })}
                  className="btn-secondary text-xs"
                >
                  <Plus className="w-3.5 h-3.5" /> {tr("Add FAQ")}
                </button>
              </div>
              <div className="space-y-3">
                {cms.faqs.map((fq, idx) => (
                  <div key={idx} className="p-4 rounded-lg bg-slate-50 dark:bg-slate-800/60 border border-slate-200 dark:border-slate-700 space-y-2">
                    <div className="flex gap-2">
                      <input
                        className="input text-xs font-semibold flex-1"
                        placeholder={tr("Question")}
                        value={fq.q}
                        onChange={(e) => {
                          const next = [...cms.faqs];
                          next[idx] = { ...next[idx], q: e.target.value };
                          setCms({ ...cms, faqs: next });
                        }}
                      />
                      <button
                        type="button"
                        onClick={() => setCms({ ...cms, faqs: cms.faqs.filter((_, i) => i !== idx) })}
                        className="text-xs text-rose-600 px-2"
                      >
                        <Trash2 className="w-4 h-4" />
                      </button>
                    </div>
                    <textarea
                      rows={2}
                      className="input text-xs"
                      placeholder={tr("Answer")}
                      value={fq.a}
                      onChange={(e) => {
                        const next = [...cms.faqs];
                        next[idx] = { ...next[idx], a: e.target.value };
                        setCms({ ...cms, faqs: next });
                      }}
                    />
                  </div>
                ))}
              </div>
            </div>

            <div className="card p-6 space-y-3">
              <h3 className="text-sm font-bold text-slate-900 dark:text-white">{tr("Pre-Footer Conversion Banner")}</h3>
              <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
                <div>
                  <label className="label">{tr("Eyebrow")}</label>
                  <input className="input" value={cms.cta_banner.eyebrow} onChange={(e) => setCms({ ...cms, cta_banner: { ...cms.cta_banner, eyebrow: e.target.value } })} />
                </div>
                <div>
                  <label className="label">{tr("Primary CTA Label")}</label>
                  <input className="input" value={cms.cta_banner.primary_label} onChange={(e) => setCms({ ...cms, cta_banner: { ...cms.cta_banner, primary_label: e.target.value } })} />
                </div>
                <div className="md:col-span-2">
                  <label className="label">{tr("Banner Headline")}</label>
                  <input className="input" value={cms.cta_banner.title} onChange={(e) => setCms({ ...cms, cta_banner: { ...cms.cta_banner, title: e.target.value } })} />
                </div>
                <div className="md:col-span-2">
                  <label className="label">{tr("Banner Description")}</label>
                  <textarea rows={2} className="input" value={cms.cta_banner.description} onChange={(e) => setCms({ ...cms, cta_banner: { ...cms.cta_banner, description: e.target.value } })} />
                </div>
              </div>
            </div>
          </div>
        )}
      </div>

      {/* Service Edit/Create Modal */}
      <Modal
        open={srvModalOpen}
        onClose={() => setSrvModalOpen(false)}
        title={editingSrvIdx !== null ? tr("Edit Finishing Service") : tr("New Finishing Service")}
        maxWidth="max-w-2xl"
      >
        <form onSubmit={saveServiceModal} className="space-y-4">
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div>
              <label className="label">{tr("Service Title (English)")}</label>
              <input className="input" required value={srvForm.title} onChange={(e) => setSrvForm({ ...srvForm, title: e.target.value })} />
            </div>
            <div>
              <label className="label">{tr("Service Title (Amharic)")}</label>
              <input className="input" value={srvForm.titleAm} onChange={(e) => setSrvForm({ ...srvForm, titleAm: e.target.value })} />
            </div>
            <div>
              <label className="label">{tr("Short Scope Name / Slug")}</label>
              <input className="input" required value={srvForm.slug} onChange={(e) => setSrvForm({ ...srvForm, slug: e.target.value })} />
            </div>
            <div className="grid grid-cols-2 gap-2">
              <div>
                <label className="label">{tr("BOQ Unit")}</label>
                <input className="input" value={srvForm.unitLabel} onChange={(e) => setSrvForm({ ...srvForm, unitLabel: e.target.value })} />
              </div>
              <div>
                <label className="label">{tr("Lead Time")}</label>
                <input className="input" value={srvForm.leadTime} onChange={(e) => setSrvForm({ ...srvForm, leadTime: e.target.value })} />
              </div>
            </div>
            <div>
              <label className="label">{tr("Tagline (English)")}</label>
              <input className="input" value={srvForm.tagline} onChange={(e) => setSrvForm({ ...srvForm, tagline: e.target.value })} />
            </div>
            <div>
              <label className="label">{tr("Tagline (Amharic)")}</label>
              <input className="input" value={srvForm.taglineAm} onChange={(e) => setSrvForm({ ...srvForm, taglineAm: e.target.value })} />
            </div>
          </div>
          <div>
            <label className="label">{tr("Full Service Description")}</label>
            <textarea rows={2} className="input" required value={srvForm.description} onChange={(e) => setSrvForm({ ...srvForm, description: e.target.value })} />
          </div>
          <div>
            <label className="label">{tr("QA Check Protocol")}</label>
            <input className="input" value={srvForm.qaCheck} onChange={(e) => setSrvForm({ ...srvForm, qaCheck: e.target.value })} />
          </div>
          <div>
            <label className="label">{tr("Material & Installation Specs (one per line)")}</label>
            <textarea rows={4} className="input" value={srvSpecsText} onChange={(e) => setSrvSpecsText(e.target.value)} />
          </div>
          <div className="flex items-center gap-3">
            <img src={srvForm.image} alt="Service preview" className="w-24 h-16 object-cover rounded-lg border" />
            <div className="flex-1 flex gap-2">
              <input className="input flex-1" value={srvForm.image} onChange={(e) => setSrvForm({ ...srvForm, image: e.target.value })} />
              <label className="btn-secondary text-xs cursor-pointer shrink-0">
                <Upload className="w-3.5 h-3.5" /> {tr("Upload")}
                <input
                  type="file"
                  accept="image/*"
                  className="hidden"
                  onChange={(e) => {
                    const f = e.target.files?.[0];
                    if (f) uploadImage(f, (url) => setSrvForm((p) => ({ ...p, image: url })), "srv");
                  }}
                />
              </label>
            </div>
          </div>
          <div className="flex justify-end gap-2">
            <button type="button" onClick={() => setSrvModalOpen(false)} className="btn-secondary">{tr("Cancel")}</button>
            <button type="submit" className="btn-primary">{tr("Apply Service")}</button>
          </div>
        </form>
      </Modal>

      {/* Portfolio Case Study Edit/Create Modal */}
      <Modal
        open={projModalOpen}
        onClose={() => setProjModalOpen(false)}
        title={editingProjIdx !== null ? tr("Edit Portfolio Case Study") : tr("New Portfolio Case Study")}
        maxWidth="max-w-2xl"
      >
        <form onSubmit={saveProjectModal} className="space-y-4">
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div className="sm:col-span-2">
              <label className="label">{tr("Project Title")}</label>
              <input className="input" required value={projForm.title} onChange={(e) => setProjForm({ ...projForm, title: e.target.value })} />
            </div>
            <div>
              <label className="label">{tr("Sector")}</label>
              <select className="input" value={projForm.sector} onChange={(e) => setProjForm({ ...projForm, sector: e.target.value as PortfolioProject["sector"] })}>
                <option value="Commercial">{tr("Commercial")}</option>
                <option value="Residential">{tr("Residential")}</option>
                <option value="Hospitality">{tr("Hospitality")}</option>
              </select>
            </div>
            <div>
              <label className="label">{tr("Client Type")}</label>
              <input className="input" value={projForm.clientType} onChange={(e) => setProjForm({ ...projForm, clientType: e.target.value })} />
            </div>
            <div>
              <label className="label">{tr("Location")}</label>
              <input className="input" value={projForm.location} onChange={(e) => setProjForm({ ...projForm, location: e.target.value })} />
            </div>
            <div className="grid grid-cols-3 gap-2">
              <div>
                <label className="label">{tr("Area (m²)")}</label>
                <NumberInput min="0" className="input" value={projForm.areaSqm} onValueChange={(val) => setProjForm({ ...projForm, areaSqm: val })} />
              </div>
              <div>
                <label className="label">{tr("Duration")}</label>
                <input className="input" value={projForm.duration} onChange={(e) => setProjForm({ ...projForm, duration: e.target.value })} />
              </div>
              <div>
                <label className="label">{tr("Year")}</label>
                <input className="input" value={projForm.year} onChange={(e) => setProjForm({ ...projForm, year: e.target.value })} />
              </div>
            </div>
          </div>
          <div>
            <label className="label">{tr("Project Summary")}</label>
            <textarea rows={2} className="input" required value={projForm.summary} onChange={(e) => setProjForm({ ...projForm, summary: e.target.value })} />
          </div>
          <div>
            <label className="label">{tr("Engineering Challenge & Solution")}</label>
            <textarea rows={2} className="input" value={projForm.challenge} onChange={(e) => setProjForm({ ...projForm, challenge: e.target.value })} />
          </div>
          <div>
            <label className="label">{tr("Key Finishing Deliverables (one per line)")}</label>
            <textarea rows={3} className="input" value={projDelivText} onChange={(e) => setProjDelivText(e.target.value)} />
          </div>
          <div>
            <label className="label">{tr("Scope Tags (comma separated)")}</label>
            <input className="input" value={projScopesText} onChange={(e) => setProjScopesText(e.target.value)} />
          </div>
          <div className="space-y-3 pt-2 border-t border-slate-100 dark:border-slate-800">
            <div className="flex flex-wrap items-center justify-between gap-2">
              <label className="label mb-0">{tr("Project Gallery Photos")} ({(projForm.gallery || []).length}) — {tr("first photo is the Cover")}</label>
              <label className="btn-secondary text-xs cursor-pointer py-1.5 px-3">
                <Upload className="w-3.5 h-3.5" />
                <span>{uploadingKey === "proj-gallery" ? tr("Uploading...") : tr("Upload Photos (Multi)")}</span>
                <input
                  type="file"
                  multiple
                  accept="image/*"
                  className="hidden"
                  onChange={(e) => uploadProjectGalleryFiles(e.target.files)}
                />
              </label>
            </div>

            <div className="grid grid-cols-2 sm:grid-cols-4 gap-2.5">
              {(projForm.gallery || []).map((imgUrl, gIdx) => (
                <div key={`${imgUrl}-${gIdx}`} className="relative group rounded-lg overflow-hidden border border-slate-200 dark:border-slate-700 bg-slate-100 dark:bg-slate-800">
                  <img src={imgUrl} alt={`Gallery ${gIdx + 1}`} className="w-full h-20 object-cover" />
                  {gIdx === 0 && (
                    <span className="absolute top-1 left-1 px-1.5 py-0.5 rounded bg-primary text-white text-[10px] font-bold">
                      {tr("Cover")}
                    </span>
                  )}
                  <div className="p-1 flex items-center justify-between gap-1 bg-white dark:bg-slate-900 text-[10px]">
                    {gIdx > 0 ? (
                      <button
                        type="button"
                        onClick={() => {
                          const rest = (projForm.gallery || []).filter((_, i) => i !== gIdx);
                          const next = [imgUrl, ...rest];
                          setProjForm({ ...projForm, image: imgUrl, gallery: next });
                        }}
                        className="text-sky-600 hover:underline font-medium"
                      >
                        {tr("Set Cover")}
                      </button>
                    ) : (
                      <span className="text-slate-400">{tr("Primary")}</span>
                    )}
                    <button
                      type="button"
                      onClick={() => {
                        const next = (projForm.gallery || []).filter((_, i) => i !== gIdx);
                        setProjForm({ ...projForm, image: next[0] || "", gallery: next });
                      }}
                      className="text-rose-600 hover:underline font-medium"
                    >
                      {tr("Remove")}
                    </button>
                  </div>
                </div>
              ))}
            </div>

            <div className="flex gap-2">
              <input
                className="input flex-1 text-xs"
                placeholder={tr("Or paste an image URL (/images/craft-stone.jpg)...")}
                value={newGalleryUrl}
                onChange={(e) => setNewGalleryUrl(e.target.value)}
              />
              <button
                type="button"
                onClick={() => {
                  const u = newGalleryUrl.trim();
                  if (!u) return;
                  const next = Array.from(new Set([...(projForm.gallery || []), u]));
                  setProjForm({ ...projForm, image: next[0] || u, gallery: next });
                  setNewGalleryUrl("");
                }}
                className="btn-secondary text-xs shrink-0"
              >
                <Plus className="w-3.5 h-3.5" /> {tr("Add URL")}
              </button>
            </div>
          </div>
          <div className="flex justify-end gap-2">
            <button type="button" onClick={() => setProjModalOpen(false)} className="btn-secondary">{tr("Cancel")}</button>
            <button type="submit" className="btn-primary">{tr("Apply Project")}</button>
          </div>
        </form>
      </Modal>
    </AppShell>
  );
}
