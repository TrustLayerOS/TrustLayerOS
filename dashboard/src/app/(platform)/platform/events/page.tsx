"use client";

import { useState } from "react";
import useSWR from "swr";
import { listPlatformEvents } from "@/lib/platform";
import { TenantFilter } from "@/components/platform/TenantFilter";
import { formatDate } from "@/lib/utils";

export default function PlatformEventsPage() {
  const [orgId, setOrgId] = useState("");
  const { data, error } = useSWR(["hq-events", orgId], () =>
    listPlatformEvents({ orgId: orgId || undefined })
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
      {error && <p className="text-sm text-red-400">{error instanceof Error ? error.message : "Failed"}</p>}
      <div className="card overflow-x-auto">
        <table className="w-full text-sm">
          <thead>
            <tr className="text-left text-xs text-muted border-b border-border">
              <th className="p-3 font-medium">When</th>
              <th className="p-3 font-medium">Org</th>
              <th className="p-3 font-medium">Type</th>
              <th className="p-3 font-medium">Session</th>
            </tr>
          </thead>
          <tbody>
            {(data?.events ?? []).map((e) => (
              <tr key={e.id} className="border-b border-border/60">
                <td className="p-3 text-xs text-muted whitespace-nowrap">{formatDate(e.timestamp)}</td>
                <td className="p-3">
                  <p>{e.org_name || "—"}</p>
                  <p className="text-[11px] font-mono text-muted">{e.organization_id}</p>
                </td>
                <td className="p-3 font-mono text-xs">{e.type}</td>
                <td className="p-3 font-mono text-xs text-muted">{e.session_id}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
