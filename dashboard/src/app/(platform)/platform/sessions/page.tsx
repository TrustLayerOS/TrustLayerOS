"use client";

import { useState } from "react";
import useSWR from "swr";
import Link from "next/link";
import { listPlatformSessions } from "@/lib/platform";
import { useVisiblePoll } from "@/lib/live";
import { TenantFilter } from "@/components/platform/TenantFilter";
import { Zap } from "lucide-react";
import { Badge, statusVariant } from "@/components/ui/Badge";
import { EmptyState } from "@/components/ui/EmptyState";
import { formatDate, formatScore } from "@/lib/utils";

export default function PlatformSessionsPage() {
  const [orgId, setOrgId] = useState("");
  const refresh = useVisiblePoll(4000);
  const { data, error, isLoading } = useSWR(["hq-sessions", orgId], () =>
    listPlatformSessions(orgId || undefined),
    { refreshInterval: refresh }
  );

  return (
    <div className="space-y-5 max-w-6xl">
      <div>
        <h1 className="text-xl font-semibold text-foreground">Sessions</h1>
        <p className="text-sm text-muted mt-0.5">
          Live verification sessions across every tenant.
        </p>
      </div>
      <TenantFilter value={orgId} onChange={setOrgId} />
      {error && (
        <p className="text-sm text-red-400">{error instanceof Error ? error.message : "Failed"}</p>
      )}
      {isLoading && <div className="card h-40 animate-pulse" />}
      <div className="card overflow-x-auto">
        <table className="data-table">
          <thead>
            <tr className="text-left text-xs text-muted border-b border-border">
              <th className="p-3 font-medium">Session</th>
              <th className="p-3 font-medium">Tenant</th>
              <th className="p-3 font-medium">Type</th>
              <th className="p-3 font-medium">Status</th>
              <th className="p-3 font-medium">User</th>
              <th className="p-3 font-medium">Trust</th>
              <th className="p-3 font-medium">When</th>
            </tr>
          </thead>
          <tbody>
            {(data?.sessions ?? []).map((s) => (
              <tr key={s.id} className="border-b border-border/60">
                <td className="p-3 font-mono text-xs">
                  <Link href={`/platform/sessions/${s.id}`} className="block max-w-[180px] truncate underline" title={s.id}>
                    {s.id}
                  </Link>
                  <p className="text-[11px] text-muted">
                    {s.recommendation || "not scored"}
                    {s.top_reason ? ` · ${s.top_reason}` : ""}
                  </p>
                </td>
                <td className="p-3">
                  <Link
                    href={`/platform/tenants/${s.organization_id}`}
                    className="hover:underline"
                  >
                    {s.org_name || s.organization_id}
                  </Link>
                </td>
                <td className="p-3">{s.type}</td>
                <td className="p-3">
                  <Badge variant={statusVariant(s.status)}>{s.status}</Badge>
                </td>
                <td className="p-3 text-xs text-muted">{s.user_id || "—"}</td>
                <td className="p-3">{formatScore(s.trust_score)}</td>
                <td className="p-3 text-xs text-muted">{formatDate(s.created_at)}</td>
              </tr>
            ))}
          </tbody>
        </table>
        {(data?.sessions ?? []).length === 0 && !isLoading && (
          <EmptyState
            icon={Zap}
            title="No sessions"
            description="Verification sessions appear here after any tenant runs a check."
          />
        )}
      </div>
    </div>
  );
}
