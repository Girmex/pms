"use client";

import React, { useEffect, useState, useCallback, useRef } from "react";
import { AppShell } from "@/components/AppShell";
import { useAuth } from "@/context/AuthContext";
import { apiFetch, formatDateTimeStr } from "@/lib/api";
import { Send, Trash2 } from "lucide-react";

interface ChatUser {
  id: number;
  full_name: string;
  short_name: string;
  role: string;
  unread_count: number;
}

interface ChatMsg {
  id: number;
  from_id: number;
  to_id: number;
  text: string;
  position: "left" | "right";
  created: string;
}

export default function ChatPage() {
  const { isAdmin, hasPermission, tr, subscribe, wsConnected } = useAuth();
  const canView = isAdmin || hasPermission("chat_view");
  const [users, setUsers] = useState<ChatUser[]>([]);
  const [selected, setSelected] = useState<ChatUser | null>(null);
  const [messages, setMessages] = useState<ChatMsg[]>([]);
  const [text, setText] = useState("");
  const bottomRef = useRef<HTMLDivElement>(null);

  const loadUsers = useCallback(async () => {
    if (!canView) return;
    const res = await apiFetch<ChatUser[]>("/api/chat/users");
    setUsers(res.data || []);
  }, [canView]);

  const loadMessages = useCallback(async (oppId: number) => {
    const res = await apiFetch<ChatMsg[]>(`/api/chat/messages?opposite_user_id=${oppId}`);
    setMessages(res.data || []);
    await apiFetch("/api/chat/mark-read", {
      method: "POST",
      body: JSON.stringify({ opposite_user_id: oppId }),
    }).catch(() => {});
  }, []);

  useEffect(() => {
    loadUsers();
  }, [loadUsers]);

  useEffect(() => {
    if (!selected) return;
    loadMessages(selected.id);
    const id = setInterval(() => loadMessages(selected.id), wsConnected ? 30000 : 5000);
    return () => clearInterval(id);
  }, [selected, loadMessages, wsConnected]);

  useEffect(() => {
    const refreshFromWs = (payload: unknown) => {
      loadUsers();
      if (!selected) return;
      const p = (payload || {}) as { from_id?: number; to_id?: number; peer_id?: number; reader_id?: number; actor_id?: number };
      if (
        p.from_id === selected.id ||
        p.to_id === selected.id ||
        p.peer_id === selected.id ||
        p.reader_id === selected.id ||
        p.actor_id === selected.id
      ) {
        loadMessages(selected.id);
      }
    };
    const u1 = subscribe("chat:message", refreshFromWs);
    const u2 = subscribe("chat:read", refreshFromWs);
    const u3 = subscribe("chat:deleted", refreshFromWs);
    return () => {
      u1();
      u2();
      u3();
    };
  }, [subscribe, selected, loadUsers, loadMessages]);

  useEffect(() => {
    bottomRef.current?.scrollIntoView({ behavior: "smooth" });
  }, [messages.length]);

  const send = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!selected || !text.trim()) return;
    await apiFetch("/api/chat/messages", {
      method: "POST",
      body: JSON.stringify({ to_id: selected.id, message: text }),
    });
    setText("");
    await loadMessages(selected.id);
  };

  const clearChat = async () => {
    if (!selected || !confirm(tr("Clear all messages with this user?"))) return;
    await apiFetch("/api/chat/delete", {
      method: "POST",
      body: JSON.stringify({ opposite_user_id: selected.id }),
    });
    await loadMessages(selected.id);
  };

  return (
    <AppShell title="Chat" permission="chat_view">
      <div className="card grid grid-cols-1 md:grid-cols-3 h-[75vh] overflow-hidden">
        {/* Users list */}
        <div className="border-r border-slate-200 dark:border-slate-800 overflow-y-auto divide-y divide-slate-100 dark:divide-slate-800">
          <div className="p-3 bg-slate-50 dark:bg-slate-800/60 text-xs font-bold uppercase text-slate-500 flex items-center justify-between">
            <span>{tr("Contacts")}</span>
            {wsConnected && (
              <span className="inline-flex items-center gap-1 text-[10px] font-semibold text-emerald-600 dark:text-emerald-400">
                <span className="w-1.5 h-1.5 rounded-full bg-emerald-500 animate-pulse" />
                {tr("Live")}
              </span>
            )}
          </div>
          {users.map((u) => (
            <button
              key={u.id}
              onClick={() => setSelected(u)}
              className={`w-full text-left p-3 flex items-center justify-between hover:bg-slate-50 ${
                selected?.id === u.id ? "theme-tint" : ""
              }`}
            >
              <div className="flex items-center gap-2.5 min-w-0">
                <span className="w-9 h-9 rounded-full bg-slate-700 text-white text-xs font-bold flex items-center justify-center shrink-0">
                  {u.short_name}
                </span>
                <div className="truncate">
                  <div className="text-sm font-medium text-slate-900 truncate">{u.full_name}</div>
                  <div className="text-[11px] text-slate-400">{tr(u.role)}</div>
                </div>
              </div>
              {u.unread_count > 0 && (
                <span className="px-2 py-0.5 rounded-full bg-primary text-white text-[10px] font-bold">
                  {u.unread_count}
                </span>
              )}
            </button>
          ))}
          {users.length === 0 && <div className="p-6 text-center text-xs text-slate-400">{tr("No contacts available")}</div>}
        </div>

        {/* Conversation */}
        <div className="md:col-span-2 flex flex-col h-full">
          {selected ? (
            <>
              <div className="px-4 py-3 border-b border-slate-200 dark:border-slate-800 flex items-center justify-between bg-white dark:bg-slate-900">
                <div>
                  <div className="font-semibold text-sm text-slate-900 dark:text-slate-100">{selected.full_name}</div>
                  <div className="text-xs text-slate-400">{tr(selected.role)}</div>
                </div>
                {(isAdmin || hasPermission("chat_delete")) && (
                  <button onClick={clearChat} className="text-rose-600 text-xs flex items-center gap-1 hover:underline">
                    <Trash2 className="w-4 h-4" /> {tr("Clear Chat")}
                  </button>
                )}
              </div>

              <div className="flex-1 overflow-y-auto p-4 space-y-3 bg-slate-50">
                {messages.map((m) => (
                  <div key={m.id} className={`flex ${m.position === "right" ? "justify-end" : "justify-start"}`}>
                    <div
                      className={`max-w-[75%] rounded-xl px-3.5 py-2 text-sm shadow-sm ${
                        m.position === "right" ? "text-white" : "bg-white text-slate-800 border border-slate-200"
                      }`}
                      style={m.position === "right" ? { backgroundColor: "var(--theme-color)" } : undefined}
                    >
                      <div>{m.text}</div>
                      <div className={`text-[10px] mt-1 ${m.position === "right" ? "text-white/80" : "text-slate-400"}`}>
                        {formatDateTimeStr(m.created)}
                      </div>
                    </div>
                  </div>
                ))}
                <div ref={bottomRef} />
              </div>

              <form onSubmit={send} className="p-3 border-t border-slate-200 bg-white flex gap-2">
                <input
                  className="input"
                  placeholder={tr("Type a message...")}
                  value={text}
                  onChange={(e) => setText(e.target.value)}
                />
                <button type="submit" className="btn-primary shrink-0">
                  <Send className="w-4 h-4" />
                </button>
              </form>
            </>
          ) : (
            <div className="flex-1 flex items-center justify-center text-sm text-slate-400">
              {tr("Select a contact to start chatting")}
            </div>
          )}
        </div>
      </div>
    </AppShell>
  );
}
