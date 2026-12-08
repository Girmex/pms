"use client";

import React, { useEffect, useMemo, useRef, useState } from "react";
import Link from "next/link";
import { usePathname, useRouter } from "next/navigation";
import { useAuth } from "@/context/AuthContext";
import { useToast } from "@/context/ToastContext";
import { apiFetch } from "@/lib/api";
import {
  LayoutDashboard,
  FolderKanban,
  CheckSquare,
  Video,
  Users,
  UserPlus,
  CreditCard,
  Receipt,
  FileText,
  FileSpreadsheet,
  Package,
  Percent,
  UserCog,
  MessageSquare,
  Clock,
  GanttChart,
  CalendarDays,
  ListTodo,
  StickyNote,
  CalendarOff,
  Fingerprint,
  Mail,
  Settings,
  Bell,
  Globe,
  ChevronDown,
  ChevronRight,
  Menu,
  X,
  LogOut,
  User,
  Building2,
  Timer,
  Sun,
  Moon,
  LayoutTemplate,
  Inbox,
  PanelLeftClose,
  PanelLeftOpen,
  TrendingUp,
  type LucideIcon,
} from "lucide-react";

interface LiveNotif {
  id: number;
  notification: string;
  type: string;
  type_id: number;
  from_name: string;
  created: string;
}

interface NavLeaf {
  href: string;
  activeMatch?: string;
  label: string;
  icon: LucideIcon;
  badge?: number;
}

interface NavEntry {
  kind: "link" | "group";
  key: string;
  label: string;
  icon: LucideIcon;
  href?: string;
  badge?: number;
  items?: NavLeaf[];
}

interface NavSection {
  title: string;
  entries: NavEntry[];
}

type FlyoutState =
  | { kind: "group"; key: string; title: string; items: NavLeaf[]; top: number; left: number; pinned?: boolean }
  | { kind: "tooltip"; label: string; top: number; left: number }
  | null;

const SIDEBAR_COLLAPSED_KEY = "pms_sidebar_collapsed";

