"use client";

import React, { createContext, useCallback, useContext, useEffect, useMemo, useRef, useState } from "react";
import { AlertCircle, AlertTriangle, CheckCircle2, Info, X } from "lucide-react";

export type ToastVariant = "success" | "error" | "info" | "warning";

export interface ToastOptions {
  title?: string;
  duration?: number;
}

interface ToastItem {
  id: string;
  message: string;
  variant: ToastVariant;
  title?: string;
  duration: number;
}

export interface ToastContextValue {
  showToast: (message: string, variant?: ToastVariant, opts?: ToastOptions) => void;
  success: (message: string, opts?: ToastOptions) => void;
  error: (message: string, opts?: ToastOptions) => void;
  info: (message: string, opts?: ToastOptions) => void;
  warning: (message: string, opts?: ToastOptions) => void;
}

const ToastContext = createContext<ToastContextValue | null>(null);

const VARIANT_STYLES: Record<
  ToastVariant,
  {
    container: string;
    iconWrap: string;
    icon: React.ComponentType<{ size?: number; className?: string }>;
  }
> = {
  success: {
    container:
      "border-emerald-200 dark:border-emerald-800/70 bg-white/95 dark:bg-slate-900/95 text-slate-900 dark:text-slate-100",
    iconWrap: "bg-emerald-50 dark:bg-emerald-950/60 text-emerald-600 dark:text-emerald-400",
    icon: CheckCircle2,
  },
  error: {
    container:
      "border-rose-200 dark:border-rose-800/70 bg-white/95 dark:bg-slate-900/95 text-slate-900 dark:text-slate-100",
    iconWrap: "bg-rose-50 dark:bg-rose-950/60 text-rose-600 dark:text-rose-400",
    icon: AlertCircle,
  },
  warning: {
    container:
      "border-amber-200 dark:border-amber-800/70 bg-white/95 dark:bg-slate-900/95 text-slate-900 dark:text-slate-100",
    iconWrap: "bg-amber-50 dark:bg-amber-950/60 text-amber-600 dark:text-amber-400",
    icon: AlertTriangle,
  },
  info: {
    container:
      "border-sky-200 dark:border-sky-800/70 bg-white/95 dark:bg-slate-900/95 text-slate-900 dark:text-slate-100",
    iconWrap: "bg-sky-50 dark:bg-sky-950/60 text-sky-600 dark:text-sky-400",
    icon: Info,
  },
};

export function ToastProvider({ children }: { children: React.ReactNode }) {
  const [toasts, setToasts] = useState<ToastItem[]>([]);
  const timersRef = useRef<Map<string, ReturnType<typeof setTimeout>>>(new Map());

  const dismiss = useCallback((id: string) => {
    const timer = timersRef.current.get(id);
    if (timer) {
      clearTimeout(timer);
      timersRef.current.delete(id);
    }
    setToasts((prev) => prev.filter((item) => item.id !== id));
  }, []);

  useEffect(() => {
    const timers = timersRef.current;
    return () => {
      timers.forEach((timer) => clearTimeout(timer));
      timers.clear();
    };
  }, []);

  const showToast = useCallback(
    (message: string, variant: ToastVariant = "info", opts?: ToastOptions) => {
      const text = (message || "").trim();
      if (!text) return;
      const id = `${Date.now()}-${Math.random().toString(36).slice(2, 8)}`;
      const duration = opts?.duration ?? (variant === "error" ? 5500 : 4200);

      setToasts((prev) => {
        const next = [...prev, { id, message: text, variant, title: opts?.title, duration }];
        if (next.length > 5) {
          const evicted = next.shift();
          if (evicted) {
            const oldTimer = timersRef.current.get(evicted.id);
            if (oldTimer) {
              clearTimeout(oldTimer);
              timersRef.current.delete(evicted.id);
            }
          }
        }
        return next;
      });

      if (duration > 0) {
        const timer = setTimeout(() => dismiss(id), duration);
        timersRef.current.set(id, timer);
      }
    },
    [dismiss]
  );

  const value = useMemo<ToastContextValue>(
    () => ({
      showToast,
      success: (message, opts) => showToast(message, "success", opts),
      error: (message, opts) => showToast(message, "error", opts),
      info: (message, opts) => showToast(message, "info", opts),
      warning: (message, opts) => showToast(message, "warning", opts),
    }),
    [showToast]
  );

  return (
    <ToastContext.Provider value={value}>
      {children}
      <div
        aria-live="polite"
        aria-atomic="false"
        className="fixed bottom-5 right-5 z-[100] flex flex-col gap-2.5 max-w-sm w-full pointer-events-none px-4 sm:px-0"
      >
        {toasts.map((item) => {
          const style = VARIANT_STYLES[item.variant];
          const Icon = style.icon;
          return (
            <div
              key={item.id}
              role="status"
              data-toast-variant={item.variant}
              className={`pointer-events-auto flex items-start gap-3 rounded-xl border p-3.5 shadow-lg shadow-slate-900/10 dark:shadow-black/40 backdrop-blur-md transition-all duration-200 ${style.container}`}
            >
              <div className={`mt-0.5 flex h-7 w-7 shrink-0 items-center justify-center rounded-lg ${style.iconWrap}`}>
                <Icon size={16} />
              </div>
              <div className="min-w-0 flex-1">
                {item.title ? (
                  <p className="text-xs font-semibold tracking-tight text-slate-900 dark:text-white mb-0.5">
                    {item.title}
                  </p>
                ) : null}
                <p className="text-sm font-medium leading-snug break-words">{item.message}</p>
              </div>
              <button
                type="button"
                onClick={() => dismiss(item.id)}
                aria-label="Close notification"
                className="shrink-0 rounded-md p-1 text-slate-400 hover:text-slate-600 dark:hover:text-slate-200 hover:bg-slate-100 dark:hover:bg-slate-800 transition-colors"
              >
                <X size={14} />
              </button>
            </div>
          );
        })}
      </div>
    </ToastContext.Provider>
  );
}

export function useToast(): ToastContextValue {
  const ctx = useContext(ToastContext);
  if (!ctx) {
    throw new Error("useToast must be used within a ToastProvider");
  }
  return ctx;
}
