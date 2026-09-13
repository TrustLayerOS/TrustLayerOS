"use client";

import useSWR from "swr";
import Link from "next/link";
import { listTenants } from "@/lib/platform";
import { formatDate, formatScore } from "@/lib/utils";

export default function PlatformTenantsPage() {
  const { data, error, isLoading } = useSWR("hq-tenants", listTenants);

  return (
    <div className="space-y-5 max-w-6xl">
      <div>
        <h1 className="text-xl font-semibold text-foreground">Tenants</h1>
        <p className="text-sm text-muted mt-0.5">Every organization on this TrustLayer instance.</p>
      </div>
      {error && <p className="text-sm text-red-400">{error instanceof Error ? error.message : "Failed"}</p>}
      {isLoading && <div className="card h-40 animate-pulse" />}
      <div className="card overflow-x-auto">
        <table className="w-full text-sm">
          <thead>
            <tr className="text-left text-xs text-muted border-b border-border">
              <th className="p-3 font-medium">Organization</th>
              <th className="p-3 font-medium">Plan</th>
              <th className="p-3 font-medium">Members</th>
              <th className="p-3 font-medium">Sessions 7d</th>
              <th className="p-3 font-medium">Events 7d</th>
              <th className="p-3 font-medium">Alerts</th>
              <th className="p-3 font-medium">Avg trust</th>
              <th className="p-3 font-medium">Created</th>
            </tr>
          </thead>
          <tbody>
            {(data?.tenants ?? []).map((t) => (
              <tr key={t.id} className="border-b border-border/60 hover:bg-surface-2/40">
                <td className="p-3">
                  <Link href={`/platform/tenants/${t.id}`} className="text-foreground hover:underline">
                    {t.name}
                  </Link>
                  <p className="text-[11px] font-mono text-muted">{t.id}</p>
                </td>
                <td className="p-3 text-muted">{t.plan}</td>
                <td className="p-3">{t.members}</td>
                <td className="p-3">{t.sessions_7d}</td>
                <td className="p-3">{t.events_7d}</td>
                <td className="p-3">{t.open_alerts}</td>
                <td className="p-3">{formatScore(t.avg_trust)}</td>
                <td className="p-3 text-xs text-muted">{formatDate(t.created_at)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}