export function AppShell({
  title,
  permission,
  anyPermission,
  clientOrPermission,
  adminOnly,
  nonClientOnly,
  adminOrClientOnly,
  children,
}: {
  title?: string;
  permission?: string;
  anyPermission?: string[];
  clientOrPermission?: string;
  adminOnly?: boolean;
  nonClientOnly?: boolean;
  adminOrClientOnly?: boolean;
  children: React.ReactNode;
}) {
  const {
    user,
    general,
    maintenanceMode,
    languages,
    currentLang,
    setLanguage,
    darkMode,
    toggleDarkMode,
    loading,
    isAdmin,
    isClient,
    hasPermission,
    t,
    tr,
    logout,
    subscribe,
  } = useAuth();
  const pathname = usePathname();
  const router = useRouter();
  const toast = useToast();
  const pathnameRef = useRef(pathname);
  pathnameRef.current = pathname;

  const [sidebarOpen, setSidebarOpen] = useState(false);
  const [sidebarCollapsed, setSidebarCollapsed] = useState(false);
  const [openMenus, setOpenMenus] = useState<Record<string, boolean>>({});
  const [notifs, setNotifs] = useState<LiveNotif[]>([]);
  const [unreadChat, setUnreadChat] = useState(0);
  const [activeTimer, setActiveTimer] = useState(false);
  const [notifOpen, setNotifOpen] = useState(false);
  const [langOpen, setLangOpen] = useState(false);
  const [userMenuOpen, setUserMenuOpen] = useState(false);
  const [flyout, setFlyout] = useState<FlyoutState>(null);
  const [querySearch, setQuerySearch] = useState("");

  const flyoutCloseTimer = useRef<ReturnType<typeof setTimeout> | null>(null);
  const flyoutRef = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    setQuerySearch(typeof window !== "undefined" ? window.location.search : "");
  }, [pathname]);

  useEffect(() => {
    try {
      if (typeof window !== "undefined" && localStorage.getItem(SIDEBAR_COLLAPSED_KEY) === "1") {
        setSidebarCollapsed(true);
      }
    } catch {
      // ignore storage access issues
    }
  }, []);

  const toggleSidebarCollapsed = () => {
    setSidebarCollapsed((prev) => {
      const next = !prev;
      try {
        localStorage.setItem(SIDEBAR_COLLAPSED_KEY, next ? "1" : "0");
      } catch {
        // ignore storage access issues
      }
      setFlyout(null);
      return next;
    });
  };

  useEffect(() => {
    const next: Record<string, boolean> = {};
    if (pathname.startsWith("/portal/projects") || pathname.startsWith("/portal/tasks")) next.projects = true;
    if (
      pathname.startsWith("/portal/payments") ||
      pathname.startsWith("/portal/expenses") ||
      pathname.startsWith("/portal/cashflow")
    ) {
      next.finance = true;
    }
    if (pathname.startsWith("/portal/invoices") || pathname.startsWith("/portal/estimates") || pathname.startsWith("/portal/products")) next.sales = true;
    if (
      pathname.startsWith("/portal/clients") ||
      pathname.startsWith("/portal/leads") ||
      pathname.startsWith("/portal/contact-messages")
    ) {
      next.crm = true;
    }
    if (pathname.startsWith("/portal/gantt") || pathname.startsWith("/portal/calendar") || pathname.startsWith("/portal/timesheet")) next.schedule = true;
    if (pathname.startsWith("/portal/team") || pathname.startsWith("/portal/leaves") || pathname.startsWith("/portal/attendance")) next.team = true;
    if (
      pathname.startsWith("/portal/chat") ||
      pathname.startsWith("/portal/meetings") ||
      pathname.startsWith("/portal/todo") ||
      pathname.startsWith("/portal/notes") ||
      pathname.startsWith("/portal/broadcast")
    ) {
      next.collab = true;
    }
    if (Object.keys(next).length > 0) {
      setOpenMenus((prev) => ({ ...prev, ...next }));
    }
    setFlyout(null);
    setSidebarOpen(false);
  }, [pathname]);

  useEffect(() => {
    if (!flyout) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") setFlyout(null);
    };
    const onMouseDown = (e: MouseEvent) => {
      if (flyoutRef.current && !flyoutRef.current.contains(e.target as Node)) {
        const target = e.target as HTMLElement | null;
        if (!target?.closest("[data-sidebar-rail-trigger]")) {
          setFlyout(null);
        }
      }
    };
    window.addEventListener("keydown", onKeyDown);
    document.addEventListener("mousedown", onMouseDown);
    return () => {
      window.removeEventListener("keydown", onKeyDown);
      document.removeEventListener("mousedown", onMouseDown);
    };
  }, [flyout]);

  useEffect(() => {
    return () => {
      if (flyoutCloseTimer.current) clearTimeout(flyoutCloseTimer.current);
    };
  }, []);

  useEffect(() => {
    if (!loading && !user) {
      router.replace("/portal/login");
    } else if (!loading && user && maintenanceMode && !isAdmin) {
      router.replace("/portal/maintenance");
    }
  }, [loading, user, maintenanceMode, isAdmin, router]);

  useEffect(() => {
    if (!user) return;
    let active = true;
    const poll = async () => {
      try {
        const [notifRes, dashRes] = await Promise.all([
          apiFetch<{ notifications: LiveNotif[]; unread_msg_count: number }>("/api/notifications/live"),
          apiFetch<{ active_timer: unknown }>("/api/dashboard"),
        ]);
        if (!active) return;
        setNotifs(notifRes.data?.notifications || []);
        setUnreadChat(notifRes.data?.unread_msg_count || 0);
        setActiveTimer(Boolean(dashRes.data?.active_timer));
      } catch {
        // ignore polling error
      }
    };
    poll();
    const id = setInterval(poll, 60000);
    const events = ["notification:new", "chat:message", "chat:read", "chat:deleted", "contact:new", "contact:updated"];
    const unsubs = events.map((ev) =>
      subscribe(ev, (raw) => {
        poll();
        if (!active || !raw || typeof raw !== "object") return;
        const p = raw as {
          summary?: string;
          name?: string;
          from_id?: number;
          message?: string;
          type?: string;
        };
        if (ev === "contact:new") {
          const label = p.summary || p.name || "";
          toast.info(label ? `${tr("New inquiry")}: ${label}` : tr("New inquiry received"), {
            title: tr("Contact Message"),
          });
        } else if (ev === "chat:message") {
          if (p.from_id && p.from_id !== user.id && !pathnameRef.current.startsWith("/portal/chat")) {
            const snippet = (p.message || "").slice(0, 90);
            toast.info(snippet || tr("New chat message received"), {
              title: tr("New Message"),
            });
          }
        } else if (ev === "notification:new") {
          if (p.type && p.type !== "chat" && p.type !== "new_contact") {
            toast.info(tr("You have a new notification."));
          }
        }
      })
    );
    return () => {
      active = false;
      clearInterval(id);
      unsubs.forEach((u) => u());
    };
  }, [user, subscribe, toast, tr]);

  const navSections: NavSection[] = useMemo(() => {
    const sections: NavSection[] = [];

    const workspaceEntries: NavEntry[] = [
      {
        kind: "link",
        key: "dashboard",
        href: "/portal",
        label: t("dashboard", "Dashboard"),
        icon: LayoutDashboard,
      },
    ];

    if (isAdmin || hasPermission("project_view") || hasPermission("task_view")) {
      const items: NavLeaf[] = [];
      if (isAdmin || hasPermission("project_view")) {
        items.push({ href: "/portal/projects", label: tr("All Projects"), icon: FolderKanban });
      }
      if (isAdmin || hasPermission("task_view")) {
        items.push({ href: "/portal/tasks", label: t("tasks", "Tasks"), icon: CheckSquare });
      }
      if (items.length > 0) {
        workspaceEntries.push({
          kind: "group",
          key: "projects",
          label: t("projects", "Projects"),
          icon: FolderKanban,
          items,
        });
      }
    }

    if (!isClient || hasPermission("gantt_view") || hasPermission("calendar_view")) {
      const items: NavLeaf[] = [];
      if (isAdmin || hasPermission("gantt_view")) {
        items.push({ href: "/portal/gantt", label: t("gantt", "Gantt"), icon: GanttChart });
      }
      if (isAdmin || hasPermission("calendar_view")) {
        items.push({ href: "/portal/calendar", label: t("calendar", "Calendar"), icon: CalendarDays });
      }
      if (!isClient) {
        items.push({ href: "/portal/timesheet", label: t("timesheet", "Timesheet"), icon: Clock });
      }
      if (items.length > 0) {
        workspaceEntries.push({
          kind: "group",
          key: "schedule",
          label: tr("Schedule & Time"),
          icon: CalendarDays,
          items,
        });
      }
    }

    sections.push({ title: tr("Workspace"), entries: workspaceEntries });

    const commercialEntries: NavEntry[] = [];
    if (isAdmin || isClient || hasPermission("estimate_view")) {
      const items: NavLeaf[] = [];
      if (isAdmin || isClient) {
        items.push({ href: "/portal/invoices", label: t("invoices", "Invoices"), icon: FileText });
      }
      if (isAdmin || (!isClient && hasPermission("estimate_view"))) {
        items.push({ href: "/portal/estimates", label: t("estimates", "Estimates"), icon: FileSpreadsheet });
      }
      if (isAdmin) {
        items.push({ href: "/portal/products", label: t("products", "Products"), icon: Package });
        items.push({
          href: "/portal/taxes",
          label: t("taxes", "Taxes"),
          icon: Percent,
        });
      }
      if (items.length > 0) {
        commercialEntries.push({
          kind: "group",
          key: "sales",
          label: t("sales", "Sales"),
          icon: FileText,
          items,
        });
      }
    }

    if (isAdmin || isClient || hasPermission("expense_view")) {
      const items: NavLeaf[] = [];
      if (isAdmin || isClient) {
        items.push({
          href: "/portal/payments",
          label: isAdmin ? tr("Payments / Income") : tr("Payments"),
          icon: CreditCard,
        });
      }
      if (isAdmin || hasPermission("expense_view")) {
        items.push({ href: "/portal/expenses", label: t("expenses", "Expenses"), icon: Receipt });
      }
      if (isAdmin) {
        items.push({ href: "/portal/cashflow", label: tr("Cashflow"), icon: TrendingUp });
      }
      if (items.length > 0) {
        commercialEntries.push({
          kind: "group",
          key: "finance",
          label: t("finance", "Finance"),
          icon: CreditCard,
          items,
        });
      }
    }

    if (
      !isClient &&
      (isAdmin ||
        hasPermission("client_view") ||
        hasPermission("lead_view") ||
        hasPermission("lead_view_all") ||
        hasPermission("setting_view") ||
        hasPermission("setting_update"))
    ) {
      const items: NavLeaf[] = [];
      if (isAdmin || hasPermission("client_view")) {
        items.push({ href: "/portal/clients", label: t("clients", "Clients"), icon: Users });
      }
      if (isAdmin || hasPermission("lead_view")) {
        items.push({ href: "/portal/leads", label: t("leads", "Leads"), icon: UserPlus });
      }
      if (
        isAdmin ||
        hasPermission("lead_view") ||
        hasPermission("lead_view_all") ||
        hasPermission("setting_view") ||
        hasPermission("setting_update")
      ) {
        items.push({ href: "/portal/contact-messages", label: tr("Contact Messages"), icon: Inbox });
      }
      if (items.length > 0) {
        commercialEntries.push({
          kind: "group",
          key: "crm",
          label: tr("CRM"),
          icon: Users,
          items,
        });
      }
    }

    if (commercialEntries.length > 0) {
      sections.push({ title: tr("Commercial"), entries: commercialEntries });
    }

    const peopleEntries: NavEntry[] = [];
    if (!isClient) {
      const items: NavLeaf[] = [];
      if (isAdmin || hasPermission("user_view")) {
        items.push({ href: "/portal/team", label: t("team_members", "Team Members"), icon: UserCog });
      }
      items.push({ href: "/portal/attendance", label: t("attendance", "Attendance"), icon: Fingerprint });
      items.push({ href: "/portal/leaves", label: t("leaves", "Leaves"), icon: CalendarOff });
      peopleEntries.push({
        kind: "group",
        key: "team",
        label: tr("Team & HR"),
        icon: UserCog,
        items,
      });
    }

    if (
      isAdmin ||
      hasPermission("chat_view") ||
      hasPermission("meetings_view") ||
      hasPermission("todo_view") ||
      hasPermission("notes_view")
    ) {
      const items: NavLeaf[] = [];
      if (isAdmin || hasPermission("chat_view")) {
        items.push({ href: "/portal/chat", label: t("chat", "Chat"), icon: MessageSquare, badge: unreadChat });
      }
      if (isAdmin || hasPermission("meetings_view")) {
        items.push({ href: "/portal/meetings", label: t("video_meetings", "Video Meetings"), icon: Video });
      }
      if (isAdmin || hasPermission("todo_view")) {
        items.push({ href: "/portal/todo", label: t("todo", "ToDo"), icon: ListTodo });
      }
      if (isAdmin || hasPermission("notes_view")) {
        items.push({ href: "/portal/notes", label: t("notes", "Notes"), icon: StickyNote });
      }
      if (isAdmin) {
        items.push({ href: "/portal/broadcast", label: t("broadcast_mail", "Broadcast Mail"), icon: Mail });
      }
      if (items.length > 0) {
        peopleEntries.push({
          kind: "group",
          key: "collab",
          label: tr("Collaborate"),
          icon: MessageSquare,
          badge: unreadChat,
          items,
        });
      }
    }

    if (peopleEntries.length > 0) {
      sections.push({ title: tr("People & Tools"), entries: peopleEntries });
    }

    const adminEntries: NavEntry[] = [];
    if (isAdmin) {
      adminEntries.push({
        kind: "link",
        key: "website",
        href: "/portal/website",
        label: tr("Website CMS"),
        icon: LayoutTemplate,
      });
    }
    if (isClient) {
      adminEntries.push({
        kind: "link",
        key: "company",
        href: "/portal/company",
        label: t("company", "Company"),
        icon: Building2,
      });
    }
    if (isAdmin || hasPermission("setting_view")) {
      adminEntries.push({
        kind: "link",
        key: "settings",
        href: "/portal/settings",
        label: t("settings", "Settings"),
        icon: Settings,
      });
    }

    if (adminEntries.length > 0) {
      sections.push({ title: tr("Admin"), entries: adminEntries });
    }

    return sections;
  }, [isAdmin, isClient, hasPermission, t, tr, unreadChat]);

  interface BreadcrumbItem {
    label: string;
    href?: string;
  }

  const breadcrumbs = useMemo<BreadcrumbItem[]>(() => {
    const dashLabel = t("dashboard", "Dashboard");
    const items: BreadcrumbItem[] = [{ label: dashLabel, href: "/portal" }];
    if (!pathname || pathname === "/portal") {
      return items;
    }

    let matched = false;

    for (const section of navSections) {
      for (const entry of section.entries) {
        if (entry.kind === "group" && entry.items) {
          for (const leaf of entry.items) {
            const [leafPath, leafQuery] = leaf.href.split("?");
            if (leafQuery && pathname === leafPath && querySearch.includes(leafQuery)) {
              items.push({ label: entry.label });
              items.push({ label: leaf.label, href: leaf.href });
              matched = true;
              break;
            }
          }
        }
        if (matched) break;
      }
      if (matched) break;
    }

    if (!matched) {
      for (const section of navSections) {
        for (const entry of section.entries) {
          if (entry.kind === "link" && entry.href) {
            const base = entry.href.split("?")[0];
            if (base === "/portal") continue;
            if (pathname === base) {
              items.push({ label: entry.label, href: entry.href });
              matched = true;
              break;
            }
            if (pathname.startsWith(base + "/")) {
              items.push({ label: entry.label, href: entry.href });
              if (title) items.push({ label: tr(title) });
              matched = true;
              break;
            }
          } else if (entry.kind === "group" && entry.items) {
            for (const leaf of entry.items) {
              if (leaf.href.includes("?")) continue;
              const base = leaf.href;
              if (pathname === base) {
                items.push({ label: entry.label });
                items.push({ label: leaf.label, href: leaf.href });
                matched = true;
                break;
              }
              if (pathname.startsWith(base + "/")) {
                items.push({ label: entry.label });
                items.push({ label: leaf.label, href: leaf.href });
                if (title) items.push({ label: tr(title) });
                matched = true;
                break;
              }
            }
            if (matched) break;
          }
        }
        if (matched) break;
      }
    }

    if (!matched) {
      const seg = pathname.split("/").filter(Boolean).pop() || "";
      const fallbackLabel = title ? tr(title) : seg.replace(/-/g, " ");
      if (fallbackLabel) {
        items.push({ label: fallbackLabel });
      }
    }

    return items;
  }, [pathname, querySearch, navSections, title, t, tr]);

  if (loading || !user) {
    return (
      <div className="min-h-screen flex items-center justify-center bg-slate-50 dark:bg-slate-950">
        <div className="animate-spin rounded-full h-10 w-10 border-b-2 border-primary" />
      </div>
    );
  }

  const isHrefActive = (href: string, activeMatch?: string) => {
    const target = activeMatch || href.split("?")[0];
    return pathname === target || (target !== "/portal" && target !== "/" && pathname.startsWith(target + "/"));
  };

  const toggleMenu = (key: string) => {
    setOpenMenus((prev) => ({ ...prev, [key]: !prev[key] }));
  };

  const cancelFlyoutClose = () => {
    if (flyoutCloseTimer.current) {
      clearTimeout(flyoutCloseTimer.current);
      flyoutCloseTimer.current = null;
    }
  };

  const scheduleFlyoutClose = () => {
    cancelFlyoutClose();
    flyoutCloseTimer.current = setTimeout(() => {
      setFlyout((prev) => (prev?.kind === "group" && prev.pinned ? prev : null));
    }, 130);
  };

  const openGroupFlyout = (e: React.MouseEvent<HTMLElement>, entry: NavEntry, pin = false) => {
    if (!sidebarCollapsed || !entry.items?.length) return;
    cancelFlyoutClose();
    const rect = e.currentTarget.getBoundingClientRect();
    const estimatedHeight = 48 + entry.items.length * 40;
    const maxTop = Math.max(12, window.innerHeight - estimatedHeight - 16);
    setFlyout((prev) => {
      if (pin && prev?.kind === "group" && prev.key === entry.key && prev.pinned) {
        return null;
      }
      return {
        kind: "group",
        key: entry.key,
        title: entry.label,
        items: entry.items || [],
        top: Math.max(12, Math.min(rect.top, maxTop)),
        left: rect.right + 10,
        pinned: pin,
      };
    });
  };

  const openTooltipFlyout = (e: React.MouseEvent<HTMLElement>, label: string) => {
    if (!sidebarCollapsed) return;
    cancelFlyoutClose();
    const rect = e.currentTarget.getBoundingClientRect();
    setFlyout({
      kind: "tooltip",
      label,
      top: rect.top + rect.height / 2,
      left: rect.right + 10,
    });
  };

  const sidebarNavCls = (active: boolean) =>
    `flex items-center gap-3 px-3 py-2 rounded-lg text-sm font-medium transition ${
      sidebarCollapsed ? "lg:justify-center lg:px-0 lg:w-11 lg:h-10 lg:mx-auto" : ""
    } ${
      active
        ? "text-white shadow-sm"
        : "text-slate-300 hover:bg-slate-800/80 hover:text-white"
    }`;

  const notifHref = (n: LiveNotif) => {
    if (n.type.includes("project")) return `/portal/projects/${n.type_id}`;
    if (n.type.includes("task")) return `/portal/tasks`;
    if (n.type.includes("invoice") || n.type.includes("bank") || n.type === "payment_received")
      return `/portal/invoices/${n.type_id}`;
    if (n.type.includes("estimate")) return `/portal/estimates/${n.type_id}`;
    if (n.type.includes("meeting")) return `/portal/meetings/${n.type_id}`;
    if (n.type.includes("leave")) return `/portal/leaves`;
    if (n.type.includes("contact")) return `/portal/contact-messages`;
    if (n.type.includes("lead")) return `/portal/leads`;
    return `/portal/notifications`;
  };

  return (
    <div className="h-screen overflow-hidden flex bg-slate-50">
      {sidebarOpen && (
        <div
          className="fixed inset-0 bg-slate-950/60 z-30 lg:hidden"
          onClick={() => setSidebarOpen(false)}
        />
      )}

      {/* Fixed-height contrasting sidebar */}
      <aside
        className={`fixed lg:static inset-y-0 left-0 z-40 h-full shrink-0 w-64 ${
          sidebarCollapsed ? "lg:w-20" : "lg:w-64"
        } bg-[#0f172a] dark:bg-[#060a13] text-slate-200 border-r border-slate-800 flex flex-col transition-all duration-200 ${
          sidebarOpen ? "translate-x-0" : "-translate-x-full lg:translate-x-0"
        }`}
      >
        <div
          className={`h-16 px-4 flex items-center border-b border-slate-800 shrink-0 ${
            sidebarCollapsed ? "justify-between lg:justify-center lg:px-2" : "justify-between"
          }`}
        >
          <Link
            href="/portal"
            className="flex items-center gap-2.5 font-bold text-lg text-white truncate min-w-0"
          >
            {general.full_logo ? (
              <span className="bg-white/95 rounded-md px-1.5 py-0.5 flex items-center justify-center shrink-0">
                <img
                  src={`/uploads/logos/${general.full_logo}`}
                  alt="Logo"
                  className={sidebarCollapsed ? "h-7 w-7 object-contain" : "h-7 object-contain"}
                />
              </span>
            ) : (
              <>
                <span
                  className="w-8 h-8 rounded-lg flex items-center justify-center text-white text-sm font-bold shrink-0 shadow-sm"
                  style={{ backgroundColor: "var(--theme-color)" }}
                >
                  {(general.company_name || "TP").slice(0, 2).toUpperCase()}
                </span>
                <span className={`truncate ${sidebarCollapsed ? "lg:hidden" : ""}`}>
                  {general.company_name || "TimWork PMS"}
                </span>
              </>
            )}
          </Link>

          {!sidebarCollapsed && (
            <button
              type="button"
              onClick={toggleSidebarCollapsed}
              className="hidden lg:inline-flex p-1.5 rounded-lg text-slate-400 hover:text-white hover:bg-slate-800 transition shrink-0"
              title={tr("Minimize Sidebar")}
              aria-label={tr("Minimize Sidebar")}
            >
              <PanelLeftClose className="w-4 h-4" />
            </button>
          )}

          <button
            className="lg:hidden p-1 text-slate-400 hover:text-white"
            onClick={() => setSidebarOpen(false)}
          >
            <X className="w-5 h-5" />
          </button>
        </div>

        <div
          className={`px-4 py-2 border-b border-slate-800/90 flex items-center justify-between bg-slate-900/70 shrink-0 ${
            sidebarCollapsed ? "lg:hidden" : ""
          }`}
        >
          <span className="text-[11px] font-semibold uppercase tracking-wider text-slate-400">{tr("Role")}</span>
          <span className="text-[11px] font-semibold px-2 py-0.5 rounded-full bg-slate-800 theme-text-light border border-slate-700">
            {tr(user.role)}
          </span>
        </div>

        <nav className="flex-1 overflow-y-auto overflow-x-hidden p-3 space-y-1">
          {navSections.map((section, sIdx) => (
            <React.Fragment key={section.title}>
              {sidebarCollapsed ? (
                sIdx > 0 && <div className="hidden lg:block my-2 mx-2 border-t border-slate-800" />
              ) : null}
              <div
                className={`px-3 ${sIdx === 0 ? "pt-1" : "pt-3"} pb-1 text-[10px] font-bold uppercase tracking-wider text-slate-400 ${
                  sidebarCollapsed ? "lg:hidden" : ""
                }`}
              >
                {section.title}
              </div>

              {section.entries.map((entry) => {
                const EntryIcon = entry.icon;

                if (entry.kind === "link" && entry.href) {
                  const active = isHrefActive(entry.href);
                  return (
                    <Link
                      key={entry.key}
                      href={entry.href}
                      data-sidebar-rail-trigger="1"
                      onMouseEnter={(e) => openTooltipFlyout(e, entry.label)}
                      onMouseLeave={scheduleFlyoutClose}
                      className={sidebarNavCls(active)}
                      style={active ? { backgroundColor: "var(--theme-color)" } : undefined}
                    >
                      <EntryIcon className="w-4 h-4 shrink-0" />
                      <span className={`truncate ${sidebarCollapsed ? "lg:hidden" : ""}`}>{entry.label}</span>
                    </Link>
                  );
                }

                const items = entry.items || [];
                const groupHasActive = items.some((item) => isHrefActive(item.href, item.activeMatch));
                const isOpen = Boolean(openMenus[entry.key]);
                const flyoutOpen = flyout?.kind === "group" && flyout.key === entry.key;

                return (
                  <div key={entry.key}>
                    <button
                      type="button"
                      data-sidebar-rail-trigger="1"
                      onClick={(e) => {
                        if (sidebarCollapsed && window.innerWidth >= 1024) {
                          openGroupFlyout(e, entry, true);
                        } else {
                          toggleMenu(entry.key);
                        }
                      }}
                      onMouseEnter={(e) => openGroupFlyout(e, entry, false)}
                      onMouseLeave={scheduleFlyoutClose}
                      className={`relative w-full flex items-center justify-between px-3 py-2 rounded-lg text-sm font-medium transition ${
                        sidebarCollapsed ? "lg:justify-center lg:px-0 lg:w-11 lg:h-10 lg:mx-auto" : ""
                      } ${
                        sidebarCollapsed && groupHasActive
                          ? "text-white shadow-sm"
                          : flyoutOpen || groupHasActive
                            ? "bg-slate-800/90 text-white"
                            : "text-slate-300 hover:bg-slate-800/80 hover:text-white"
                      }`}
                      style={
                        sidebarCollapsed && groupHasActive
                          ? { backgroundColor: "var(--theme-color)" }
                          : undefined
                      }
                    >
                      <span className="flex items-center gap-3 min-w-0">
                        <EntryIcon className="w-4 h-4 shrink-0" />
                        <span className={`truncate ${sidebarCollapsed ? "lg:hidden" : ""}`}>{entry.label}</span>
                        {entry.badge && entry.badge > 0 ? (
                          <span
                            className={`px-1.5 py-0.5 text-[10px] rounded-full bg-primary text-white ${
                              sidebarCollapsed ? "lg:hidden" : ""
                            }`}
                          >
                            {entry.badge}
                          </span>
                        ) : null}
                      </span>
                      <ChevronDown
                        className={`w-4 h-4 shrink-0 transition ${isOpen ? "rotate-180" : ""} ${
                          sidebarCollapsed ? "lg:hidden" : ""
                        }`}
                      />
                      {sidebarCollapsed && entry.badge && entry.badge > 0 ? (
                        <span className="hidden lg:block absolute top-1.5 right-1.5 w-2 h-2 rounded-full bg-rose-400 ring-2 ring-[#0f172a]" />
                      ) : null}
                    </button>

                    {isOpen && (
                      <div
                        className={`ml-6 mt-1 space-y-1 border-l border-slate-700/80 pl-3 ${
                          sidebarCollapsed ? "lg:hidden" : ""
                        }`}
                      >
                        {items.map((item) => {
                          const ItemIcon = item.icon;
                          const itemActive = isHrefActive(item.href, item.activeMatch);
                          return (
                            <Link
                              key={item.href}
                              href={item.href}
                              className={`flex items-center gap-2.5 px-3 py-1.5 rounded-lg text-sm font-medium transition ${
                                itemActive
                                  ? "text-white shadow-sm"
                                  : "text-slate-300 hover:bg-slate-800/80 hover:text-white"
                              }`}
                              style={itemActive ? { backgroundColor: "var(--theme-color)" } : undefined}
                            >
                              <ItemIcon className="w-3.5 h-3.5 shrink-0" />
                              <span className="flex-1 truncate">{item.label}</span>
                              {item.badge && item.badge > 0 ? (
                                <span className="px-1.5 py-0.5 text-[10px] rounded-full bg-white/20 text-white">
                                  {item.badge}
                                </span>
                              ) : null}
                            </Link>
                          );
                        })}
                      </div>
                    )}
                  </div>
                );
              })}
            </React.Fragment>
          ))}
        </nav>

        <div className="p-3 border-t border-slate-800 shrink-0 space-y-2">
          {sidebarCollapsed && (
            <button
              type="button"
              onClick={toggleSidebarCollapsed}
              data-sidebar-rail-trigger="1"
              onMouseEnter={(e) => openTooltipFlyout(e, tr("Expand Sidebar"))}
              onMouseLeave={scheduleFlyoutClose}
              className="hidden lg:flex w-11 h-10 mx-auto items-center justify-center rounded-lg text-slate-300 bg-slate-800/70 hover:bg-slate-800 hover:text-white transition"
              aria-label={tr("Expand Sidebar")}
            >
              <PanelLeftOpen className="w-4 h-4" />
            </button>
          )}
          <Link
            href="/"
            data-sidebar-rail-trigger="1"
            onMouseEnter={(e) => openTooltipFlyout(e, tr("Public Website"))}
            onMouseLeave={scheduleFlyoutClose}
            className={`flex items-center justify-center gap-2 px-3 py-2 rounded-lg text-xs font-medium text-slate-200 bg-slate-800/90 hover:bg-slate-700 hover:text-white transition ${
              sidebarCollapsed ? "lg:w-11 lg:h-10 lg:px-0 lg:mx-auto" : ""
            }`}
          >
            <Globe className="w-3.5 h-3.5 shrink-0" />
            <span className={sidebarCollapsed ? "lg:hidden" : ""}>{tr("Public Website")}</span>
          </Link>
        </div>
      </aside>

      {/* Floating toolbar menu / tooltip for minimized icon rail */}
      {sidebarCollapsed && flyout && (
        <div
          ref={flyoutRef}
          onMouseEnter={cancelFlyoutClose}
          onMouseLeave={scheduleFlyoutClose}
          style={{ top: flyout.top, left: flyout.left }}
          className="hidden lg:block fixed z-50"
        >
          {flyout.kind === "tooltip" ? (
            <div className="-translate-y-1/2 px-3 py-1.5 rounded-lg bg-[#0f172a] dark:bg-slate-900 text-white text-xs font-medium shadow-xl border border-slate-700 whitespace-nowrap pointer-events-none">
              {flyout.label}
            </div>
          ) : (
            <div className="w-56 rounded-xl bg-[#0f172a] dark:bg-[#0b1120] text-slate-100 border border-slate-700/90 shadow-2xl py-2 overflow-hidden">
              <div className="px-3.5 py-1.5 border-b border-slate-800 flex items-center justify-between text-[11px] font-bold uppercase tracking-wider text-slate-400">
                <span>{flyout.title}</span>
                <ChevronRight className="w-3.5 h-3.5 text-slate-500" />
              </div>
              <div className="p-1.5 space-y-0.5">
                {flyout.items.map((item) => {
                  const ItemIcon = item.icon;
                  const active = isHrefActive(item.href, item.activeMatch);
                  return (
                    <Link
                      key={item.href}
                      href={item.href}
                      onClick={() => setFlyout(null)}
                      className={`flex items-center gap-2.5 px-3 py-2 rounded-lg text-xs font-medium transition ${
                        active ? "text-white shadow-sm" : "text-slate-300 hover:bg-slate-800 hover:text-white"
                      }`}
                      style={active ? { backgroundColor: "var(--theme-color)" } : undefined}
                    >
                      <ItemIcon className="w-3.5 h-3.5 shrink-0" />
                      <span className="flex-1 truncate">{item.label}</span>
                      {item.badge && item.badge > 0 ? (
                        <span className="px-1.5 py-0.5 text-[10px] rounded-full bg-primary text-white">
                          {item.badge}
                        </span>
                      ) : null}
                    </Link>
                  );
                })}
              </div>
            </div>
          )}
        </div>
      )}

      {/* Independently scrollable right main section */}
      <div className="flex-1 flex flex-col min-w-0 h-full overflow-y-auto">
        <header className="h-16 shrink-0 bg-white border-b border-slate-200 px-4 lg:px-6 flex items-center justify-between sticky top-0 z-20">
          <div className="flex items-center gap-3 min-w-0">
            <button
              type="button"
              className="lg:hidden p-2 rounded-lg text-slate-600 hover:bg-slate-100"
              onClick={() => setSidebarOpen(true)}
            >
              <Menu className="w-5 h-5" />
            </button>
            <button
              type="button"
              onClick={toggleSidebarCollapsed}
              className="hidden lg:inline-flex p-2 rounded-lg text-slate-600 hover:bg-slate-100 transition"
              title={sidebarCollapsed ? tr("Expand Sidebar") : tr("Minimize Sidebar")}
              aria-label={sidebarCollapsed ? tr("Expand Sidebar") : tr("Minimize Sidebar")}
            >
              {sidebarCollapsed ? <PanelLeftOpen className="w-5 h-5" /> : <PanelLeftClose className="w-5 h-5" />}
            </button>
            {title && <h1 className="text-lg font-semibold text-slate-900 truncate">{tr(title)}</h1>}
          </div>

          <div className="flex items-center gap-2 sm:gap-3">
            {!isClient && activeTimer && (
              <Link
                href="/portal/timesheet"
                className="flex items-center gap-1.5 px-3 py-1.5 rounded-full bg-rose-50 text-rose-600 text-xs font-semibold animate-pulse"
              >
                <Timer className="w-4 h-4" />
                <span className="hidden sm:inline">{tr("Timer Running")}</span>
              </Link>
            )}

            {/* Notifications */}
            <div className="relative">
              <button
                onClick={() => {
                  setNotifOpen(!notifOpen);
                  setLangOpen(false);
                  setUserMenuOpen(false);
                }}
                className="relative p-2 rounded-lg text-slate-600 hover:bg-slate-100"
              >
                <Bell className="w-5 h-5" />
                {(notifs.length > 0 || unreadChat > 0) && (
                  <span className="absolute top-1.5 right-1.5 w-2 h-2 rounded-full bg-primary" />
                )}
              </button>
              {notifOpen && (
                <div className="absolute right-0 mt-2 w-80 bg-white rounded-xl border border-slate-200 shadow-lg py-2 z-50">
                  <div className="px-4 py-2 border-b border-slate-100 flex items-center justify-between">
                    <span className="text-xs font-semibold uppercase text-slate-500">{t("notifications", "Notifications")}</span>
                    <Link href="/portal/notifications" className="text-xs text-primary font-medium" onClick={() => setNotifOpen(false)}>
                      {tr("View All")}
                    </Link>
                  </div>
                  <div className="max-h-72 overflow-y-auto divide-y divide-slate-100">
                    {notifs.length === 0 ? (
                      <div className="px-4 py-6 text-center text-xs text-slate-400">
                        {tr("No unread notifications")}
                      </div>
                    ) : (
                      notifs.map((n) => (
                        <Link
                          key={n.id}
                          href={notifHref(n)}
                          onClick={() => setNotifOpen(false)}
                          className="block px-4 py-2.5 hover:bg-slate-50"
                        >
                          <div className="text-xs font-semibold text-slate-800">{n.from_name}</div>
                          <div className="text-xs text-slate-600 truncate">
                            [{n.type}] {n.notification}
                          </div>
                        </Link>
                      ))
                    )}
                  </div>
                </div>
              )}
            </div>

            {/* Dark Mode Toggle */}
            <button
              type="button"
              onClick={toggleDarkMode}
              className="p-2 rounded-lg text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-800"
              title={darkMode ? "Switch to Light Mode" : "Switch to Dark Mode"}
              aria-label={darkMode ? "Switch to Light Mode" : "Switch to Dark Mode"}
            >
              {darkMode ? <Sun className="w-5 h-5 text-amber-400" /> : <Moon className="w-5 h-5" />}
            </button>

            {/* Languages */}
            <div className="relative">
              <button
                onClick={() => {
                  setLangOpen(!langOpen);
                  setNotifOpen(false);
                  setUserMenuOpen(false);
                }}
                className="flex items-center gap-1.5 px-2.5 py-1.5 rounded-lg text-slate-600 hover:bg-slate-100 text-xs font-medium capitalize"
              >
                <Globe className="w-4 h-4" />
                <span className="hidden sm:inline">{currentLang === "amharic" ? "አማርኛ" : "English"}</span>
              </button>
              {langOpen && (
                <div className="absolute right-0 mt-2 w-44 bg-white rounded-xl border border-slate-200 shadow-lg py-1 z-50">
                  {languages.map((l) => (
                    <button
                      key={l.id}
                      onClick={() => {
                        setLanguage(l.language);
                        setLangOpen(false);
                      }}
                      className={`w-full text-left px-3 py-2 text-xs capitalize hover:bg-slate-50 ${
                        currentLang === l.language ? "font-semibold text-primary" : "text-slate-700"
                      }`}
                    >
                      {l.language === "amharic"
                        ? "አማርኛ"
                        : l.language.charAt(0).toUpperCase() + l.language.slice(1)}{" "}
                      {l.rtl ? "(RTL)" : ""}
                    </button>
                  ))}
                </div>
              )}
            </div>

            {/* User menu */}
            <div className="relative">
              <button
                onClick={() => {
                  setUserMenuOpen(!userMenuOpen);
                  setNotifOpen(false);
                  setLangOpen(false);
                }}
                className="flex items-center gap-2 pl-2 pr-3 py-1.5 rounded-lg hover:bg-slate-100"
              >
                {user.profile ? (
                  <img
                    src={`/uploads/profiles/${user.profile}`}
                    alt={user.first_name}
                    className="w-8 h-8 rounded-full object-cover"
                  />
                ) : (
                  <span
                    className="w-8 h-8 rounded-full flex items-center justify-center text-white text-xs font-bold"
                    style={{ backgroundColor: "var(--theme-color)" }}
                  >
                    {(user.first_name?.[0] || "U").toUpperCase()}
                    {(user.last_name?.[0] || "").toUpperCase()}
                  </span>
                )}
                <div className="hidden md:block text-left">
                  <div className="text-xs font-semibold text-slate-800">
                    {user.first_name} {user.last_name}
                  </div>
                  <div className="text-[11px] text-slate-500">{tr(user.role)}</div>
                </div>
              </button>
              {userMenuOpen && (
                <div className="absolute right-0 mt-2 w-48 bg-white rounded-xl border border-slate-200 shadow-lg py-1 z-50">
                  <Link
                    href="/portal/profile"
                    onClick={() => setUserMenuOpen(false)}
                    className="flex items-center gap-2 px-4 py-2 text-xs text-slate-700 hover:bg-slate-50"
                  >
                    <User className="w-4 h-4" /> {t("profile", "Profile")}
                  </Link>
                  {isClient && (
                    <Link
                      href="/portal/company"
                      onClick={() => setUserMenuOpen(false)}
                      className="flex items-center gap-2 px-4 py-2 text-xs text-slate-700 hover:bg-slate-50"
                    >
                      <Building2 className="w-4 h-4" /> {t("company", "Company")}
                    </Link>
                  )}
                  <button
                    onClick={logout}
                    className="w-full flex items-center gap-2 px-4 py-2 text-xs text-rose-600 hover:bg-rose-50"
                  >
                    <LogOut className="w-4 h-4" /> {t("logout", "Logout")}
                  </button>
                </div>
              )}
            </div>
          </div>
        </header>

        <main className="flex-1 p-4 lg:p-6">
          {(adminOnly && !isAdmin) ||
          (nonClientOnly && isClient) ||
          (adminOrClientOnly && !isAdmin && !isClient) ||
          (clientOrPermission && !isAdmin && !isClient && !hasPermission(clientOrPermission)) ||
          (permission && !isAdmin && !hasPermission(permission)) ||
          (anyPermission && !isAdmin && !anyPermission.some((k) => hasPermission(k))) ? (
            <div className="card p-8 max-w-lg mx-auto text-center space-y-3 mt-10">
              <h2 className="text-lg font-bold text-slate-900">{tr("Access Denied")}</h2>
              <p className="text-sm text-slate-500">
                {tr(user.role)}
              </p>
              <Link href="/portal" className="btn-primary inline-flex">
                {tr("Back to Dashboard")}
              </Link>
            </div>
          ) : (
            <>
              <nav
                aria-label="Breadcrumb"
                className="mb-4 flex flex-wrap items-center gap-1.5 text-xs text-slate-500 dark:text-slate-400"
              >
                {breadcrumbs.map((crumb, idx) => {
                  const isLast = idx === breadcrumbs.length - 1;
                  const isFirst = idx === 0;
                  return (
                    <React.Fragment key={`${crumb.label}-${idx}`}>
                      {idx > 0 && (
                        <ChevronRight className="w-3.5 h-3.5 text-slate-400 dark:text-slate-500 shrink-0" />
                      )}
                      {crumb.href && !isLast ? (
                        <Link
                          href={crumb.href}
                          className="inline-flex items-center gap-1 hover:text-primary dark:hover:text-primary transition font-medium"
                        >
                          {isFirst && <LayoutDashboard className="w-3.5 h-3.5 shrink-0" />}
                          <span>{crumb.label}</span>
                        </Link>
                      ) : (
                        <span
                          className={`inline-flex items-center gap-1 ${
                            isLast
                              ? "font-semibold text-slate-800 dark:text-slate-200"
                              : "text-slate-500 dark:text-slate-400"
                          }`}
                          aria-current={isLast ? "page" : undefined}
                        >
                          {isFirst && <LayoutDashboard className="w-3.5 h-3.5 shrink-0" />}
                          <span>{crumb.label}</span>
                        </span>
                      )}
                    </React.Fragment>
                  );
                })}
              </nav>
              {children}
            </>
          )}
        </main>

        <footer className="px-6 py-3 border-t border-slate-200 bg-white text-xs text-slate-500 flex items-center justify-between shrink-0">
          <span>{tr(general.footer_text || "TimWork PMS - All Rights Reserved")}</span>
          <span>{tr("Construction Management Portal")}</span>
        </footer>
      </div>
    </div>
  );
}
