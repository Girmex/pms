"use client";

import React, { useEffect, useState, useCallback } from "react";
import { useParams } from "next/navigation";
import Link from "next/link";
import { AppShell } from "@/components/AppShell";
import { useAuth } from "@/context/AuthContext";
import { useToast } from "@/context/ToastContext";
import { apiFetch, formatCurrency, formatDateTimeStr } from "@/lib/api";
import { Badge } from "@/components/UI";
import { ArrowLeft, Send, Trash2, Upload, Download } from "lucide-react";

interface ProjectDetail {
  id: number;
  title: string;
  description: string;
  starting_date: string;
  ending_date: string;
  status_title: string;
  status_class: string;
  budget: number;
  client_name: string;
  total_tasks: number;
  completed_tasks: number;
  days_left: number;
  days_status: string;
  users: { id: number; full_name: string; short_name: string }[];
}

interface CommentItem {
  id: number;
  message: string;
  full_name: string;
  short_name: string;
  created: string;
  can_delete: boolean;
}

interface FileItem {
  id: number;
  file_name: string;
  file_type: string;
  file_size: string;
  uploader: string;
  created: string;
}

interface ProjectCostSummary {
  project_id: number;
  project_title: string;
  contract_budget: number;
  quoted_value: number;
  estimated_cost: number;
  approved_expenses: number;
  pending_expenses: number;
  invoiced_total: number;
  collected_amount: number;
  estimated_profit: number;
  actual_profit: number;
}

