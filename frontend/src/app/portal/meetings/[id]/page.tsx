"use client";

import React, { useEffect, useState, useCallback } from "react";
import { useParams, useRouter } from "next/navigation";
import Link from "next/link";
import { AppShell } from "@/components/AppShell";
import { useAuth } from "@/context/AuthContext";
import { useToast } from "@/context/ToastContext";
import { apiFetch } from "@/lib/api";
import { ArrowLeft, PhoneOff } from "lucide-react";

interface MeetingRoom {
  id: number;
  title: string;
  status: number;
  room_name: string;
  can_start: boolean;
}

export default function MeetingRoomPage() {
  const params = useParams();
  const router = useRouter();
  const { isAdmin, hasPermission, tr } = useAuth();
  const toast = useToast();
  const canView = isAdmin || hasPermission("meetings_view");
  const id = Number(params.id);
  const [meeting, setMeeting] = useState<MeetingRoom | null>(null);
  const [loading, setLoading] = useState(true);
  const [loadErr, setLoadErr] = useState("");

  const load = useCallback(async () => {
    if (!id || !canView) return;
    setLoading(true);
    setLoadErr("");
    try {
      const res = await apiFetch<MeetingRoom>(`/api/meetings/${id}`);
      setMeeting(res.data || null);
    } catch (err) {
      setLoadErr(err instanceof Error ? err.message : tr("Failed to load meeting"));
      setMeeting(null);
    } finally {
      setLoading(false);
    }
  }, [id, canView, tr]);

  useEffect(() => {
    load();
  }, [load]);

  const end = async () => {
    try {
      await apiFetch(`/api/meetings/${id}/end`, { method: "POST" });
      toast.success(tr("Meeting ended."));
      router.push("/portal/meetings");
    } catch (err) {
      toast.error(err instanceof Error ? err.message : tr("Failed to end meeting"));
    }
  };

  return (
    <AppShell title={meeting?.title || "Meeting Room"} permission="meetings_view">
      <div className="space-y-4">
        <div className="flex items-center justify-between">
          <Link href="/portal/meetings" className="btn-secondary text-xs">
            <ArrowLeft className="w-4 h-4" /> {tr("Back to Meetings")}
          </Link>
          {meeting?.can_start && meeting.status === 1 && (
            <button onClick={end} className="btn-danger text-xs">
              <PhoneOff className="w-4 h-4" /> {tr("End Meeting")}
            </button>
          )}
        </div>

        {loadErr && <div className="card p-6 text-center text-sm text-rose-600 dark:text-rose-400">{loadErr}</div>}
        {loading && !meeting && !loadErr && (
          <div className="card p-8 flex justify-center">
            <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary" />
          </div>
        )}

        {meeting && meeting.status !== 1 && !meeting.can_start ? (
          <div className="card p-10 text-center space-y-2">
            <h2 className="text-lg font-semibold text-slate-900 dark:text-slate-100">{tr("Meeting has not started yet")}</h2>
            <p className="text-sm text-slate-500 dark:text-slate-400">{tr("Please wait for the host or administrator to start this meeting.")}</p>
          </div>
        ) : meeting ? (
          <div className="card overflow-hidden">
            <iframe
              src={`https://meet.jit.si/${encodeURIComponent(meeting.room_name)}`}
              allow="camera; microphone; fullscreen; display-capture; autoplay"
              className="w-full h-[75vh] border-0"
              title={meeting.title}
            />
          </div>
        ) : null}
      </div>
    </AppShell>
  );
}
