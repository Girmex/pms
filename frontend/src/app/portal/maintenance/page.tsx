"use client";

import React from "react";
import { useAuth } from "@/context/AuthContext";
import { Wrench } from "lucide-react";

export default function MaintenancePage() {
  const { logout, tr } = useAuth();
  return (
    <div className="min-h-screen flex items-center justify-center bg-slate-100 p-4">
      <div className="max-w-md w-full card p-8 text-center space-y-4">
        <div className="w-14 h-14 mx-auto rounded-full bg-amber-100 text-amber-600 flex items-center justify-center">
          <Wrench className="w-7 h-7" />
        </div>
        <h1 className="text-2xl font-bold text-slate-900">{tr("Under Maintenance")}</h1>
        <p className="text-sm text-slate-600">
          {tr("The system is currently undergoing scheduled maintenance. Please check back shortly.")}
        </p>
        <button onClick={logout} className="btn-secondary">
          {tr("Sign Out")}
        </button>
      </div>
    </div>
  );
}
