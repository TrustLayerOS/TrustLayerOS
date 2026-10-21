"use client";

import { useState } from "react";
import useSWR from "swr";
import { ScrollText } from "lucide-react";
import { listPlatformLogs } from "@/lib/platform";
import { EmptyState } from "@/components/ui/EmptyState";
import { TenantFilter } from "@/components/platform/TenantFilter";
import { formatDate } from "@/lib/utils";

export default function PlatformLogsPage() {
  const [orgId, setOrgId] = useState("");
  const { data, error, isLoading } = useSWR(["hq-logs", orgId], () => listPlatformLogs(orgId || undefined));

  return (
    <div className="space-y-5 max-w-6xl">
      <div>
        <h1 className="text-xl font-semibold text-foreground">Audit logs</h1>
        <p className="text-sm text-muted mt-0.5">Operator and tenant actions across organizations.</p>
      </div>
      <TenantFilter value={orgId} onChange={setOrgId} />
      {error && <p className="text-sm text-red-400">{error instanceof Error ? error.message : "Failed"}</p>}
      <div className="card overflow-x-auto">
        <table className="data-table">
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
            {isLoading && !data
              ? Array.from({ length: 6 }).map((_, i) => (
                  <tr key={i}>
                    {Array.from({ length: 5 }).map((_, j) => (
                      <td key={j}><div className="h-3 w-24 animate-pulse rounded bg-surface-2" /></td>
                    ))}
                  </tr>
                ))
              : null}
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
        {!isLoading && (data?.logs ?? []).length === 0 && (
          <EmptyState
            icon={ScrollText}
            title="No audit logs"
            description="Operator and tenant actions are written here as they happen."
          />
        )}
      </div>
    </div>
  );
}
