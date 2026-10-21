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
          Trust events posted by your applications. Audio and images are not stored.
        </p>
      </div>
      <div className="flex flex-wrap gap-1.5">
        {FILTERS.map((f) => (
          <button
            key={f.label}
            type="button"
            onClick={() => setType(f.id)}
            className={`chip ${type === f.id ? "chip-on" : ""}`}
          >
            {f.label}
          </button>
        ))}
      </div>
      {error && (
        <p className="text-sm text-red-400">{error instanceof Error ? error.message : "Failed to load signals"}</p>
      )}
      {isLoading && !data ? (
        <div className="card overflow-hidden">
          <table className="data-table">
            <thead>
              <tr>
                <th>When</th>
                <th>Session</th>
                <th>Type</th>
                <th>Summary</th>
              </tr>
            </thead>
            <tbody>
              {Array.from({ length: 6 }).map((_, i) => (
                <tr key={i}>
                  {Array.from({ length: 4 }).map((_, j) => (
                    <td key={j}><div className="h-3 w-24 animate-pulse rounded bg-surface-2" /></td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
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
          <table className="data-table">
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
                    <Link href={`/sessions/${ev.session_id}`} className="block max-w-[180px] truncate font-mono text-xs underline" title={ev.session_id}>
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
