"use client";

import { useState } from "react";
import Link from "next/link";
import useSWR from "swr";
import { Activity } from "lucide-react";
import { EmptyState } from "@/components/ui/EmptyState";
import { formatDate } from "@/lib/utils";
import { listSignals } from "@/lib/api";
import { useVisiblePoll } from "@/lib/live";

const FILTERS = [
  { id: "", label: "All" },
  { id: "voice_liveness,voice_clone_risk", label: "Voice" },
  { id: "face_frame", label: "Face frame" },
  { id: "mouse_activity,typing_pattern,suspicious_activity", label: "Bot" },
  { id: "custom,suspicious_activity", label: "Agent" },
];

export default function SignalsPage() {
  const [type, setType] = useState("");
  const refresh = useVisiblePoll(4000);
  const { data, isLoading, error } = useSWR(["signals", type], () => listSignals(type || undefined), {
    refreshInterval: refresh,
  });

  return (
    <div className="space-y-5 max-w-5xl">
      <div>
        <h1 className="text-xl font-semibold text-foreground">Signals</h1>
        <p className="text-sm text-muted mt-0.5">
          Trust events for this organization. HTTP request logs stay on HTTP logs. Audit stays on Audit logs.
          Raw audio and images are not stored here.
        </p>
      </div>
      <div className="flex flex-wrap gap-2">
        {FILTERS.map((f) => (
          <button
            key={f.label}
            type="button"
            onClick={() => setType(f.id)}
            className={`text-xs px-3 py-1.5 rounded-md border ${
              type === f.id ? "border-foreground text-foreground" : "border-border text-muted"
            }`}
          >
            {f.label}
          </button>
        ))}
      </div>
      {error && (
        <p className="text-sm text-red-400">{error instanceof Error ? error.message : "Failed to load signals"}</p>
      )}
      {isLoading && !data ? (
        <div className="card h-40 animate-pulse" />
      ) : (data?.events ?? []).length === 0 ? (
        <div className="card">
          <EmptyState
            icon={Activity}
            title="No signals yet"
            description="Run a scene or send events from the SDK. This list refreshes while the tab is visible."
          />
        </div>
      ) : (
        <div className="card overflow-x-auto">
          <table className="w-full text-sm">
            <thead>
              <tr className="text-left text-xs text-muted border-b border-border">
                <th className="p-3 font-medium">When</th>
                <th className="p-3 font-medium">Session</th>
                <th className="p-3 font-medium">Type</th>
                <th className="p-3 font-medium">Summary</th>
              </tr>
            </thead>
            <tbody>
              {(data?.events ?? []).map((ev) => (
                <tr key={ev.id} className="border-b border-border/60">
                  <td className="p-3 text-xs text-muted whitespace-nowrap">{formatDate(ev.timestamp)}</td>
                  <td className="p-3">
                    <Link href={`/sessions/${ev.session_id}`} className="font-mono text-xs underline">
                      {ev.session_id}
                    </Link>
                  </td>
                  <td className="p-3 font-mono text-xs">{ev.type}</td>
                  <td className="p-3 text-xs text-muted">{ev.summary}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
    </div>
  );
}
