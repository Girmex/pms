"use client";

import React, { useEffect, useState, useCallback } from "react";
import { AppShell } from "@/components/AppShell";
import { useAuth } from "@/context/AuthContext";
import { apiFetch, DEFAULT_PAGE_SIZE, formatDateTimeStr, type PaginationMeta } from "@/lib/api";
import { Modal, Pagination } from "@/components/UI";
import { Plus, Edit2, Trash2 } from "lucide-react";

interface Note {
  id: number;
  description: string;
  created: string;
}

export default function NotesPage() {
  const { isAdmin, hasPermission, tr } = useAuth();
  const canView = isAdmin || hasPermission("notes_view");
  const [notes, setNotes] = useState<Note[]>([]);
  const [search, setSearch] = useState("");
  const [page, setPage] = useState(1);
  const [perPage, setPerPage] = useState(DEFAULT_PAGE_SIZE);
  const [pagination, setPagination] = useState<PaginationMeta | null>(null);
  const [modalOpen, setModalOpen] = useState(false);
  const [editingId, setEditingId] = useState<number | null>(null);
  const [description, setDescription] = useState("");

  const load = useCallback(async () => {
    if (!canView) return;
    const qs = new URLSearchParams();
    if (search) qs.set("search", search);
    qs.set("page", String(page));
    qs.set("per_page", String(perPage));
    const res = await apiFetch<Note[]>(`/api/notes?${qs.toString()}`);
    setNotes(res.data || []);
    setPagination(res.pagination || null);
  }, [canView, search, page, perPage]);

  useEffect(() => {
    load();
  }, [load]);

  const submit = async (e: React.FormEvent) => {
    e.preventDefault();
    if (editingId) {
      await apiFetch("/api/notes", { method: "PUT", body: JSON.stringify({ update_id: editingId, description }) });
    } else {
      await apiFetch("/api/notes", { method: "POST", body: JSON.stringify({ description }) });
    }
    setModalOpen(false);
    await load();
  };

  const del = async (id: number) => {
    if (!confirm(tr("Delete this note?"))) return;
    await apiFetch(`/api/notes/${id}`, { method: "DELETE" });
    await load();
  };

  return (
    <AppShell title="Notes" permission="notes_view">
      <div className="space-y-4">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <input
            className="input w-56"
            placeholder={tr("Search notes...")}
            value={search}
            onChange={(e) => { setSearch(e.target.value); setPage(1); }}
          />
          <button
            onClick={() => {
              setEditingId(null);
              setDescription("");
              setModalOpen(true);
            }}
            className="btn-primary"
          >
            <Plus className="w-4 h-4" /> {tr("Add Note")}
          </button>
        </div>

        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
          {notes.map((n) => (
            <div key={n.id} className="card p-5 flex flex-col justify-between space-y-4 bg-amber-50/40">
              <p className="text-sm text-slate-800 whitespace-pre-wrap">{n.description}</p>
              <div className="flex items-center justify-between pt-3 border-t border-slate-200/70 text-xs text-slate-400">
                <span>{formatDateTimeStr(n.created)}</span>
                <div className="flex gap-2">
                  <button
                    onClick={() => {
                      setEditingId(n.id);
                      setDescription(n.description);
                      setModalOpen(true);
                    }}
                    className="text-sky-600"
                  >
                    <Edit2 className="w-4 h-4" />
                  </button>
                  <button onClick={() => del(n.id)} className="text-rose-600">
                    <Trash2 className="w-4 h-4" />
                  </button>
                </div>
              </div>
            </div>
          ))}
        </div>
        {notes.length === 0 && <div className="card p-8 text-center text-sm text-slate-400">{tr("No notes yet.")}</div>}

        <Pagination
          page={page}
          perPage={perPage}
          pagination={pagination}
          onPageChange={setPage}
          onPerPageChange={(next) => { setPerPage(next); setPage(1); }}
          tr={tr}
        />
      </div>

      <Modal open={modalOpen} onClose={() => setModalOpen(false)} title={editingId ? tr("Edit Note") : tr("New Note")}>
        <form onSubmit={submit} className="space-y-4">
          <div>
            <label className="label">{tr("Note")}</label>
            <textarea className="input" rows={5} required value={description} onChange={(e) => setDescription(e.target.value)} />
          </div>
          <div className="flex justify-end gap-2">
            <button type="button" onClick={() => setModalOpen(false)} className="btn-secondary">{tr("Cancel")}</button>
            <button type="submit" className="btn-primary">{editingId ? tr("Update") : tr("Save")}</button>
          </div>
        </form>
      </Modal>
    </AppShell>
  );
}
