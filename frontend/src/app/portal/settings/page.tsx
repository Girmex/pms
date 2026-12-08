"use client";

import React, { Suspense, useEffect, useState, useCallback } from "react";
import { useSearchParams } from "next/navigation";
import { AppShell } from "@/components/AppShell";
import { useAuth } from "@/context/AuthContext";
import { useToast } from "@/context/ToastContext";
import { apiFetch } from "@/lib/api";
import { Badge, Modal } from "@/components/UI";
import { Plus, Trash2, Edit2 } from "lucide-react";

const PERMISSION_KEYS = [
  "project_view", "project_create", "project_edit", "project_delete", "project_budget",
  "task_view", "task_create", "task_edit", "task_delete", "task_status",
  "user_view", "client_view", "setting_view", "setting_update",
  "todo_view", "notes_view", "chat_view", "chat_delete", "team_members_and_client_can_chat",
  "gantt_view", "gantt_edit", "calendar_view",
  "meetings_view", "meetings_create", "meetings_edit", "meetings_delete",
  "lead_view", "lead_view_all", "lead_create", "lead_edit", "lead_delete",
  "estimate_view", "estimate_create", "estimate_edit", "estimate_delete",
  "expense_view", "expense_create", "expense_edit", "expense_delete",
];

const SETTINGS_TABS = [
  { id: "general", label: "General" },
  { id: "company", label: "Company" },
  { id: "payment", label: "Payment" },
  { id: "email", label: "Email / SMTP" },
  { id: "email-templates", label: "Email Templates" },
  { id: "permissions", label: "Roles & Permissions" },
  { id: "languages", label: "Languages" },
];

interface EmailTemplate {
  id: number;
  name: string;
  subject: string;
  message: string;
  variables: string;
}

interface LanguageRow {
  id: number;
  language: string;
  short_code: string;
  active: number;
  status: number;
  translations: Record<string, string>;
}

interface RoleGroup {
	id: number;
	name: string;
	description: string;
	is_admin: boolean;
	is_system: boolean;
	user_count: number;
	permissions: Record<string, number>;
	inherits_from: number | null;
}

interface PermissionModule {
	key: string;
	name: string;
	description: string;
	permissions: string[];
}

