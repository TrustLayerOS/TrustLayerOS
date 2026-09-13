"use client";

import { useParams } from "next/navigation";
import Link from "next/link";
import useSWR from "swr";
import { getTenant, listTenantEndUsers, listPlatformEvents } from "@/lib/platform";
import { formatDate, formatScore } from "@/lib/utils";
import { Badge } from "@/components/ui/Badge";

export default function PlatformTenantDetailPage() {
  const params = useParams<{ id: string }>();
  const id = decodeURIComponent(params.id);
  const { data: tenant, error } = useSWR(["hq-tenant", id], () => getTenant(id));
  const { data: endUsers } = useSWR(["hq-end-users", id], () => listTenantEndUsers(id));
  const { data: events } = useSWR(["hq-events", id], () => listPlatformEvents({ orgId: id }));

  return (
    <div className="space-y-6 max-w-6xl">
      <div>
        <Link href="/platform/tenants" className="text-xs text-muted hover:text-foreground">
          ← Tenants
        </Link>
        <h1 className="text-xl font-semibold text-foreground mt-2">{tenant?.name ?? id}</h1>
        <p className="text-sm text-muted font-mono">{id}</p>
      </div>
      {error && <p className="text-sm text-red-400">{error instanceof Error ? error.message : "Failed"}</p>}

      {tenant && (
        <div className="grid grid-cols-2 md:grid-cols-4 gap-3">
          {[
            ["Plan", tenant.plan],
            ["Members", String(tenant.members)],
            ["Sessions 7d", String(tenant.sessions_7d)],
            ["Open alerts", String(tenant.open_alerts)],
          ].map(([k, v]) => (
            <div key={k} className="card p-4">
              <p className="text-xs text-muted">{k}</p>
              <p className="text-lg font-semibold text-foreground mt-1">{v}</p>
            </div>
          ))}
        </div>
      )}

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-5">
        <div className="card p-5">
          <h2 className="text-sm font-medium text-foreground mb-3">Console members</h2>
          {(tenant?.team ?? []).map((m) => (
            <div key={m.id} className="flex justify-between py-1.5 text-sm border-b border-border/50">
              <span>
                {m.name} <span className="text-muted">· {m.email}</span>
              </span>
              <Badge variant="gray">{m.role}</Badge>
            </div>
          ))}
          {(tenant?.team ?? []).length === 0 && <p className="text-xs text-muted">No members.</p>}
        </div>
        <div className="card p-5">
          <h2 className="text-sm font-medium text-foreground mb-3">Scored end-users</h2>
          {(endUsers?.users ?? []).map((u) => (
            <div key={u.user_id} className="flex justify-between py-1.5 text-sm border-b border-border/50">
              <span className="font-mono text-xs">{u.user_id}</span>
              <span className="text-muted text-xs">
                {u.sessions} sess · trust {formatScore(u.avg_trust)}
              </span>
            </div>
          ))}
          {(endUsers?.users ?? []).length === 0 && (
            <p className="text-xs text-muted">No session user_ids yet.</p>
          )}
        </div>
      </div>

      <div className="card p-5">
        <h2 className="text-sm font-medium text-foreground mb-3">Recent sessions</h2>
        <table className="w-full text-sm">
          <thead>
            <tr className="text-left text-xs text-muted border-b border-border">
              <th className="py-2 font-medium">Session</th>
              <th className="py-2 font-medium">Type</th>
              <th className="py-2 font-medium">User</th>
              <th className="py-2 font-medium">Trust</th>
              <th className="py-2 font-medium">When</th>
            </tr>
          </thead>
          <tbody>
            {(tenant?.recent_sessions ?? []).map((s) => (
              <tr key={s.id} className="border-b border-border/50">
                <td className="py-2 font-mono text-xs">{s.id}</td>
                <td className="py-2">{s.type}</td>
                <td className="py-2 text-muted text-xs">{s.user_id || "—"}</td>
                <td className="py-2">{formatScore(s.trust_score)}</td>
                <td className="py-2 text-xs text-muted">{formatDate(s.created_at)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <div className="card p-5">
        <h2 className="text-sm font-medium text-foreground mb-3">Recent events</h2>
        <ul className="space-y-2">
          {(events?.events ?? []).slice(0, 20).map((e) => (
            <li key={e.id} className="text-xs font-mono text-muted">
              {formatDate(e.timestamp)} · {e.type} · {e.session_id}
            </li>
          ))}
        </ul>
      </div>
    </div>
  );
}
