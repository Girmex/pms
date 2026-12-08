"use client";

import React from "react";
import Link from "next/link";
import { useAuth } from "@/context/AuthContext";

export default function NotFound() {
  const { tr } = useAuth();
  return (
    <div className="min-h-screen flex items-center justify-center bg-slate-100 dark:bg-slate-950 p-4">
      <div className="card p-8 max-w-md w-full text-center space-y-4">
        <h1 className="text-5xl font-bold text-primary">404</h1>
        <h2 className="text-lg font-semibold text-slate-900 dark:text-white">{tr("Page Not Found")}</h2>
        <p className="text-sm text-slate-500">
          {tr("The page you are looking for could not be found.")}
        </p>
        <div className="flex flex-wrap justify-center gap-2">
          <Link href="/" className="btn-primary inline-flex">
            {tr("Back to Website")}
          </Link>
          <Link href="/portal" className="btn-secondary inline-flex">
            {tr("Open Portal")}
          </Link>
        </div>
      </div>
    </div>
  );
}
