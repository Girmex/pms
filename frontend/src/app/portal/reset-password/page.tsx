"use client";

import React, { Suspense, useState } from "react";
import { useSearchParams, useRouter } from "next/navigation";
import { apiFetch } from "@/lib/api";
import Link from "next/link";
import { useAuth } from "@/context/AuthContext";
import { useToast } from "@/context/ToastContext";

function ResetForm() {
  const { tr } = useAuth();
  const toast = useToast();
  const params = useSearchParams();
  const router = useRouter();
  const code = params.get("code") || "";
  const [newPwd, setNewPwd] = useState("");
  const [confirmPwd, setConfirmPwd] = useState("");

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      await apiFetch("/api/auth/reset-password", {
        method: "POST",
        body: JSON.stringify({ code, new: newPwd, new_confirm: confirmPwd }),
      });
      toast.success(tr("Password reset successfully! Redirecting to login..."));
      setTimeout(() => router.replace("/portal/login"), 1500);
    } catch (e: unknown) {
      toast.error(e instanceof Error ? e.message : tr("Reset failed"));
    }
  };

  return (
    <div className="min-h-screen flex items-center justify-center bg-slate-100 dark:bg-slate-950 p-4">
      <div className="w-full max-w-md card p-8 space-y-5">
        <h1 className="text-xl font-bold text-slate-900 dark:text-white">{tr("Reset Password")}</h1>
        <form onSubmit={submit} className="space-y-4">
          <div>
            <label className="label">{tr("New Password (min 8 chars)")}</label>
            <input
              type="password"
              required
              minLength={8}
              className="input"
              value={newPwd}
              onChange={(e) => setNewPwd(e.target.value)}
            />
          </div>
          <div>
            <label className="label">{tr("Confirm New Password")}</label>
            <input
              type="password"
              required
              minLength={8}
              className="input"
              value={confirmPwd}
              onChange={(e) => setConfirmPwd(e.target.value)}
            />
          </div>
          <button type="submit" className="btn-primary w-full">
            {tr("Reset Password")}
          </button>
        </form>
        <div className="text-center text-sm">
          <Link href="/portal/login" className="text-primary hover:underline">
            {tr("Back to Login")}
          </Link>
        </div>
      </div>
    </div>
  );
}

export default function ResetPasswordPage() {
  return (
    <Suspense fallback={<div className="p-8 text-center">Loading...</div>}>
      <ResetForm />
    </Suspense>
  );
}
