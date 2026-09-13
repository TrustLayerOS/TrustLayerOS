"use client";

import { useState } from "react";
import useSWR from "swr";
import { listPlatformLogs } from "@/lib/platform";
import { TenantFilter } from "@/components/platform/TenantFilter";
import { formatDate } from "@/lib/utils";

export default function PlatformLogsPage() {
  const [orgId, setOrgId] = useState("");
  const { data, error } = useSWR(["hq-logs", orgId], () => listPlatformLogs(orgId || undefined));

  return (
    <div className="space-y-5 max-w-6xl">
      <div>
        <h1 className="text-xl font-semibold text-foreground">Audit logs</h1>
        <p className="text-sm text-muted mt-0.5">Operator and tenant actions across organizations.</p>
      </div>
      <TenantFilter value={orgId} onChange={setOrgId} />
      {error && <p className="text-sm text-red-400">{error instanceof Error ? error.message : "Failed"}</p>}
      <div className="card overflow-x-auto">
        <table className="w-full text-sm">
          <thead>
            <tr className="text-left text-xs text-muted border-b border-border">
              <th className="p-3 font-medium">When</th>
              <th className="p-3 font-medium">Org</th>
              <th className="p-3 font-medium">Actor</th>
              <th className="p-3 font-medium">Action</th>
              <th className="p-3 font-medium">Resource</th>
            </tr>
          </thead>
          <tbody>
            {(data?.logs ?? []).map((l) => (
              <tr key={l.id} className="border-b border-border/60">
                <td className="p-3 text-xs text-muted whitespace-nowrap">{formatDate(l.created_at)}</td>
                <td className="p-3 font-mono text-xs">{l.organization_id}</td>
                <td className="p-3 text-xs">
                  {l.actor_type} · {l.actor_id}
                </td>
                <td className="p-3">{l.action}</td>
                <td className="p-3 text-xs text-muted">
                  {l.resource_type} {l.resource_id}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
