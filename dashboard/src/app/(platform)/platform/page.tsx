"use client";

import useSWR from "swr";
import Link from "next/link";
import { Building2, Users, Zap, Activity, AlertTriangle } from "lucide-react";
import {
  AreaChart,
  Area,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
} from "recharts";
import { StatCard } from "@/components/ui/StatCard";
import { platformOverview, listTenants, platformML } from "@/lib/platform";
import { useVisiblePoll } from "@/lib/live";
import { formatScore } from "@/lib/utils";
import { chartTooltip, useChartTheme } from "@/lib/chartTheme";

export default function PlatformOverviewPage() {
  const chart = useChartTheme();
  const tip = chartTooltip(chart);
  const refresh = useVisiblePoll(4000);
  const { data: ov, error } = useSWR("hq-overview", platformOverview, { refreshInterval: refresh });
  const { data: tenants } = useSWR("hq-tenants", listTenants, { refreshInterval: refresh });
  const { data: ml } = useSWR("hq-ml", platformML, { refreshInterval: refresh });

  return (
    <div className="space-y-6 max-w-6xl">
      <div>
        <h1 className="text-xl font-semibold text-foreground">Platform HQ</h1>
        <p className="text-sm text-muted mt-0.5">
          Cross-tenant insights. Customer consoles stay isolated to one org.
        </p>
      </div>

      {error && (
        <p className="text-sm text-red-400">
          {error instanceof Error ? error.message : "Failed to load HQ overview"}
        </p>
      )}

      <div className="grid grid-cols-2 lg:grid-cols-5 gap-3">
        <StatCard label="Tenants" value={ov?.organizations ?? "—"} icon={Building2} />
        <StatCard label="Console users" value={ov?.console_users ?? "—"} icon={Users} />
        <StatCard label="Sessions (7d)" value={ov?.sessions_7d ?? "—"} icon={Zap} />
        <StatCard label="Events (7d)" value={ov?.events_7d ?? "—"} icon={Activity} />
        <StatCard label="Open alerts" value={ov?.open_alerts ?? "—"} icon={AlertTriangle} />
        <StatCard
          label="ML runtime"
          value={ml?.ml === "up" ? ml.status : "down"}
          delta={ml ? `voice ${ml.voice}${ml.provider ? ` · ${ml.provider}` : ""}` : "shared ML service"}
        />
      </div>

      <div className="grid grid-cols-2 lg:grid-cols-4 gap-3">
        <StatCard label="Sessions total" value={ov?.sessions_total ?? "—"} />
        <StatCard label="Avg trust (7d)" value={formatScore(ov?.avg_trust)} />
        <StatCard label="Avg risk (7d)" value={formatScore(ov?.avg_risk)} />
        <div className="card p-4">
          <p className="stat-label">Session status (7d)</p>
          <div className="mt-2 flex flex-wrap gap-2">
            {(ov?.by_status ?? []).length === 0 && (
              <p className="text-xs text-muted">No sessions this week.</p>
            )}
            {(ov?.by_status ?? []).map((s) => (
              <span key={s.name} className="text-xs text-muted">
                <span className="text-foreground font-medium">{s.count}</span> {s.name}
              </span>
            ))}
          </div>
        </div>
      </div>

      <div className="card p-5">
        <h2 className="text-sm font-medium text-foreground mb-3">Volume · last 14 days</h2>
        <div className="h-52">
          <ResponsiveContainer width="100%" height="100%">
            <AreaChart data={ov?.daily ?? []}>
              <CartesianGrid stroke={chart.grid} strokeDasharray="3 3" />
              <XAxis dataKey="day" tick={{ fill: chart.axis, fontSize: 11 }} />
              <YAxis tick={{ fill: chart.axis, fontSize: 11 }} />
              <Tooltip {...tip} />
              <Area
                type="monotone"
                dataKey="sessions"
                stroke={chart.primary}
                fill={chart.primary}
                fillOpacity={0.15}
              />
              <Area
                type="monotone"
                dataKey="events"
                stroke={chart.secondary}
                fill={chart.secondary}
                fillOpacity={0.1}
              />
            </AreaChart>
          </ResponsiveContainer>
        </div>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-5">
        <div className="card p-5">
          <h2 className="text-sm font-medium text-foreground mb-3">Session types (7d)</h2>
          {(ov?.by_type ?? []).length === 0 && (
            <p className="text-xs text-muted">No typed sessions yet.</p>
          )}
          <ul className="space-y-2">
            {(ov?.by_type ?? []).map((t) => (
              <li key={t.name} className="flex justify-between text-sm">
                <span className="text-muted">{t.name}</span>
                <span className="text-foreground">{t.count}</span>
              </li>
            ))}
          </ul>
        </div>
        <div className="card p-5">
          <div className="flex items-center justify-between mb-3">
            <h2 className="text-sm font-medium text-foreground">Tenants</h2>
            <Link href="/platform/tenants" className="text-xs text-brand-400 hover:underline">
              View all
            </Link>
          </div>
          <table className="w-full text-sm">
            <thead>
              <tr className="text-left text-xs text-muted border-b border-border">
                <th className="py-2 font-medium">Org</th>
                <th className="py-2 font-medium">Plan</th>
                <th className="py-2 font-medium">7d</th>
              </tr>
            </thead>
            <tbody>
              {(tenants?.tenants ?? []).slice(0, 6).map((t) => (
                <tr key={t.id} className="border-b border-border/60">
                  <td className="py-2">
                    <Link href={`/platform/tenants/${t.id}`} className="text-foreground hover:underline">
                      {t.name}
                    </Link>
                  </td>
                  <td className="py-2 text-muted">{t.plan}</td>
                  <td className="py-2">{t.sessions_7d}</td>
                </tr>
              ))}
            </tbody>
          </table>
          {(tenants?.tenants ?? []).length === 0 && (
            <p className="text-xs text-muted py-4">No organizations yet.</p>
          )}
        </div>
      </div>
    </div>
  );
}
