"use client";

import useSWR from "swr";
import {
  BarChart, Bar,
  XAxis, YAxis, CartesianGrid, Tooltip,
  ResponsiveContainer, LineChart, Line, Legend,
} from "recharts";
import { StatCard } from "@/components/ui/StatCard";
import { EmptyState } from "@/components/ui/EmptyState";
import { TrendingUp, Users, ShieldAlert, CheckCircle, BarChart3 } from "lucide-react";
import { getAnalyticsOverview } from "@/lib/api";

const TOOLTIP_STYLE = {
  contentStyle: { background: "#18181b", border: "1px solid #27272a", borderRadius: 8 },
  labelStyle: { color: "#a1a1aa" },
  itemStyle: { color: "#e4e4e7" },
};

function formatDelta(n: number, suffix = ""): string {
  if (!Number.isFinite(n) || n === 0) return `No change${suffix}`;
  const arrow = n > 0 ? "↑" : "↓";
  return `${arrow} ${Math.abs(n).toFixed(1)}${suffix}`;
}

function titleCase(s: string): string {
  return s
    .replace(/[_.-]+/g, " ")
    .replace(/\b\w/g, (c) => c.toUpperCase());
}

export default function AnalyticsPage() {
  const { data, error, isLoading } = useSWR(
    "analytics-overview",
    () => getAnalyticsOverview(7),
    { refreshInterval: 30000 }
  );

  const summary = data?.summary;
  const trend = data?.trend ?? [];
  const modules = (data?.modules ?? []).map((m) => ({
    ...m,
    module: titleCase(m.module),
  }));
  const topSignals = data?.top_signals ?? [];
  const hasSessions = (summary?.total_sessions ?? 0) > 0;

  return (
    <div className="space-y-6 max-w-7xl">
      <div>
        <h1 className="text-xl font-semibold text-white">Analytics</h1>
        <p className="text-sm text-zinc-500 mt-0.5">
          Trust patterns, risk trends, and platform intelligence · last{" "}
          {data?.period_days ?? 7} days
        </p>
      </div>

      {error && (
        <p className="text-sm text-red-400 bg-red-950/40 border border-red-900/50 rounded-lg px-3 py-2">
          {error instanceof Error ? error.message : "Failed to load analytics"}
        </p>
      )}

      <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
        <StatCard
          label="Avg Trust Score"
          value={isLoading ? "…" : String(Math.round(summary?.avg_trust ?? 0))}
          delta={`${formatDelta(summary?.avg_trust_delta ?? 0, " pts")} vs prior period`}
          positive={(summary?.avg_trust_delta ?? 0) >= 0}
          icon={TrendingUp}
          iconColor="text-emerald-400"
        />
        <StatCard
          label="Verified Sessions"
          value={isLoading ? "…" : (summary?.verified_users ?? 0).toLocaleString()}
          delta={`${Math.round(summary?.verified_pct ?? 0)}% of total`}
          positive
          icon={Users}
          iconColor="text-brand-400"
        />
        <StatCard
          label="Risk Events"
          value={isLoading ? "…" : (summary?.risk_events ?? 0).toLocaleString()}
          delta={`${formatDelta(summary?.risk_events_delta_pct ?? 0, "%")} vs prior period`}
          positive={(summary?.risk_events_delta_pct ?? 0) <= 0}
          icon={ShieldAlert}
          iconColor="text-amber-400"
        />
        <StatCard
          label="High-Risk Sessions"
          value={isLoading ? "…" : (summary?.high_risk_sessions ?? 0).toLocaleString()}
          delta={`${summary?.completed_sessions ?? 0} completed`}
          positive={(summary?.high_risk_sessions ?? 0) === 0}
          icon={CheckCircle}
          iconColor="text-green-400"
        />
      </div>

      {!isLoading && !hasSessions ? (
        <EmptyState
          icon={BarChart3}
          title="No session data yet"
          description="Analytics populate from real sessions and events in your organization. Create sessions via the SDK or API to see trends here."
        />
      ) : (
        <>
          <div className="card p-5">
            <h2 className="text-sm font-medium text-zinc-300 mb-4">
              Trust & Risk Trend
            </h2>
            <ResponsiveContainer width="100%" height={220}>
              <LineChart data={trend}>
                <CartesianGrid strokeDasharray="3 3" stroke="#27272a" />
                <XAxis dataKey="label" tick={{ fill: "#71717a", fontSize: 11 }} tickLine={false} axisLine={false} />
                <YAxis domain={[0, 100]} tick={{ fill: "#71717a", fontSize: 11 }} tickLine={false} axisLine={false} />
                <Tooltip {...TOOLTIP_STYLE} />
                <Legend wrapperStyle={{ fontSize: 12, color: "#71717a" }} />
                <Line type="monotone" dataKey="avg_trust" stroke="#6366f1" strokeWidth={2} dot={false} name="Avg Trust" />
                <Line type="monotone" dataKey="avg_risk" stroke="#f87171" strokeWidth={2} dot={false} name="Avg Risk" />
              </LineChart>
            </ResponsiveContainer>
          </div>

          <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
            <div className="card p-5">
              <h2 className="text-sm font-medium text-zinc-300 mb-4">Session Volume</h2>
              <ResponsiveContainer width="100%" height={180}>
                <BarChart data={trend}>
                  <CartesianGrid strokeDasharray="3 3" stroke="#27272a" vertical={false} />
                  <XAxis dataKey="label" tick={{ fill: "#71717a", fontSize: 11 }} tickLine={false} axisLine={false} />
                  <YAxis tick={{ fill: "#71717a", fontSize: 11 }} tickLine={false} axisLine={false} allowDecimals={false} />
                  <Tooltip {...TOOLTIP_STYLE} />
                  <Bar dataKey="sessions" fill="#6366f1" radius={[4, 4, 0, 0]} name="Sessions" />
                </BarChart>
              </ResponsiveContainer>
            </div>

            <div className="card p-5">
              <h2 className="text-sm font-medium text-zinc-300 mb-4">Module Flag Rates</h2>
              {modules.length === 0 ? (
                <p className="text-sm text-zinc-600 py-10 text-center">
                  No module usage in this period
                </p>
              ) : (
                <ResponsiveContainer width="100%" height={180}>
                  <BarChart data={modules} layout="vertical">
                    <CartesianGrid strokeDasharray="3 3" stroke="#27272a" horizontal={false} />
                    <XAxis type="number" tick={{ fill: "#71717a", fontSize: 11 }} tickLine={false} axisLine={false} allowDecimals={false} />
                    <YAxis dataKey="module" type="category" width={80} tick={{ fill: "#a1a1aa", fontSize: 11 }} tickLine={false} axisLine={false} />
                    <Tooltip {...TOOLTIP_STYLE} />
                    <Bar dataKey="flagged" fill="#f87171" radius={[0, 4, 4, 0]} name="Flagged" />
                    <Bar dataKey="total" fill="#3f3f46" radius={[0, 4, 4, 0]} name="Total" />
                  </BarChart>
                </ResponsiveContainer>
              )}
            </div>
          </div>

          <div className="card p-5">
            <h2 className="text-sm font-medium text-zinc-300 mb-4">
              Top Event Signals
            </h2>
            {topSignals.length === 0 ? (
              <p className="text-sm text-zinc-600 py-6 text-center">
                No events recorded in this period
              </p>
            ) : (
              <div className="space-y-3">
                {topSignals.map((sig, i) => {
                  const max = topSignals[0]?.count || 1;
                  const pct = (sig.count / max) * 100;
                  return (
                    <div key={sig.name} className="flex items-center gap-3">
                      <span className="w-4 text-xs text-zinc-600 text-right shrink-0">
                        {i + 1}
                      </span>
                      <div className="flex-1">
                        <div className="flex items-center justify-between mb-1">
                          <span className="text-xs text-zinc-300">{titleCase(sig.name)}</span>
                          <span className="text-xs text-zinc-500">{sig.count}</span>
                        </div>
                        <div className="h-1.5 bg-zinc-800 rounded-full overflow-hidden">
                          <div
                            className="h-full bg-brand-500 rounded-full transition-all"
                            style={{ width: `${pct}%` }}
                          />
                        </div>
                      </div>
                    </div>
                  );
                })}
              </div>
            )}
          </div>
        </>
      )}
    </div>
  );
}
