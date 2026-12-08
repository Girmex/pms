"use client";

import React, { createContext, useContext, useEffect, useState, useCallback, useRef } from "react";
import { apiFetch } from "@/lib/api";
import { translatePhrase } from "@/lib/i18n";

export interface AuthUser {
  id: number;
  email: string;
  first_name: string;
  last_name: string;
  company: string;
  phone: string;
  profile: string;
  group_id: number;
  role: string;
  is_admin_role?: boolean;
  active: number;
}

export interface LanguageOption {
  id: number;
  language: string;
  short_code: string;
  active: number;
  rtl: boolean;
  status: number;
  translations: Record<string, string>;
}

export interface GeneralSettings {
  company_name?: string;
  footer_text?: string;
  currency_code?: string;
  currency_symbol?: string;
  theme_color?: string;
  secondary_color?: string;
  full_logo?: string;
  half_logo?: string;
  favicon?: string;
  default_language?: string;
  date_format?: string;
  time_format?: string;
  file_upload_format?: string;
  email_activation?: string;
  google_analytics?: string;
}

interface AuthContextValue {
	user: AuthUser | null;
	permissions: Record<string, number>;
	general: GeneralSettings;
	maintenanceMode: boolean;
	websiteCms: Record<string, unknown>;
	languages: LanguageOption[];
	currentLang: string;
	rtl: boolean;
	darkMode: boolean;
	loading: boolean;
	isAdmin: boolean;
	isClient: boolean;
	isMember: boolean;
	hasPermission: (key: string) => boolean;
	t: (key: string, fallback: string) => string;
	tr: (text: string) => string;
	setLanguage: (lang: string) => void;
	toggleDarkMode: () => void;
	refresh: () => Promise<void>;
	refreshPermissions: () => Promise<void>;
	logout: () => Promise<void>;
	wsConnected: boolean;
	subscribe: (eventType: string, handler: (payload: unknown) => void) => () => void;
}

const AuthContext = createContext<AuthContextValue | null>(null);

