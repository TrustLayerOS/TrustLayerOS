"use client";

import { useState } from "react";
import useSWR from "swr";
import Link from "next/link";
import { Activity } from "lucide-react";
import { listPlatformEvents } from "@/lib/platform";
import { EmptyState } from "@/components/ui/EmptyState";
import { useVisiblePoll } from "@/lib/live";
import { TenantFilter } from "@/components/platform/TenantFilter";
import { formatDate } from "@/lib/utils";

export default function PlatformEventsPage() {
  const [orgId, setOrgId] = useState("");
  const [type, setType] = useState("");
  const refresh = useVisiblePoll(4000);
  const { data, error, isLoading } = useSWR(["hq-events", orgId, type], () =>
    listPlatformEvents({ orgId: orgId || undefined, type: type || undefined }),
    { refreshInterval: refresh }
  );

  return (
    <div className="space-y-5 max-w-6xl">
      <div>
        <h1 className="text-xl font-semibold text-foreground">Events</h1>
        <p className="text-sm text-muted mt-0.5">
          Cross-tenant signal log. Face/audio blobs are redacted.
        </p>
      </div>
      <TenantFilter value={orgId} onChange={setOrgId} />
      <div className="flex flex-wrap gap-2">
        {[
          ["", "All"],
          ["voice_liveness,voice_clone_risk", "Voice"],
          ["face_frame", "Face frame"],
          ["mouse_activity,typing_pattern,suspicious_activity", "Bot"],
          ["custom,suspicious_activity", "Agent"],
        ].map(([id, label]) => (
          <button
            key={label}
            type="button"
            onClick={() => setType(id)}
            className={`chip ${type === id ? "chip-on" : ""}`}
          >
            {label}
          </button>
        ))}
      </div>
      {error && <p className="text-sm text-red-400">{error instanceof Error ? error.message : "Failed"}</p>}
      <div className="card overflow-x-auto">
        <table className="data-table">
          <thead>
            <tr className="text-left text-xs text-muted border-b border-border">
              <th className="p-3 font-medium">When</th>
              <th className="p-3 font-medium">Org</th>
              <th className="p-3 font-medium">Type</th>
              <th className="p-3 font-medium">Session</th>
              <th className="p-3 font-medium">Summary</th>
            </tr>
          </thead>
          <tbody>
            {isLoading && !data
              ? Array.from({ length: 6 }).map((_, i) => (
                  <tr key={i}>
                    {Array.from({ length: 5 }).map((_, j) => (
                      <td key={j}><div className="h-3 w-24 animate-pulse rounded bg-surface-2" /></td>
                    ))}
                  </tr>
                ))
              : null}
            {(data?.events ?? []).map((e) => (
              <tr key={e.id} className="border-b border-border/60">
                <td className="p-3 text-xs text-muted whitespace-nowrap">{formatDate(e.timestamp)}</td>
                <td className="p-3">
                  <p>{e.org_name || "—"}</p>
                  <p className="text-[11px] font-mono text-muted">{e.organization_id}</p>
                </td>
                <td className="p-3 font-mono text-xs">{e.type}</td>
                <td className="p-3 font-mono text-xs">
                  <Link href={`/platform/sessions/${e.session_id}`} className="block max-w-[160px] truncate underline" title={e.session_id}>
                    {e.session_id}
                  </Link>
                </td>
                <td className="p-3 text-xs text-muted">{e.summary}</td>
              </tr>
            ))}
          </tbody>
        </table>
        {!isLoading && (data?.events ?? []).length === 0 && (
          <EmptyState
            icon={Activity}
            title="No events"
            description="Signals appear here after a tenant session posts events to the API."
          />
        )}
      </div>
    </div>
  );
}
