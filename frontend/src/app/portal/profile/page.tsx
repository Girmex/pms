"use client";

import React, { useEffect, useState } from "react";
import { AppShell } from "@/components/AppShell";
import { useAuth } from "@/context/AuthContext";
import { useToast } from "@/context/ToastContext";
import { apiFetch } from "@/lib/api";

export default function ProfilePage() {
  const { user, refresh, tr } = useAuth();
  const toast = useToast();
  const [firstName, setFirstName] = useState("");
  const [lastName, setLastName] = useState("");
  const [phone, setPhone] = useState("");
  const [company, setCompany] = useState("");
  const [password, setPassword] = useState("");
  const [passwordConfirm, setPasswordConfirm] = useState("");
  const [profileFile, setProfileFile] = useState<File | null>(null);
  const [stats, setStats] = useState({ projects_count: 0, tasks_count: 0 });

  useEffect(() => {
    if (user) {
      setFirstName(user.first_name || "");
      setLastName(user.last_name || "");
      setPhone(user.phone || "");
      setCompany(user.company || "");
    }
    apiFetch<{ projects_count: number; tasks_count: number }>("/api/users/profile")
      .then((res) => setStats(res.data))
      .catch(() => {});
  }, [user]);

  const handleSave = async (e: React.FormEvent) => {
    e.preventDefault();
    try {
      const fd = new FormData();
      fd.append("update_id", String(user?.id || 0));
      fd.append("first_name", firstName);
      fd.append("last_name", lastName);
      fd.append("phone", phone);
      fd.append("company", company);
      fd.append("old_profile_pic", user?.profile || "");
      if (password) {
        fd.append("password", password);
        fd.append("password_confirm", passwordConfirm);
      }
      if (profileFile) {
        fd.append("profile", profileFile);
      }
      await apiFetch("/api/auth/edit-user", { method: "POST", body: fd });
      setPassword("");
      setPasswordConfirm("");
      setProfileFile(null);
      await refresh();
      toast.success(tr("Profile updated successfully."));
    } catch (e: unknown) {
      toast.error(e instanceof Error ? e.message : tr("Failed to update profile"));
    }
  };

  return (
    <AppShell title="Profile">
      <div className="max-w-3xl space-y-6">
        <div className="card p-6 flex flex-col sm:flex-row items-center justify-between gap-4">
          <div className="flex items-center gap-4">
            {user?.profile ? (
              <img
                src={`/uploads/profiles/${user.profile}`}
                alt={user.first_name}
                className="w-16 h-16 rounded-full object-cover"
              />
            ) : (
              <div
                className="w-16 h-16 rounded-full flex items-center justify-center text-white text-xl font-bold"
                style={{ backgroundColor: "var(--theme-color)" }}
              >
                {(user?.first_name?.[0] || "U").toUpperCase()}
                {(user?.last_name?.[0] || "").toUpperCase()}
              </div>
            )}
            <div>
              <h2 className="text-lg font-bold text-slate-900">
                {user?.first_name} {user?.last_name}
              </h2>
              <p className="text-sm text-slate-500">{user?.email} · {tr(user?.role || "")}</p>
            </div>
          </div>
          <div className="flex gap-6 text-center">
            <div>
              <div className="text-xl font-bold text-slate-900">{stats.projects_count}</div>
              <div className="text-xs text-slate-500">{tr("Projects")}</div>
            </div>
            <div>
              <div className="text-xl font-bold text-slate-900">{stats.tasks_count}</div>
              <div className="text-xs text-slate-500">{tr("Tasks")}</div>
            </div>
          </div>
        </div>

        <form onSubmit={handleSave} className="card p-6 space-y-4">
          <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label className="label">{tr("First Name")}</label>
              <input className="input" required value={firstName} onChange={(e) => setFirstName(e.target.value)} />
            </div>
            <div>
              <label className="label">{tr("Last Name")}</label>
              <input className="input" required value={lastName} onChange={(e) => setLastName(e.target.value)} />
            </div>
            <div>
              <label className="label">{tr("Phone")}</label>
              <input className="input" value={phone} onChange={(e) => setPhone(e.target.value)} />
            </div>
            <div>
              <label className="label">{tr("Company")}</label>
              <input className="input" value={company} onChange={(e) => setCompany(e.target.value)} />
            </div>
            <div>
              <label className="label">{tr("New Password (leave blank to keep)")}</label>
              <input type="password" minLength={8} className="input" value={password} onChange={(e) => setPassword(e.target.value)} />
            </div>
            <div>
              <label className="label">{tr("Confirm Password")}</label>
              <input type="password" minLength={8} className="input" value={passwordConfirm} onChange={(e) => setPasswordConfirm(e.target.value)} />
            </div>
          </div>

          <div>
            <label className="label">{tr("Profile Photo")}</label>
            <input type="file" accept="image/*" className="input" onChange={(e) => setProfileFile(e.target.files?.[0] || null)} />
          </div>

          <div className="flex justify-end">
            <button type="submit" className="btn-primary">{tr("Save Profile")}</button>
          </div>
        </form>
      </div>
    </AppShell>
  );
}