function SettingsContent() {
  const params = useSearchParams();
  const { refresh, isAdmin, hasPermission, tr } = useAuth();
  const toast = useToast();
  const canViewSettings = isAdmin || hasPermission("setting_view");
  const canUpdateSettings = isAdmin || hasPermission("setting_update");
  const visibleTabs = isAdmin ? SETTINGS_TABS : SETTINGS_TABS.filter((t) => t.id !== "permissions");
  const initialTab = params.get("tab") || "general";
  const [tab, setTab] = useState(visibleTabs.some((t) => t.id === initialTab) ? initialTab : "general");

  const [general, setGeneral] = useState<Record<string, string>>({});
  const [fullLogo, setFullLogo] = useState<File | null>(null);
  const [halfLogo, setHalfLogo] = useState<File | null>(null);
  const [favicon, setFavicon] = useState<File | null>(null);

  const [company, setCompany] = useState<Record<string, string>>({});
  const [payment, setPayment] = useState<Record<string, string>>({});
  const [emailCfg, setEmailCfg] = useState<Record<string, string>>({});
  const [testEmail, setTestEmail] = useState("");

  const [templates, setTemplates] = useState<EmailTemplate[]>([]);
  const [selectedTpl, setSelectedTpl] = useState<EmailTemplate | null>(null);

  const [roles, setRoles] = useState<RoleGroup[]>([]);
  const [selectedRoleId, setSelectedRoleId] = useState<number>(2);
  const [roleModalOpen, setRoleModalOpen] = useState(false);
  const [newRoleForm, setNewRoleForm] = useState({ name: "", description: "", is_admin: false, clone_from_id: 2 });
  const [systemVersion, setSystemVersion] = useState("6.0");

  const [dateFormats, setDateFormats] = useState<{ format: string; js_format: string; description: string }[]>([]);
  const [timeFormats, setTimeFormats] = useState<{ format: string; js_format: string; description: string }[]>([]);

  const [languages, setLanguages] = useState<LanguageRow[]>([]);
  const [langModal, setLangModal] = useState(false);
  const [langForm, setLangForm] = useState({ id: 0, language: "", short_code: "", active: 0, status: 1, translations: {} as Record<string, string> });
  const [newLabelKey, setNewLabelKey] = useState("");
  const [newLabelVal, setNewLabelVal] = useState("");

  const load = useCallback(async () => {
    if (!canViewSettings) return;
    const [sRes, lRes] = await Promise.all([
      apiFetch<Record<string, unknown>>("/api/settings"),
      apiFetch<LanguageRow[]>("/api/languages?all=1"),
    ]);
    const d = sRes.data;
    setGeneral((d.general as Record<string, string>) || {});
    setCompany((d.company as Record<string, string>) || {});
    setPayment((d.payment as Record<string, string>) || {});
    setEmailCfg((d.email as Record<string, string>) || {});
    const tpls = (d.email_templates as EmailTemplate[]) || [];
    setTemplates(tpls);
    if (tpls.length > 0 && !selectedTpl) setSelectedTpl(tpls[0]);
    const loadedRoles = (d.roles as RoleGroup[]) || [];
    setRoles(loadedRoles);
    if (loadedRoles.length > 0 && !loadedRoles.some((r) => r.id === selectedRoleId)) {
      setSelectedRoleId(loadedRoles[0].id);
    }
    setSystemVersion(String(d.system_version || "6.0"));
    setDateFormats((d.date_formats as typeof dateFormats) || []);
    setTimeFormats((d.time_formats as typeof timeFormats) || []);
    setLanguages(lRes.data || []);
  }, [canViewSettings, selectedTpl, selectedRoleId]);

  useEffect(() => {
    load();
  }, [load]);

  const notify = (m: string) => {
    toast.success(tr(m));
  };

  const saveGeneral = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!canUpdateSettings) {
      toast.error(tr("You do not have permission to update settings."));
      return;
    }
    try {
      const fd = new FormData();
      Object.entries(general).forEach(([k, v]) => fd.append(k, String(v ?? "")));
      if (fullLogo) fd.append("full_logo", fullLogo);
      if (halfLogo) fd.append("half_logo", halfLogo);
      if (favicon) fd.append("favicon", favicon);
      await apiFetch("/api/settings/general", { method: "POST", body: fd });
      const chosenColor = general.theme_color || "#2563eb";
      const chosenSecondary = general.secondary_color || "#c59b43";
      if (typeof window !== "undefined") {
        document.documentElement.style.setProperty("--theme-color", chosenColor);
        document.documentElement.style.setProperty("--secondary-color", chosenSecondary);
        localStorage.setItem("pms_theme_color", chosenColor);
        localStorage.setItem("pms_secondary_color", chosenSecondary);
      }
      await refresh();
      await load();
      notify("General settings saved.");
    } catch (e: unknown) {
      toast.error(e instanceof Error ? e.message : tr("Failed to save"));
    }
  };

  const saveJSON = async (endpoint: string, payload: unknown, message: string) => {
    if (!canUpdateSettings) {
      toast.error(tr("You do not have permission to update settings."));
      return;
    }
    try {
      await apiFetch(endpoint, { method: "POST", body: JSON.stringify(payload) });
      await refresh();
      notify(message);
    } catch (e: unknown) {
      toast.error(e instanceof Error ? e.message : tr("Failed to save"));
    }
  };

  const saveRole = async () => {
    const target = roles.find((r) => r.id === selectedRoleId);
    if (!target) return;
    try {
      await apiFetch(`/api/roles/${target.id}`, {
        method: "PUT",
        body: JSON.stringify({
          name: target.name,
          description: target.description,
          is_admin: target.is_admin,
          permissions: target.permissions || {},
          inherits_from: target.inherits_from || 0,
        }),
      });
      await refresh();
      await load();
      notify("Role & permissions saved.");
    } catch (e: unknown) {
      toast.error(e instanceof Error ? e.message : tr("Failed to save"));
    }
  };

  const createNewRole = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      const res = await apiFetch<RoleGroup>("/api/roles", {
        method: "POST",
        body: JSON.stringify({
          description: newRoleForm.description,
          is_admin: newRoleForm.is_admin,
          permissions: {},
          clone_from_id: newRoleForm.clone_from_id,
        }),
      });
      setRoleModalOpen(false);
      setNewRoleForm({ name: "", description: "", is_admin: false, clone_from_id: 2 });
      await load();
      if (res.data?.id) setSelectedRoleId(res.data.id);
      notify("Custom role created.");
    } catch (e: unknown) {
      toast.error(e instanceof Error ? e.message : tr("Failed to save"));
    }
  };

  const deleteCustomRole = async (role: RoleGroup) => {
    if (role.is_system || role.id <= 3) return;
    if (!confirm(tr("Delete this custom role?"))) return;
    try {
      await apiFetch(`/api/roles/${role.id}`, { method: "DELETE" });
      setSelectedRoleId(2);
      await load();
      notify("Role deleted.");
    } catch (e: unknown) {
      toast.error(e instanceof Error ? e.message : tr("Failed to save"));
    }
  };

  const activeRole = roles.find((r) => r.id === selectedRoleId) || null;

  const updateActiveRole = (updater: (r: RoleGroup) => RoleGroup) => {
    setRoles((prev) => prev.map((r) => (r.id === selectedRoleId ? updater(r) : r)));
  };

  const saveLang = async (e: React.FormEvent) => {
    e.preventDefault();
    if (langForm.id > 0) {
      await apiFetch("/api/languages", { method: "PUT", body: JSON.stringify(langForm) });
    } else {
      await apiFetch("/api/languages", { method: "POST", body: JSON.stringify(langForm) });
    }
    setLangModal(false);
    await refresh();
    await load();
    notify("Language saved.");
  };

  return (
    <AppShell title={`${tr("Settings")} (v${systemVersion})`} permission="setting_view">
      <div className="space-y-5">
        <div className="flex flex-wrap gap-1.5">
          {visibleTabs.map((t) => (
            <button
              key={t.id}
              onClick={() => setTab(t.id)}
              className={`px-3 py-1.5 rounded-lg text-xs font-medium border ${
                tab === t.id ? "bg-primary text-white border-transparent" : "bg-white text-slate-600 border-slate-200"
              }`}
            >
              {tr(t.label)}
            </button>
          ))}
        </div>

        {tab === "general" && (
          <form onSubmit={saveGeneral} className="card p-6 space-y-4 max-w-3xl">
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div>
                <label className="label">{tr("Company Name")}</label>
                <input className="input" value={general.company_name || ""} onChange={(e) => setGeneral({ ...general, company_name: e.target.value })} />
              </div>
              <div>
                <label className="label">{tr("Footer Text")}</label>
                <input className="input" value={general.footer_text || ""} onChange={(e) => setGeneral({ ...general, footer_text: e.target.value })} />
              </div>
              <div>
                <label className="label">{tr("Currency Code")}</label>
                <input className="input" value={general.currency_code || "ETB"} onChange={(e) => setGeneral({ ...general, currency_code: e.target.value })} />
              </div>
              <div>
                <label className="label">{tr("Currency Symbol")}</label>
                <input className="input" value={general.currency_symbol || "Br "} onChange={(e) => setGeneral({ ...general, currency_symbol: e.target.value })} />
              </div>
              {(
                [
                  { key: "theme_color", cssVar: "--theme-color", label: "Theme Color", fallback: "#2563eb" },
                  { key: "secondary_color", cssVar: "--secondary-color", label: "Secondary Color", fallback: "#c59b43" },
                ] as const
              ).map((cfg) => {
                const val = general[cfg.key] || cfg.fallback;
                return (
                  <div key={cfg.key}>
                    <label className="label">{tr(cfg.label)}</label>
                    <div className="flex items-center gap-2">
                      <input
                        type="color"
                        className="input h-10 w-16 p-1 cursor-pointer shrink-0"
                        value={/^#[0-9a-fA-F]{6}$/.test(val) ? val : cfg.fallback}
                        onChange={(e) => {
                          const next = e.target.value;
                          setGeneral({ ...general, [cfg.key]: next });
                          document.documentElement.style.setProperty(cfg.cssVar, next);
                        }}
                      />
                      <input
                        type="text"
                        className="input font-mono text-xs uppercase"
                        value={val}
                        onChange={(e) => {
                          const next = e.target.value;
                          setGeneral({ ...general, [cfg.key]: next });
                          if (/^#[0-9a-fA-F]{6}$/.test(next)) {
                            document.documentElement.style.setProperty(cfg.cssVar, next);
                          }
                        }}
                      />
                    </div>
                  </div>
                );
              })}
              <div>
                <label className="label">{tr("Default Language")}</label>
                <select className="input" value={general.default_language || "english"} onChange={(e) => setGeneral({ ...general, default_language: e.target.value })}>
                  {languages
                    .filter((l) => l.language === "english" || l.language === "amharic")
                    .map((l) => (
                      <option key={l.id} value={l.language}>
                        {l.language === "amharic" ? "አማርኛ" : tr("English")}
                      </option>
                    ))}
                </select>
              </div>
              <div>
                <label className="label">{tr("Date Format")}</label>
                <select className="input" value={general.date_format || "d M Y"} onChange={(e) => setGeneral({ ...general, date_format: e.target.value })}>
                  {dateFormats.map((df, i) => <option key={i} value={df.format}>{df.description}</option>)}
                </select>
              </div>
              <div>
                <label className="label">{tr("Time Format")}</label>
                <select className="input" value={general.time_format || "h:i A"} onChange={(e) => setGeneral({ ...general, time_format: e.target.value })}>
                  {timeFormats.map((tf, i) => <option key={i} value={tf.format}>{tf.description}</option>)}
                </select>
              </div>
              <div className="sm:col-span-2">
                <label className="label">{tr("Allowed Upload Formats (pipe separated)")}</label>
                <input className="input" value={general.file_upload_format || ""} onChange={(e) => setGeneral({ ...general, file_upload_format: e.target.value })} />
              </div>
              <div>
                <label className="label">{tr("Full Logo")}</label>
                <input type="file" className="input" onChange={(e) => setFullLogo(e.target.files?.[0] || null)} />
              </div>
              <div>
                <label className="label">{tr("Favicon")}</label>
                <input type="file" className="input" onChange={(e) => setFavicon(e.target.files?.[0] || null)} />
              </div>
              <div>
                <label className="label">{tr("Half Logo")}</label>
                <input type="file" className="input" onChange={(e) => setHalfLogo(e.target.files?.[0] || null)} />
              </div>
              <div className="flex items-center gap-2 pt-5">
                <input
                  type="checkbox"
                  checked={general.email_activation === "1"}
                  onChange={(e) => setGeneral({ ...general, email_activation: e.target.checked ? "1" : "0" })}
                />
                <span className="text-xs font-medium">{tr("Require Email Activation for New Users")}</span>
              </div>
            </div>
            <div className="flex justify-end"><button type="submit" className="btn-primary">{tr("Save General Settings")}</button></div>
          </form>
        )}

        {tab === "company" && (
          <form onSubmit={(e) => { e.preventDefault(); saveJSON("/api/settings/company", company, tr("Company settings saved.")); }} className="card p-6 space-y-4 max-w-2xl">
            <div className="grid grid-cols-2 gap-4">
              <div className="col-span-2">
                <label className="label">{tr("Company Name")}</label>
                <input className="input" required value={company.company_name || ""} onChange={(e) => setCompany({ ...company, company_name: e.target.value })} />
              </div>
              <div className="col-span-2">
                <label className="label">{tr("Address")}</label>
                <input className="input" value={company.address || ""} onChange={(e) => setCompany({ ...company, address: e.target.value })} />
              </div>
              <div><label className="label">{tr("City")}</label><input className="input" value={company.city || ""} onChange={(e) => setCompany({ ...company, city: e.target.value })} placeholder="Addis Ababa" /></div>
              <div><label className="label">{tr("Region")}</label><input className="input" value={company.state || ""} onChange={(e) => setCompany({ ...company, state: e.target.value })} placeholder="Addis Ababa / Oromia" /></div>
            </div>
            <div className="flex justify-end"><button type="submit" className="btn-primary">{tr("Save Company")}</button></div>
          </form>
        )}

        {tab === "payment" && (
          <form onSubmit={(e) => { e.preventDefault(); saveJSON("/api/settings/payment", payment, tr("Payment settings saved.")); }} className="card p-6 space-y-4 max-w-3xl">
            <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div><label className="label">{tr("Chapa Public Key")}</label><input className="input" value={payment.chapa_public_key || ""} onChange={(e) => setPayment({ ...payment, chapa_public_key: e.target.value })} placeholder="CHAPUBK_..." /></div>
              <div><label className="label">{tr("Chapa Secret Key")}</label><input className="input" value={payment.chapa_secret_key || ""} onChange={(e) => setPayment({ ...payment, chapa_secret_key: e.target.value })} placeholder="CHASECK_..." /></div>
              <div><label className="label">{tr("Telebirr App ID")}</label><input className="input" value={payment.telebirr_app_id || ""} onChange={(e) => setPayment({ ...payment, telebirr_app_id: e.target.value })} /></div>
              <div><label className="label">{tr("Telebirr App Key")}</label><input className="input" value={payment.telebirr_app_key || ""} onChange={(e) => setPayment({ ...payment, telebirr_app_key: e.target.value })} /></div>
              <div><label className="label">{tr("Telebirr Short Code")}</label><input className="input" value={payment.telebirr_short_code || ""} onChange={(e) => setPayment({ ...payment, telebirr_short_code: e.target.value })} /></div>
              <div><label className="label">{tr("Telebirr Merchant Name")}</label><input className="input" value={payment.telebirr_merchant_name || ""} onChange={(e) => setPayment({ ...payment, telebirr_merchant_name: e.target.value })} /></div>
              <div className="sm:col-span-2 flex items-center gap-2">
                <input
                  type="checkbox"
                  checked={String(payment.offline_bank_transfer) === "1"}
                  onChange={(e) => setPayment({ ...payment, offline_bank_transfer: e.target.checked ? "1" : "" })}
                />
                <span className="text-xs font-medium">{tr("Enable Payment Receipt Upload (Offline Bank Transfer / Manual Receipt)")}</span>
              </div>
              <div className="sm:col-span-2">
                <label className="label">{tr("Bank / Payment Instructions")}</label>
                <textarea className="input" rows={3} value={payment.bank_details || ""} onChange={(e) => setPayment({ ...payment, bank_details: e.target.value })} />
              </div>
            </div>
            <div className="flex justify-end"><button type="submit" className="btn-primary">{tr("Save Payment Settings")}</button></div>
          </form>
        )}

        {tab === "email" && (
          <form onSubmit={(e) => { e.preventDefault(); saveJSON("/api/settings/email", { ...emailCfg, test_email: testEmail }, tr("Email settings saved.")); }} className="card p-6 space-y-4 max-w-2xl">
            <div className="grid grid-cols-2 gap-4">
              <div><label className="label">{tr("SMTP Host")}</label><input className="input" value={emailCfg.smtp_host || ""} onChange={(e) => setEmailCfg({ ...emailCfg, smtp_host: e.target.value })} /></div>
              <div><label className="label">{tr("SMTP Port")}</label><input className="input" value={emailCfg.smtp_port || "587"} onChange={(e) => setEmailCfg({ ...emailCfg, smtp_port: e.target.value })} /></div>
              <div><label className="label">{tr("SMTP Username")}</label><input className="input" value={emailCfg.smtp_username || ""} onChange={(e) => setEmailCfg({ ...emailCfg, smtp_username: e.target.value })} /></div>
              <div><label className="label">{tr("SMTP Password")}</label><input type="password" className="input" value={emailCfg.smtp_password || ""} onChange={(e) => setEmailCfg({ ...emailCfg, smtp_password: e.target.value })} /></div>
              <div>
                <label className="label">{tr("Encryption")}</label>
                <select className="input" value={emailCfg.smtp_encryption || "tls"} onChange={(e) => setEmailCfg({ ...emailCfg, smtp_encryption: e.target.value })}>
                  <option value="tls">TLS</option>
                  <option value="ssl">SSL</option>
                  <option value="none">{tr("None")}</option>
                </select>
              </div>
              <div><label className="label">{tr("From Email")}</label><input className="input" value={emailCfg.from_email || ""} onChange={(e) => setEmailCfg({ ...emailCfg, from_email: e.target.value })} /></div>
              <div className="col-span-2"><label className="label">{tr("Send Test Email To (optional)")}</label><input type="email" className="input" value={testEmail} onChange={(e) => setTestEmail(e.target.value)} /></div>
            </div>
            <div className="flex justify-end"><button type="submit" className="btn-primary">{tr("Save Email Settings")}</button></div>
          </form>
        )}

        {tab === "email-templates" && (
          <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
            <div className="card p-3 space-y-1">
              {templates.map((tpl) => (
                <button
                  key={tpl.id}
                  onClick={() => setSelectedTpl(tpl)}
                  className={`w-full text-left px-3 py-2 rounded-lg text-xs font-medium ${selectedTpl?.name === tpl.name ? "theme-tint" : "hover:bg-slate-50"}`}
                >
                  {tpl.name}
                </button>
              ))}
            </div>
            {selectedTpl && (
              <form
                onSubmit={(e) => {
                  e.preventDefault();
                  saveJSON("/api/settings/email-templates", selectedTpl, tr("Email template updated."));
                }}
                className="md:col-span-2 card p-6 space-y-4"
              >
                <div className="text-xs text-slate-500">{tr("Variables")}: <code>{selectedTpl.variables}</code></div>
                <div>
                  <label className="label">{tr("Subject")}</label>
                  <input className="input" required value={selectedTpl.subject} onChange={(e) => setSelectedTpl({ ...selectedTpl, subject: e.target.value })} />
                </div>
                <div>
                  <label className="label">{tr("Message (HTML)")}</label>
                  <textarea className="input font-mono text-xs" rows={8} required value={selectedTpl.message} onChange={(e) => setSelectedTpl({ ...selectedTpl, message: e.target.value })} />
                </div>
                <div className="flex justify-end"><button type="submit" className="btn-primary">{tr("Update Template")}</button></div>
              </form>
            )}
          </div>
        )}

        {tab === "permissions" && (
          <div className="grid grid-cols-1 lg:grid-cols-12 gap-5">
            {/* Roles list */}
            <div className="lg:col-span-4 card p-4 space-y-3 h-fit">
              <div className="flex items-center justify-between">
                <h3 className="text-sm font-bold text-slate-900 dark:text-white">{tr("User Roles")}</h3>
                <button
                  type="button"
                  onClick={() => setRoleModalOpen(true)}
                  className="btn-primary text-xs py-1.5 px-2.5"
                >
                  <Plus className="w-3.5 h-3.5" /> {tr("Add Role")}
                </button>
              </div>
              <p className="text-xs text-slate-500">
                {tr("Create Super Admin, Project Manager, Lead, or custom client roles and control exact access.")}
              </p>
              <div className="space-y-1.5">
                {roles.map((r) => {
                  const selected = r.id === selectedRoleId;
                  return (
                    <button
                      key={r.id}
                      type="button"
                      onClick={() => setSelectedRoleId(r.id)}
                      className={`w-full text-left px-3 py-2.5 rounded-lg border transition flex items-center justify-between gap-2 ${
                        selected
                          ? "theme-tint border-primary"
                          : "bg-white dark:bg-slate-900 border-slate-200 dark:border-slate-800 hover:bg-slate-50 dark:hover:bg-slate-800/50"
                      }`}
                    >
                      <div className="min-w-0">
                        <div className="font-semibold text-xs truncate">{tr(r.description)}</div>
                        <div className="text-[11px] text-slate-400">
                          {r.user_count} {tr("Users")} · {r.is_admin ? tr("Full Admin") : r.id === 3 ? tr("Client") : tr("Scoped")}
                        </div>
                      </div>
                      <Badge variant={r.is_admin ? "primary" : r.is_system ? "info" : "warning"}>
                        {r.is_system ? tr("Built-in") : tr("Custom")}
                      </Badge>
                    </button>
                  );
                })}
              </div>
            </div>

            {/* Selected role permissions editor */}
            <div className="lg:col-span-8 card p-6 space-y-4">
              {activeRole ? (
                <>
                  <div className="flex flex-wrap items-center justify-between gap-3 pb-3 border-b border-slate-200 dark:border-slate-800">
                    <div className="flex-1 min-w-[200px]">
                      <label className="label">{tr("Role Display Name")}</label>
                      <input
                        className="input"
                        value={activeRole.description}
                        onChange={(e) => updateActiveRole((r) => ({ ...r, description: e.target.value }))}
                      />
                    </div>
                    <div className="flex-1 min-w-[200px]">
                      <label className="label">{tr("Inherits From")}</label>
                      <select
                        className="input"
                        value={activeRole.inherits_from || 0}
                        onChange={(e) => updateActiveRole((r) => ({ ...r, inherits_from: Number(e.target.value) }))}
                      >
                        <option value={0}>{tr("None (No Inheritance)")}</option>
                        {roles
                          .filter((r) => r.id !== activeRole.id && !r.is_system)
                          .map((r) => (
                            <option key={r.id} value={r.id}>{tr(r.description)}</option>
                          ))}
                      </select>
                    </div>
                    <div className="flex items-center gap-2 pt-5">
                      {!activeRole.is_system && activeRole.id > 3 && (
                        <button
                          type="button"
                          onClick={() => deleteCustomRole(activeRole)}
                          className="btn-secondary text-xs text-rose-600"
                          title={activeRole.user_count > 0 ? tr("Reassign users in this role before deleting") : tr("Delete")}
                        >
                          <Trash2 className="w-3.5 h-3.5" /> {tr("Delete")}
                        </button>
                      )}
                      <button type="button" onClick={saveRole} className="btn-primary text-xs">
                        {tr("Save Role & Permissions")}
                      </button>
                    </div>
                  </div>

                  {activeRole.id !== 1 && activeRole.id !== 3 && (
                    <label className="flex items-center gap-2.5 p-3 rounded-lg bg-slate-50 dark:bg-slate-800/60 border border-slate-200 dark:border-slate-700 cursor-pointer text-xs">
                      <input
                        type="checkbox"
                        checked={activeRole.is_admin}
                        onChange={(e) => updateActiveRole((r) => ({ ...r, is_admin: e.target.checked }))}
                      />
                      <div>
                        <div className="font-semibold text-slate-800 dark:text-slate-100">{tr("Grant Full Super Admin Privileges")}</div>
                        <div className="text-slate-500">{tr("Enable to give this role unrestricted access across all modules and settings.")}</div>
                      </div>
                    </label>
                  )}

                  {activeRole.is_admin ? (
                    <div className="p-4 rounded-lg theme-tint border theme-tint-border text-xs">
                      {tr("This role has full Super Admin access — all permissions below are automatically enabled.")}
                    </div>
                  ) : (
                    <>
                      <div className="flex items-center justify-between text-xs mb-2">
                        <span className="text-slate-500">{tr("Select individual permissions for this role:")}</span>
                        <div className="flex gap-2">
                          <button
                            type="button"
                            onClick={() => {
                              const allOn: Record<string, number> = {};
                              PERMISSION_KEYS.forEach((k) => { allOn[k] = 1; });
                              updateActiveRole((r) => ({ ...r, permissions: allOn }));
                            }}
                            className="text-primary hover:underline font-medium"
                          >
                            {tr("Select All")}
                          </button>
                          <span className="text-slate-300">|</span>
                          <button
                            type="button"
                            onClick={() => updateActiveRole((r) => ({ ...r, permissions: {} }))}
                            className="text-slate-500 hover:underline font-medium"
                          >
                            {tr("Clear All")}
                          </button>
                        </div>
                      </div>
                      <div className="grid grid-cols-1 sm:grid-cols-2 gap-2 max-h-[420px] overflow-y-auto pr-1">
                        {PERMISSION_KEYS.map((key) => {
                          const checked = activeRole.permissions?.[key] === 1;
                          return (
                            <label
                              key={key}
                              className={`flex items-center justify-between gap-2 px-3 py-2 rounded-lg border text-xs cursor-pointer transition ${
                                checked
                                  ? "theme-tint theme-tint-border"
                                  : "border-slate-200 dark:border-slate-800"
                              }`}
                            >
                              <span className="font-medium capitalize text-slate-700 dark:text-slate-200">
                                {tr(key.replace(/_/g, " "))}
                              </span>
                              <input
                                type="checkbox"
                                checked={checked}
                                onChange={(e) =>
                                  updateActiveRole((r) => ({
                                    ...r,
                                    permissions: { ...(r.permissions || {}), [key]: e.target.checked ? 1 : 0 },
                                  }))
                                }
                              />
                            </label>
                          );
                        })}
                      </div>
                    </>
                  )}
                </>
              ) : (
                <div className="text-sm text-slate-400 py-8 text-center">{tr("Select a role to configure.")}</div>
              )}
            </div>
          </div>
        )}

        {tab === "languages" && (
          <div className="space-y-4">
            <div className="p-3 rounded-lg bg-slate-50 border border-slate-200 text-xs text-slate-600">
              Supported languages: <strong>English</strong> and <strong>አማርኛ</strong> only.
            </div>
            <div className="card overflow-x-auto">
              <table className="w-full text-sm text-left">
                <thead className="bg-slate-50 text-xs uppercase text-slate-500 border-b">
                  <tr>
                    <th className="px-4 py-3">{tr("Language")}</th>
                    <th className="px-4 py-3">{tr("Code")}</th>
                    <th className="px-4 py-3">RTL</th>
                    <th className="px-4 py-3">{tr("Status")}</th>
                    {canUpdateSettings && <th className="px-4 py-3 text-right">{tr("Actions")}</th>}
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-100">
                  {languages.map((l) => (
                    <tr key={l.id}>
                      <td className="px-4 py-3 capitalize font-medium">
                        {l.language === "amharic" ? "አማርኛ" : l.language}
                      </td>
                      <td className="px-4 py-3 text-xs uppercase">{l.short_code}</td>
                      <td className="px-4 py-3"><Badge variant={l.active === 1 ? "primary" : "secondary"}>{l.active === 1 ? "RTL" : "LTR"}</Badge></td>
                      <td className="px-4 py-3"><Badge variant={l.status === 1 ? "success" : "danger"}>{l.status === 1 ? tr("Active") : tr("Inactive")}</Badge></td>
                      {canUpdateSettings && (
                        <td className="px-4 py-3 text-right space-x-2">
                          <button onClick={() => { setLangForm({ ...l, translations: l.translations || {} }); setLangModal(true); }} className="text-sky-600" title="Edit Language & Labels"><Edit2 className="w-4 h-4 inline" /></button>
                        </td>
                      )}
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </div>
        )}

      </div>

      <Modal open={langModal} onClose={() => setLangModal(false)} title={langForm.id ? tr("Edit Language & Labels") : tr("Add Language")}>
        <form onSubmit={saveLang} className="space-y-4">
          <div className="grid grid-cols-2 gap-3">
            <div><label className="label">{tr("Language Name")}</label><input className="input capitalize" readOnly value={langForm.language} /></div>
            <div><label className="label">{tr("Short Code")}</label><input className="input uppercase" readOnly value={langForm.short_code} /></div>
            <div>
              <label className="label">{tr("Direction")}</label>
              <select className="input" value={langForm.active} onChange={(e) => setLangForm({ ...langForm, active: Number(e.target.value) })}>
                <option value={0}>LTR</option>
                <option value={1}>RTL</option>
              </select>
            </div>
            <div>
              <label className="label">{tr("Status")}</label>
              <select className="input" value={langForm.status} onChange={(e) => setLangForm({ ...langForm, status: Number(e.target.value) })}>
                <option value={1}>{tr("Active")}</option>
                <option value={0}>{tr("Inactive")}</option>
              </select>
            </div>
          </div>

          {langForm.id > 0 && (
            <div className="space-y-2 border-t pt-3">
              <div className="label">{tr("Translation Labels")}</div>
              <div className="flex gap-2">
                <input className="input text-xs" placeholder={tr("key (e.g. dashboard)")} value={newLabelKey} onChange={(e) => setNewLabelKey(e.target.value)} />
                <input className="input text-xs" placeholder={tr("translated text")} value={newLabelVal} onChange={(e) => setNewLabelVal(e.target.value)} />
                <button
                  type="button"
                  onClick={() => {
                    if (!newLabelKey) return;
                    setLangForm({ ...langForm, translations: { ...langForm.translations, [newLabelKey]: newLabelVal } });
                    setNewLabelKey("");
                    setNewLabelVal("");
                  }}
                  className="btn-secondary text-xs shrink-0"
                >
                  {tr("Add")}
                </button>
              </div>
              <div className="max-h-40 overflow-y-auto space-y-1.5">
                {Object.entries(langForm.translations).map(([k, v]) => (
                  <div key={k} className="flex gap-2 items-center text-xs">
                    <span className="w-32 truncate font-mono">{k}</span>
                    <input
                      className="input py-1 text-xs"
                      value={v}
                      onChange={(e) =>
                        setLangForm({ ...langForm, translations: { ...langForm.translations, [k]: e.target.value } })
                      }
                    />
                  </div>
                ))}
              </div>
            </div>
          )}

          <div className="flex justify-end gap-2">
            <button type="button" onClick={() => setLangModal(false)} className="btn-secondary">{tr("Cancel")}</button>
            <button type="submit" className="btn-primary">{tr("Save")}</button>
          </div>
        </form>
      </Modal>

      <Modal open={roleModalOpen} onClose={() => setRoleModalOpen(false)} title={tr("Add Custom Role")}>
        <form onSubmit={createNewRole} className="space-y-4">
          <div>
            <label className="label">{tr("Role Display Name")}</label>
            <input
              className="input"
              required
              placeholder={tr("e.g. Project Manager, Site Lead, Accountant")}
              value={newRoleForm.description}
              onChange={(e) => setNewRoleForm({ ...newRoleForm, description: e.target.value })}
            />
          </div>
          <div>
            <label className="label">{tr("Copy Initial Permissions From")}</label>
            <select
              className="input"
              value={newRoleForm.clone_from_id}
              onChange={(e) => setNewRoleForm({ ...newRoleForm, clone_from_id: Number(e.target.value) })}
            >
              <option value={0}>{tr("Start Blank (No Permissions)")}</option>
              {roles.map((r) => (
                <option key={r.id} value={r.id}>{tr(r.description)}</option>
              ))}
            </select>
          </div>
          <label className="flex items-center gap-2 text-xs text-slate-700 dark:text-slate-200">
            <input
              type="checkbox"
              checked={newRoleForm.is_admin}
              onChange={(e) => setNewRoleForm({ ...newRoleForm, is_admin: e.target.checked })}
            />
            {tr("Grant Full Super Admin Privileges")}
          </label>
          <div className="flex justify-end gap-2">
            <button type="button" onClick={() => setRoleModalOpen(false)} className="btn-secondary">{tr("Cancel")}</button>
            <button type="submit" className="btn-primary">{tr("Create Role")}</button>
          </div>
        </form>
      </Modal>
    </AppShell>
  );
}

export default function SettingsPage() {
  return (
    <Suspense fallback={<div className="p-8 text-center">Loading settings...</div>}>
      <SettingsContent />
    </Suspense>
  );
}
