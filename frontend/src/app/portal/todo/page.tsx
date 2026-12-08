"use client";

import React, { useEffect, useState, useCallback } from "react";
import { AppShell } from "@/components/AppShell";
import { useAuth } from "@/context/AuthContext";
import { apiFetch, DEFAULT_PAGE_SIZE, type PaginationMeta } from "@/lib/api";
import { Badge, Modal, Pagination, ExportExcelButton } from "@/components/UI";
import { Plus, Edit2, Trash2 } from "lucide-react";

interface TodoItem {
  id: number;
  todo: string;
  due_date: string;
  done: number;
  days_count: number;
  days_status: string;
}

export default function TodoPage() {
  const { isAdmin, hasPermission, tr } = useAuth();
  const canView = isAdmin || hasPermission("todo_view");
  const [todos, setTodos] = useState<TodoItem[]>([]);
  const [filter, setFilter] = useState("");
  const [search, setSearch] = useState("");
  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(DEFAULT_PAGE_SIZE);
  const [pagination, setPagination] = useState<PaginationMeta | null>(null);
  const [modalOpen, setModalOpen] = useState(false);
  const [editingId, setEditingId] = useState<number | null>(null);
  const [form, setForm] = useState({ todo: "", due_date: new Date().toISOString().slice(0, 10) });

  const buildFilterParams = useCallback(() => {
    const qs = new URLSearchParams();
    if (filter) qs.set("filter", filter);
    if (search) qs.set("search", search);
    return qs;
  }, [filter, search]);

  const load = useCallback(async () => {
    if (!canView) return;
    const qs = buildFilterParams();
    qs.set("page", String(page));
    qs.set("per_page", String(perPage));
    const res = await apiFetch<TodoItem[]>(`/api/todo?${qs.toString()}`);
    setTodos(res.data || []);
    setPagination(res.pagination || null);
  }, [canView, buildFilterParams, page, perPage]);

  useEffect(() => {
    load();
  }, [load]);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (editingId) {
      await apiFetch("/api/todo", { method: "PUT", body: JSON.stringify({ ...form, update_id: editingId }) });
    } else {
      await apiFetch("/api/todo", { method: "POST", body: JSON.stringify(form) });
    }
    setModalOpen(false);
    await load();
  };

  const toggle = async (item: TodoItem) => {
    await apiFetch("/api/todo/status", {
      method: "PATCH",
      body: JSON.stringify({ id: item.id, status: item.done === 1 ? 0 : 1 }),
    });
    await load();
  };

  const del = async (id: number) => {
    await apiFetch(`/api/todo/${id}`, { method: "DELETE" });
    await load();
  };

  return (
    <AppShell title="ToDo" permission="todo_view">
      <div className="max-w-3xl space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex flex-wrap items-center gap-2">
            <input
              className="input w-44"
              placeholder={tr("Search todos...")}
              value={search}
              onChange={(e) => { setSearch(e.target.value); setPage(1); }}
            />
            <div className="flex flex-wrap gap-1.5">
              {[
                { key: "", label: "All" },
                { key: "today", label: "Today" },
                { key: "upcoming", label: "Upcoming" },
                { key: "pending", label: "Pending" },
                { key: "overdue", label: "Overdue" },
                { key: "finished", label: "Finished" },
              ].map((f) => (
                <button
                  key={f.key || "all"}
                  onClick={() => { setFilter(f.key); setPage(1); }}
                  className={`px-3 py-1.5 rounded-lg text-xs font-medium capitalize border ${
                    filter === f.key ? "bg-primary text-white border-transparent" : "bg-white text-slate-600 border-slate-200"
                  }`}
                >
                  {tr(f.label)}
                </button>
              ))}
            </div>
          </div>
          <div className="flex items-center gap-2 shrink-0">
            <ExportExcelButton endpoint="/api/todo/export" params={buildFilterParams} />
            <button
              onClick={() => {
                setEditingId(null);
                setForm({ todo: "", due_date: new Date().toISOString().slice(0, 10) });
                setModalOpen(true);
              }}
              className="btn-primary"
            >
              <Plus className="w-4 h-4" /> {tr("Add ToDo")}
            </button>
          </div>
        </div>

        <div className="card divide-y divide-slate-100">
          {todos.map((item) => (
            <div key={item.id} className="p-4 flex items-center justify-between gap-4">
              <label className="flex items-start gap-3 cursor-pointer flex-1">
                <input
                  type="checkbox"
                  checked={item.done === 1}
                  onChange={() => toggle(item)}
                  className="mt-1 rounded"
                />
                <div>
                  <div className={`text-sm font-medium ${item.done === 1 ? "line-through text-slate-400" : "text-slate-900"}`}>
                    {item.todo}
                  </div>
                  <div className="text-xs text-slate-400 flex items-center gap-2 mt-0.5">
                    <span>{tr("Due")}: {item.due_date}</span>
                    {item.done === 0 && item.days_status && (
                      <Badge variant={item.days_status === "Overdue" ? "danger" : "info"}>
                        {item.days_count}{tr("d")} {tr(item.days_status)}
                      </Badge>
                    )}
                  </div>
                </div>
              </label>
              <div className="flex items-center gap-2">
                <button
                  onClick={() => {
                    setEditingId(item.id);
                    setForm({ todo: item.todo, due_date: item.due_date });
                    setModalOpen(true);
                  }}
                  className="text-sky-600"
                >
                  <Edit2 className="w-4 h-4" />
                </button>
                <button onClick={() => del(item.id)} className="text-rose-600">
                  <Trash2 className="w-4 h-4" />
                </button>
              </div>
            </div>
          ))}
          {todos.length === 0 && <div className="p-8 text-center text-sm text-slate-400">{tr("No todos found.")}</div>}
        </div>

        <Pagination
          page={page}
          perPage={perPage}
          pagination={pagination}
          onPageChange={setPage}
          onPerPageChange={(next) => { setPerPage(next); setPage(1); }}
          tr={tr}
        />
      </div>

      <Modal open={modalOpen} onClose={() => setModalOpen(false)} title={editingId ? tr("Edit ToDo") : tr("Add ToDo")}>
        <form onSubmit={submit} className="space-y-4">
          <div>
            <label className="label">{tr("Task")}</label>
            <input className="input" required value={form.todo} onChange={(e) => setForm({ ...form, todo: e.target.value })} />
          </div>
          <div>
            <label className="label">{tr("Due Date")}</label>
            <input type="date" className="input" required value={form.due_date} onChange={(e) => setForm({ ...form, due_date: e.target.value })} />
          </div>
          <div className="flex justify-end gap-2">
            <button type="button" onClick={() => setModalOpen(false)} className="btn-secondary">{tr("Cancel")}</button>
            <button type="submit" className="btn-primary">{editingId ? tr("Update") : tr("Add")}</button>
          </div>
        </form>
      </Modal>
    </AppShell>
  );
}
