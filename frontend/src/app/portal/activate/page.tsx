"use client";

import React, { Suspense, useEffect, useState } from "react";
import { useSearchParams } from "next/navigation";
import { apiFetch } from "@/lib/api";
import Link from "next/link";
import { useAuth } from "@/context/AuthContext";

function ActivateBody() {
  const { tr } = useAuth();
  const params = useSearchParams();
  const id = params.get("id") || "0";
  const code = params.get("code") || "";
  const [msg, setMsg] = useState("Activating your account...");
  const [isErr, setIsErr] = useState(false);

  useEffect(() => {
    if (!code) {
      setIsErr(true);
      setMsg("Missing activation code.");
      return;
    }
    apiFetch(`/api/auth/activate/${id}?code=${encodeURIComponent(code)}`)
      .then((res) => setMsg(res.message || "Account activated!"))
      .catch((e) => {
        setIsErr(true);
        setMsg(e.message || "Activation failed.");
      });
  }, [id, code]);

  return (
    <div className="min-h-screen flex items-center justify-center bg-slate-100 p-4">
      <div className="max-w-md w-full card p-8 text-center space-y-4">
        <h1 className="text-xl font-bold text-slate-900">{tr("Account Activation")}</h1>
        <p className={`text-sm ${isErr ? "text-rose-600" : "text-emerald-600"}`}>{msg}</p>
        <Link href="/portal/login" className="btn-primary inline-flex">
          {tr("Go to Login")}
        </Link>
      </div>
    </div>
  );
}

export default function ActivatePage() {
  return (
    <Suspense fallback={<div className="p-8 text-center">Loading...</div>}>
      <ActivateBody />
    </Suspense>
  );
}
