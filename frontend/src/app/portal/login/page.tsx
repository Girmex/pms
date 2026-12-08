"use client";

import React, { useState } from "react";
import { useRouter } from "next/navigation";
import { useAuth } from "@/context/AuthContext";
import { useToast } from "@/context/ToastContext";
import { apiFetch } from "@/lib/api";
import { Modal } from "@/components/UI";
import { Lock, Mail, Eye, EyeOff, Sun, Moon } from "lucide-react";

export default function LoginPage() {
  const { general, languages, currentLang, setLanguage, darkMode, toggleDarkMode, t, tr, refresh } = useAuth();
  const toast = useToast();
  const router = useRouter();
  const [identity, setIdentity] = useState("");
  const [password, setPassword] = useState("");
  const [remember, setRemember] = useState(true);
  const [showPwd, setShowPwd] = useState(false);
  const [submitting, setSubmitting] = useState(false);

  const [forgotOpen, setForgotOpen] = useState(false);
  const [forgotEmail, setForgotEmail] = useState("");
  const [resetPreview, setResetPreview] = useState("");

  const handleLogin = async (e: React.FormEvent) => {
    e.preventDefault();
    setSubmitting(true);
    try {
      await apiFetch("/api/auth/login", {
        method: "POST",
        body: JSON.stringify({ identity, password, remember }),
      });
      await refresh();
      toast.success(tr("Signed in successfully."));
      router.replace("/portal");
    } catch (err: unknown) {
      toast.error(err instanceof Error ? err.message : tr("Login failed"));
    } finally {
      setSubmitting(false);
    }
  };

  const handleForgot = async (e: React.FormEvent) => {
    e.preventDefault();
    setResetPreview("");
    try {
      const res = await apiFetch<{ reset_link_preview?: string }>("/api/auth/forgot-password", {
        method: "POST",
        body: JSON.stringify({ identity: forgotEmail }),
      });
      toast.success(res.message || tr("Password reset request sent."));
      if (res.data?.reset_link_preview) {
        setResetPreview(res.data.reset_link_preview);
      } else {
        setForgotOpen(false);
      }
    } catch (err: unknown) {
      toast.error(err instanceof Error ? err.message : tr("Failed to request password reset"));
    }
  };

  return (
    <div className="min-h-screen flex items-center justify-center bg-slate-100 dark:bg-slate-950 p-4">
      <div className="w-full max-w-md card p-8 space-y-6">
        <div className="text-center space-y-2">
          <div className="flex justify-end items-center gap-1.5">
            {languages.map((l) => (
              <button
                key={l.id}
                type="button"
                onClick={() => setLanguage(l.language)}
                className={`px-2 py-0.5 rounded text-[11px] font-medium border ${
                  currentLang === l.language
                    ? "bg-primary text-white border-transparent"
                    : "bg-white dark:bg-slate-800 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-slate-700"
                }`}
              >
                {l.language === "amharic" ? "አማርኛ" : "English"}
              </button>
            ))}
            <button
              type="button"
              onClick={toggleDarkMode}
              className="p-1 rounded border bg-white dark:bg-slate-800 text-slate-600 dark:text-slate-300 border-slate-200 dark:border-slate-700"
              title={darkMode ? "Switch to Light Mode" : "Switch to Dark Mode"}
            >
              {darkMode ? <Sun className="w-3.5 h-3.5" /> : <Moon className="w-3.5 h-3.5" />}
            </button>
          </div>
          <div
            className="w-12 h-12 rounded-xl mx-auto flex items-center justify-center text-white font-bold text-lg shadow"
            style={{ backgroundColor: "var(--theme-color)" }}
          >
            {(general.company_name || "TP").slice(0, 2).toUpperCase()}
          </div>
          <h1 className="text-2xl font-bold text-slate-900">
            {general.company_name || "TimWork PMS"}
          </h1>
          <p className="text-sm text-slate-500">{t("sign_in", "Sign in to your workspace")}</p>
          <div>
            <a href="/" className="text-xs text-primary hover:underline">
              {tr("← Back to Public Website")}
            </a>
          </div>
        </div>

        <form onSubmit={handleLogin} className="space-y-4">
          <div>
            <label className="label">{t("email", "Email")}</label>
            <div className="relative">
              <Mail className="w-4 h-4 text-slate-400 absolute left-3 top-2.5 pointer-events-none" />
              <input
                type="email"
                required
                className="input !pl-10"
                placeholder="admin@example.com"
                value={identity}
                onChange={(e) => setIdentity(e.target.value)}
              />
            </div>
          </div>

          <div>
            <label className="label">{t("password", "Password")}</label>
            <div className="relative">
              <Lock className="w-4 h-4 text-slate-400 absolute left-3 top-2.5 pointer-events-none" />
              <input
                type={showPwd ? "text" : "password"}
                required
                className="input !pl-10 !pr-10"
                placeholder="••••••••"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
              />
              <button
                type="button"
                onClick={() => setShowPwd(!showPwd)}
                className="absolute right-3 top-2.5 text-slate-400 hover:text-slate-600"
              >
                {showPwd ? <EyeOff className="w-4 h-4" /> : <Eye className="w-4 h-4" />}
              </button>
            </div>
          </div>

          <div className="flex items-center justify-between text-sm">
            <label className="flex items-center gap-2 text-slate-600">
              <input
                type="checkbox"
                checked={remember}
                onChange={(e) => setRemember(e.target.checked)}
                className="rounded border-slate-300"
              />
              {tr("Remember me")}
            </label>
            <button
              type="button"
              onClick={() => setForgotOpen(true)}
              className="text-primary font-medium hover:underline"
            >
              {tr("Forgot password?")}
            </button>
          </div>

          <button type="submit" disabled={submitting} className="btn-primary w-full py-2.5">
            {submitting ? tr("Signing in...") : t("login", "Login")}
          </button>
        </form>

        <div className="text-center text-xs text-slate-400 pt-2 border-t border-slate-100">
          {tr("Default admin")}: <code>admin@example.com</code> / <code>Admin@123</code>
        </div>
      </div>

      <Modal open={forgotOpen} onClose={() => setForgotOpen(false)} title={tr("Forgot Password")}>
        <form onSubmit={handleForgot} className="space-y-4">
          {resetPreview && (
            <div className="p-3 rounded-lg bg-slate-50 dark:bg-slate-800 border border-slate-200 dark:border-slate-700 text-xs break-all text-slate-700 dark:text-slate-200">
              <div className="font-semibold mb-1">{tr("Reset Link Preview")}:</div>
              <a href={resetPreview} className="text-primary underline">
                {resetPreview}
              </a>
            </div>
          )}
          <div>
            <label className="label">{tr("Account Email")}</label>
            <input
              type="email"
              required
              className="input"
              value={forgotEmail}
              onChange={(e) => setForgotEmail(e.target.value)}
              placeholder="you@company.com"
            />
          </div>
          <div className="flex justify-end gap-2">
            <button type="button" onClick={() => setForgotOpen(false)} className="btn-secondary">
              {tr("Close")}
            </button>
            <button type="submit" className="btn-primary">
              {tr("Send Reset Link")}
            </button>
          </div>
        </form>
      </Modal>
    </div>
  );
}