export function AuthProvider({
  children,
  initialGeneral,
  initialWebsiteCms,
}: {
  children: React.ReactNode;
  initialGeneral?: GeneralSettings;
  initialWebsiteCms?: Record<string, unknown>;
}) {
  const [user, setUser] = useState<AuthUser | null>(null);
  const [permissions, setPermissions] = useState<Record<string, number>>({});
  const [general, setGeneral] = useState<GeneralSettings>(() => ({
    company_name: "Const PMS",
    footer_text: "Const PMS - All Rights Reserved",
    currency_code: "ETB",
    currency_symbol: "Br ",
    theme_color: "#2563eb",
    secondary_color: "#c59b43",
    ...(initialGeneral || {}),
  }));
  const [maintenanceMode, setMaintenanceMode] = useState(false);
  const [websiteCms, setWebsiteCms] = useState<Record<string, unknown>>(initialWebsiteCms || {});
  const [languages, setLanguages] = useState<LanguageOption[]>([]);
  const [currentLang, setCurrentLang] = useState("english");
  const [darkMode, setDarkMode] = useState(false);
  const [loading, setLoading] = useState(true);
  const [wsConnected, setWsConnected] = useState(false);
  const subscribersRef = useRef<Map<string, Set<(payload: unknown) => void>>>(new Map());

  const subscribe = useCallback((eventType: string, handler: (payload: unknown) => void) => {
    const map = subscribersRef.current;
    if (!map.has(eventType)) {
      map.set(eventType, new Set());
    }
    map.get(eventType)!.add(handler);
    return () => {
      const set = map.get(eventType);
      if (set) {
        set.delete(handler);
        if (set.size === 0) map.delete(eventType);
      }
    };
  }, []);

  useEffect(() => {
    if (!user || typeof window === "undefined") {
      setWsConnected(false);
      return;
    }

    const resolveWsUrl = () => {
      if (process.env.NEXT_PUBLIC_WS_URL) return process.env.NEXT_PUBLIC_WS_URL;
      const proto = window.location.protocol === "https:" ? "wss:" : "ws:";
      if (window.location.port === "3000") {
        return `${proto}//${window.location.hostname}:8080/api/ws`;
      }
      return `${proto}//${window.location.host}/api/ws`;
    };

    let ws: WebSocket | null = null;
    let disposed = false;
    let reconnectTimer: ReturnType<typeof setTimeout> | null = null;
    let attempt = 0;

    const connect = () => {
      if (disposed) return;
      try {
        ws = new WebSocket(resolveWsUrl());
      } catch {
        scheduleReconnect();
        return;
      }

      ws.onopen = () => {
        attempt = 0;
        setWsConnected(true);
      };

      ws.onmessage = (evt) => {
        try {
          const parsed = JSON.parse(evt.data) as { type?: string; payload?: unknown };
          if (!parsed?.type) return;
          const exact = subscribersRef.current.get(parsed.type);
          exact?.forEach((cb) => {
            try {
              cb(parsed.payload);
            } catch {
              // ignore subscriber errors
            }
          });
          const wildcard = subscribersRef.current.get("*");
          wildcard?.forEach((cb) => {
            try {
              cb(parsed);
            } catch {
              // ignore wildcard subscriber errors
            }
          });
        } catch {
          // ignore malformed frames
        }
      };

      ws.onclose = () => {
        setWsConnected(false);
        if (!disposed) scheduleReconnect();
      };

      ws.onerror = () => {
        ws?.close();
      };
    };

    const scheduleReconnect = () => {
      if (disposed) return;
      const delay = Math.min(15000, 1500 * Math.pow(2, attempt));
      attempt += 1;
      reconnectTimer = setTimeout(connect, delay);
    };

    connect();

    return () => {
      disposed = true;
      setWsConnected(false);
      if (reconnectTimer) clearTimeout(reconnectTimer);
      if (ws && (ws.readyState === WebSocket.OPEN || ws.readyState === WebSocket.CONNECTING)) {
        ws.close();
      }
    };
  }, [user]);

  useEffect(() => {
    if (typeof window === "undefined") return;
    const saved = localStorage.getItem("pms_theme");
    if (saved === "dark" || (!saved && window.matchMedia?.("(prefers-color-scheme: dark)").matches)) {
      setDarkMode(true);
      document.documentElement.classList.add("dark");
    }
  }, []);

  const toggleDarkMode = () => {
    setDarkMode((prev) => {
      const next = !prev;
      if (typeof window !== "undefined") {
        localStorage.setItem("pms_theme", next ? "dark" : "light");
        document.documentElement.classList.toggle("dark", next);
      }
      return next;
    });
  };

  const applyThemeColors = useCallback((g?: GeneralSettings | null) => {
    if (!g || typeof document === "undefined") return;
    const primary = g.theme_color || "#2563eb";
    const secondary = g.secondary_color || "#c59b43";
    document.documentElement.style.setProperty("--theme-color", primary);
    document.documentElement.style.setProperty("--secondary-color", secondary);
    if (typeof window !== "undefined") {
      localStorage.setItem("pms_theme_color", primary);
      localStorage.setItem("pms_secondary_color", secondary);
      if (g.company_name) {
        localStorage.setItem("pms_company_name", g.company_name);
      }
    }
  }, []);

  const refresh = useCallback(async () => {
    try {
      const [pubRes, langRes] = await Promise.all([
        apiFetch<{ general: GeneralSettings; maintenance_mode: boolean; website_cms?: Record<string, unknown> }>("/api/settings/public"),
        apiFetch<LanguageOption[]>("/api/languages/public?active_only=1"),
      ]);
      if (pubRes.data?.general) {
        setGeneral(pubRes.data.general);
        applyThemeColors(pubRes.data.general);
      }
      if (pubRes.data?.website_cms) {
        setWebsiteCms(pubRes.data.website_cms);
      }
      setMaintenanceMode(Boolean(pubRes.data?.maintenance_mode));
      const allowedLangs = (langRes.data || []).filter((l) => {
        const name = l.language.toLowerCase();
        return name === "english" || name === "amharic";
      });
      setLanguages(allowedLangs);

      const savedLang = typeof window !== "undefined" ? localStorage.getItem("pms_lang") : null;
      const validSaved = savedLang && allowedLangs.some((l) => l.language === savedLang);
      if (validSaved && savedLang) {
        setCurrentLang(savedLang);
      } else if (
        pubRes.data?.general?.default_language &&
        (pubRes.data.general.default_language === "english" || pubRes.data.general.default_language === "amharic")
      ) {
        setCurrentLang(pubRes.data.general.default_language);
      } else {
        setCurrentLang("english");
      }
    } catch {
      // ignore public config failure
    }

    try {
      const me = await apiFetch<{
        user: AuthUser;
        permissions: Record<string, number>;
        general: GeneralSettings;
        maintenance_mode: boolean;
      }>("/api/auth/me");
      setUser(me.data.user);
      setPermissions(me.data.permissions || {});
      if (me.data.general) {
        setGeneral(me.data.general);
        applyThemeColors(me.data.general);
      }
      setMaintenanceMode(Boolean(me.data.maintenance_mode));
    } catch {
      setUser(null);
      setPermissions({});
    } finally {
      setLoading(false);
    }
  }, [applyThemeColors]);

  const refreshPermissions = useCallback(async () => {
    try {
      const me = await apiFetch<{
        user: AuthUser;
        permissions: Record<string, number>;
        general: GeneralSettings;
        maintenance_mode: boolean;
      }>("/api/auth/refresh-permissions");
      setUser(me.data.user);
      setPermissions(me.data.permissions || {});
      if (me.data.general) {
        setGeneral(me.data.general);
        applyThemeColors(me.data.general);
      }
      setMaintenanceMode(Boolean(me.data.maintenance_mode));
    } catch {
      // ignore
    }
  }, [applyThemeColors]);

  useEffect(() => {
    refresh();
  }, [refresh]);

  useEffect(() => {
    const onDocClick = (e: MouseEvent) => {
      const target = e.target;
      if (
        target instanceof HTMLInputElement &&
        target.type === "date" &&
        !target.disabled &&
        !target.readOnly
      ) {
        try {
          (target as HTMLInputElement & { showPicker?: () => void }).showPicker?.();
        } catch {
          // ignore if browser blocks or picker is already open
        }
      }
    };
    document.addEventListener("click", onDocClick);
    return () => document.removeEventListener("click", onDocClick);
  }, []);

  const activeLangObj = languages.find((l) => l.language === currentLang);
  const rtl = Boolean(activeLangObj?.rtl);

  useEffect(() => {
    document.documentElement.dir = rtl ? "rtl" : "ltr";
    document.documentElement.lang = currentLang === "amharic" ? "am" : "en";
  }, [rtl, currentLang]);

  const setLanguage = (lang: string) => {
    setCurrentLang(lang);
    if (typeof window !== "undefined") {
      localStorage.setItem("pms_lang", lang);
    }
  };

  const isAm = currentLang === "amharic";

  const tr = (text: string) => {
    return translatePhrase(text, isAm);
  };

  const t = (key: string, fallback: string) => {
    const dbHit = activeLangObj?.translations?.[key];
    if (dbHit) return dbHit;
    return isAm ? translatePhrase(fallback, true) : fallback;
  };

  const isAdmin = Boolean(user && (user.group_id === 1 || user.is_admin_role));
  const isClient = user?.group_id === 3;
  const isMember = Boolean(user && !isAdmin && !isClient);

  const hasPermission = (key: string) => {
    if (!user) return false;
    if (isAdmin) return true;
    return permissions[key] === 1;
  };

  const logout = async () => {
    try {
      await apiFetch("/api/auth/logout", { method: "POST" });
    } catch {
      // ignore
    }
    setUser(null);
    window.location.href = "/portal/login";
  };

  return (
    <AuthContext.Provider
      value={{
        user,
        permissions,
        general,
        maintenanceMode,
        websiteCms,
        languages,
        currentLang,
        rtl,
        darkMode,
        loading,
        isAdmin: Boolean(isAdmin),
        isClient: Boolean(isClient),
        isMember: Boolean(isMember),
        hasPermission,
        t,
        tr,
        setLanguage,
        toggleDarkMode,
        refresh,
        refreshPermissions,
        logout,
        wsConnected,
        subscribe,
      }}
    >
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth() {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error("useAuth must be used inside AuthProvider");
  return ctx;
}