export default function ProjectDetailPage() {
  const params = useParams();
  const id = Number(params.id);
  const { isAdmin, isClient, hasPermission, general, tr } = useAuth();
  const canViewProject = isAdmin || hasPermission("project_view");
  const canViewTasks = isAdmin || hasPermission("task_view");
  const canViewGantt = isAdmin || hasPermission("gantt_view");
  const canViewCalendar = isAdmin || hasPermission("calendar_view");
  const canEditProject = isAdmin || hasPermission("project_edit");
  const canViewCosting = !isClient && (isAdmin || hasPermission("project_budget"));
  const toast = useToast();

  const [project, setProject] = useState<ProjectDetail | null>(null);
  const [costing, setCosting] = useState<ProjectCostSummary | null>(null);
  const [comments, setComments] = useState<CommentItem[]>([]);
  const [files, setFiles] = useState<FileItem[]>([]);
  const [tasks, setTasks] = useState<{ id: number; title: string; status_title: string; status_class: string; due_date: string }[]>([]);
  const [loading, setLoading] = useState(true);
  const [loadErr, setLoadErr] = useState("");
  const [msg, setMsg] = useState("");
  const [uploadFile, setUploadFile] = useState<File | null>(null);

  const load = useCallback(async () => {
    if (!id || !canViewProject) return;
    setLoading(true);
    setLoadErr("");
    try {
      const [pRes, cRes, fRes, tRes, costRes] = await Promise.all([
        apiFetch<ProjectDetail>(`/api/projects/${id}`),
        apiFetch<CommentItem[]>(`/api/projects/${id}/comments`),
        apiFetch<FileItem[]>(`/api/projects/${id}/files`),
        canViewTasks
          ? apiFetch<typeof tasks>(`/api/tasks?project_id=${id}&all=1`).catch(() => ({ data: [] }))
          : Promise.resolve({ data: [] }),
        canViewCosting
          ? apiFetch<ProjectCostSummary>(`/api/projects/${id}/costing`).catch(() => ({ data: null }))
          : Promise.resolve({ data: null }),
      ]);
      setProject(pRes.data || null);
      setComments(cRes.data || []);
      setFiles(fRes.data || []);
      setTasks(tRes.data || []);
      setCosting(costRes.data || null);
    } catch (err) {
      setLoadErr(err instanceof Error ? err.message : tr("Failed to load project"));
      setProject(null);
    } finally {
      setLoading(false);
    }
  }, [id, canViewProject, canViewTasks, canViewCosting, tr]);

  useEffect(() => {
    load();
  }, [load]);

  const postComment = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!msg.trim()) return;
    try {
      await apiFetch(`/api/projects/${id}/comments`, {
        method: "POST",
        body: JSON.stringify({ project_id: id, message: msg }),
      });
      setMsg("");
      toast.success(tr("Comment posted."));
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : tr("Failed to post comment"));
    }
  };

  const deleteComment = async (cid: number) => {
    try {
      await apiFetch(`/api/comments/${cid}`, { method: "DELETE" });
      toast.success(tr("Comment deleted."));
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : tr("Failed to delete comment"));
    }
  };

  const handleUpload = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!uploadFile) return;
    try {
      const fd = new FormData();
      fd.append("file", uploadFile);
      await apiFetch(`/api/projects/${id}/files`, { method: "POST", body: fd });
      setUploadFile(null);
      toast.success(tr("File uploaded."));
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : tr("File upload failed"));
    }
  };

  const deleteFile = async (fid: number) => {
    try {
      await apiFetch(`/api/projects/files/${fid}`, { method: "DELETE" });
      toast.success(tr("File deleted."));
      await load();
    } catch (err) {
      toast.error(err instanceof Error ? err.message : tr("Failed to delete file"));
    }
  };

  const sym = general.currency_symbol || "Br ";

  return (
    <AppShell title={project ? project.title : "Project Detail"} permission="project_view">
      <div className="space-y-6">
        <div className="flex items-center justify-between">
          <Link href="/portal/projects" className="btn-secondary text-xs">
            <ArrowLeft className="w-4 h-4" /> {tr("Back to Projects")}
          </Link>
          <div className="flex gap-2">
            {canViewTasks && <Link href={`/portal/tasks?project_id=${id}`} className="btn-secondary text-xs">{tr("Tasks")}</Link>}
            {canViewGantt && <Link href={`/portal/gantt?project_id=${id}`} className="btn-secondary text-xs">{tr("Gantt")}</Link>}
            {canViewCalendar && <Link href={`/portal/calendar?project_id=${id}`} className="btn-secondary text-xs">{tr("Calendar")}</Link>}
          </div>
        </div>

        {loadErr && <div className="card p-6 text-center text-sm text-rose-600 dark:text-rose-400">{loadErr}</div>}
        {loading && !project && !loadErr && (
          <div className="card p-8 flex justify-center">
            <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary" />
          </div>
        )}

        {project && (
          <div className="card p-6 space-y-4">
            <div className="flex flex-wrap items-start justify-between gap-4">
              <div>
                <div className="flex items-center gap-3">
                  <h2 className="text-xl font-bold text-slate-900 dark:text-slate-100">{project.title}</h2>
                  <Badge variant={project.status_class}>{tr(project.status_title)}</Badge>
                </div>
                <p className="text-sm text-slate-600 dark:text-slate-300 mt-2">{project.description || tr("No description provided.")}</p>
              </div>
              <div className="text-right text-xs text-slate-500 space-y-1">
                <div>{project.starting_date} → {project.ending_date}</div>
                <div className="font-semibold text-slate-800 dark:text-slate-200">{project.days_left} {tr("days")} {tr(project.days_status)}</div>
              </div>
            </div>

            <div className="grid grid-cols-2 sm:grid-cols-4 gap-4 pt-3 border-t border-slate-100 dark:border-slate-800 text-sm">
              <div>
                <div className="text-xs text-slate-400">{tr("Client")}</div>
                <div className="font-medium">{project.client_name || "-"}</div>
              </div>
              {(isAdmin || hasPermission("project_budget")) && (
                <div>
                  <div className="text-xs text-slate-400">{tr("Budget")}</div>
                  <div className="font-medium">{formatCurrency(project.budget, sym)}</div>
                </div>
              )}
              <div>
                <div className="text-xs text-slate-400">{tr("Tasks")}</div>
                <div className="font-medium">{project.completed_tasks} / {project.total_tasks} {tr("completed")}</div>
              </div>
              <div>
                <div className="text-xs text-slate-400">{tr("Team Members")}</div>
                <div className="flex flex-wrap gap-1 mt-1">
                  {project.users?.map((u) => (
                    <span key={u.id} className="px-2 py-0.5 rounded bg-slate-100 dark:bg-slate-800 text-xs">{u.full_name}</span>
                  ))}
                </div>
              </div>
            </div>
          </div>
        )}

        {canViewCosting && costing && (
          <div className="card p-6 space-y-3">
            <div className="flex items-center justify-between">
              <h3 className="text-sm font-semibold text-slate-800 dark:text-slate-100">
                {tr("Construction Costing Summary (Estimate vs Actual)")}
              </h3>
              <span className="text-xs text-slate-400">{tr("Internal Contractor View")}</span>
            </div>
            <div className="grid grid-cols-2 sm:grid-cols-4 gap-4 text-sm">
              <div className="p-3 rounded-lg bg-slate-50 dark:bg-slate-800/60">
                <div className="text-xs text-slate-400">{tr("Quoted Estimates")}</div>
                <div className="font-bold text-slate-900 dark:text-slate-100">{formatCurrency(costing.quoted_value, sym)}</div>
                <div className="text-[11px] text-slate-500 mt-0.5">{tr("Est. Cost")}: {formatCurrency(costing.estimated_cost, sym)}</div>
              </div>
              <div className="p-3 rounded-lg bg-slate-50 dark:bg-slate-800/60">
                <div className="text-xs text-slate-400">{tr("Invoiced / Collected")}</div>
                <div className="font-bold text-slate-900 dark:text-slate-100">{formatCurrency(costing.invoiced_total, sym)}</div>
                <div className="text-[11px] text-emerald-600 dark:text-emerald-400 mt-0.5">
                  {tr("Collected")}: {formatCurrency(costing.collected_amount, sym)}
                </div>
              </div>
              <div className="p-3 rounded-lg bg-slate-50 dark:bg-slate-800/60">
                <div className="text-xs text-slate-400">{tr("Approved Site Expenses")}</div>
                <div className="font-bold text-rose-600 dark:text-rose-400">{formatCurrency(costing.approved_expenses, sym)}</div>
                {costing.pending_expenses > 0 && (
                  <div className="text-[11px] text-amber-600 dark:text-amber-400 mt-0.5">
                    {tr("Pending")}: {formatCurrency(costing.pending_expenses, sym)}
                  </div>
                )}
              </div>
              <div className="p-3 rounded-lg bg-slate-50 dark:bg-slate-800/60">
                <div className="text-xs text-slate-400">{tr("Actual Profit (Collected - Approved)")}</div>
                <div className={`font-bold ${costing.actual_profit >= 0 ? "text-emerald-600 dark:text-emerald-400" : "text-rose-600 dark:text-rose-400"}`}>
                  {formatCurrency(costing.actual_profit, sym)}
                </div>
                <div className="text-[11px] text-slate-500 mt-0.5">
                  {tr("Est. Profit")}: {formatCurrency(costing.estimated_profit, sym)}
                </div>
              </div>
            </div>
          </div>
        )}

        <div className={`grid grid-cols-1 ${canViewTasks ? "lg:grid-cols-2" : ""} gap-6`}>
          {/* Project Tasks */}
          {canViewTasks && (
            <div className="card p-5 space-y-3">
              <h3 className="text-sm font-semibold text-slate-800 dark:text-slate-100">{tr("Project Tasks")} ({tasks.length})</h3>
              <div className="divide-y divide-slate-100 dark:divide-slate-800 max-h-72 overflow-y-auto">
                {tasks.length === 0 ? (
                  <div className="py-6 text-center text-xs text-slate-400">{tr("No tasks yet.")}</div>
                ) : (
                  tasks.map((tk) => (
                    <div key={tk.id} className="py-2.5 flex items-center justify-between text-sm">
                      <div>
                        <div className="font-medium text-slate-800 dark:text-slate-100">{tk.title}</div>
                        <div className="text-xs text-slate-400">{tr("Due")}: {tk.due_date}</div>
                      </div>
                      <Badge variant={tk.status_class}>{tr(tk.status_title)}</Badge>
                    </div>
                  ))
                )}
              </div>
            </div>
          )}

          {/* Project Files */}
          <div className="card p-5 space-y-4">
            <h3 className="text-sm font-semibold text-slate-800 dark:text-slate-100">{tr("Files & Attachments")}</h3>
            <form onSubmit={handleUpload} className="flex gap-2">
              <input type="file" className="input" onChange={(e) => setUploadFile(e.target.files?.[0] || null)} />
              <button type="submit" className="btn-primary shrink-0">
                <Upload className="w-4 h-4" /> {tr("Upload")}
              </button>
            </form>
            <div className="divide-y divide-slate-100 dark:divide-slate-800 max-h-60 overflow-y-auto">
              {files.length === 0 ? (
                <div className="py-4 text-center text-xs text-slate-400">{tr("No files uploaded.")}</div>
              ) : (
                files.map((f) => (
                  <div key={f.id} className="py-2 flex items-center justify-between text-xs">
                    <div className="truncate pr-2">
                      <div className="font-medium text-slate-800 dark:text-slate-100 truncate">{f.file_name}</div>
                      <div className="text-slate-400">{f.uploader} · {f.file_size} bytes</div>
                    </div>
                    <div className="flex items-center gap-2 shrink-0">
                      <a href={`/uploads/projects/${f.file_name}`} target="_blank" rel="noreferrer" className="text-primary hover:underline">
                        <Download className="w-4 h-4" />
                      </a>
                      {canEditProject && (
                        <button onClick={() => deleteFile(f.id)} className="text-rose-600">
                          <Trash2 className="w-4 h-4" />
                        </button>
                      )}
                    </div>
                  </div>
                ))
              )}
            </div>
          </div>
        </div>

        {/* Comments */}
        <div className="card p-5 space-y-4">
          <h3 className="text-sm font-semibold text-slate-800 dark:text-slate-100">{tr("Project Discussion")}</h3>
          <form onSubmit={postComment} className="flex gap-2">
            <input
              className="input"
              placeholder={tr("Write a comment...")}
              value={msg}
              onChange={(e) => setMsg(e.target.value)}
            />
            <button type="submit" className="btn-primary shrink-0">
              <Send className="w-4 h-4" /> {tr("Post")}
            </button>
          </form>
          <div className="space-y-3">
            {comments.map((c) => (
              <div key={c.id} className="p-3 rounded-lg bg-slate-50 dark:bg-slate-800/60 flex items-start justify-between gap-3">
                <div className="flex items-start gap-3">
                  <span className="w-8 h-8 rounded-full bg-slate-700 text-white text-xs font-bold flex items-center justify-center shrink-0">
                    {c.short_name}
                  </span>
                  <div>
                    <div className="text-xs font-semibold text-slate-800 dark:text-slate-100">
                      {c.full_name} <span className="font-normal text-slate-400 ml-2">{formatDateTimeStr(c.created)}</span>
                    </div>
                    <p className="text-sm text-slate-700 dark:text-slate-300 mt-0.5">{c.message}</p>
                  </div>
                </div>
                {c.can_delete && (
                  <button onClick={() => deleteComment(c.id)} className="text-slate-400 hover:text-rose-600">
                    <Trash2 className="w-4 h-4" />
                  </button>
                )}
              </div>
            ))}
          </div>
        </div>
      </div>
    </AppShell>
  );
}
