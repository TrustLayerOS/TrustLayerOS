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
import { getAnalyticsOverview, getPageViewAnalytics } from "@/lib/api";
import { chartTooltip, useChartTheme } from "@/lib/chartTheme";
import { useProjectScope } from "@/components/project/ProjectScope";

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
  const { organizationId, projectId, ready } = useProjectScope();
  const chart = useChartTheme();
  const tip = chartTooltip(chart);
  const { data, error, isLoading } = useSWR(
    ready ? ["analytics-overview", organizationId ?? "key-bound", projectId ?? "all"] : null,
    () => getAnalyticsOverview(7, projectId ?? undefined),
    { refreshInterval: 30000 }
  );
  const { data: pageViews, error: pageViewsError } = useSWR(
    ready ? ["pageviews", organizationId ?? "key-bound", projectId ?? "all"] : null,
    () => getPageViewAnalytics(7, projectId ?? undefined),
    { refreshInterval: 30000 }
  );

  const summary = data?.summary;
  const trend = data?.trend ?? [];
  const modules = (data?.modules ?? []).map((m) => ({
    ...m,
    module: titleCase(m.module),
  }));
  const topSignals = data?.top_signals ?? [];
  const recommendations = (data?.recommendations ?? []).map((r) => ({
    ...r,
    recommendation: titleCase(r.recommendation),
  }));
  const hasSessions = (summary?.total_sessions ?? 0) > 0;
  const hasScoredSessions = (summary?.scored_sessions ?? 0) > 0;

  return (
    <div className="space-y-6 max-w-7xl">
      <div>
        <h1 className="text-xl font-semibold text-foreground">Analytics</h1>
        <p className="text-sm text-muted mt-0.5">
          {projectId ? (
            <>
              Showing the selected project · change scope from the top bar ·{" "}
            </>
          ) : "Organization-wide, across all projects · "}
          Trust and risk scores are from evaluated sessions; page views are reported separately · last{" "}
          {data?.period_days ?? 7} days
        </p>
      </div>

      {error && (
        <p className="text-sm text-danger rounded-md border border-border bg-surface-2 px-3 py-2">
          {error instanceof Error ? error.message : "Failed to load analytics"}
        </p>
      )}

      <div className="grid grid-cols-2 lg:grid-cols-5 gap-4">
        <StatCard
          label="Mean Trust Score"
          value={isLoading ? "…" : hasScoredSessions ? `${Math.round(summary?.avg_trust ?? 0)} / 100` : "—"}
          delta={hasScoredSessions ? `${formatDelta(summary?.avg_trust_delta ?? 0, " pts")} vs prior period` : "No scored sessions"}
          positive={(summary?.avg_trust_delta ?? 0) >= 0}
          icon={TrendingUp}
          iconColor="text-foreground"
        />
        <StatCard
          label="Verified Sessions"
          value={isLoading ? "…" : (summary?.verified_users ?? 0).toLocaleString()}
          delta={`${Math.round(summary?.verified_pct ?? 0)}% of total`}
          positive
          icon={Users}
          iconColor="text-foreground"
        />
        <StatCard
          label="Risk Events"
          value={isLoading ? "…" : (summary?.risk_events ?? 0).toLocaleString()}
          delta={`${formatDelta(summary?.risk_events_delta_pct ?? 0, "%")} vs prior period`}
          positive={(summary?.risk_events_delta_pct ?? 0) <= 0}
          icon={ShieldAlert}
          iconColor="text-foreground"
        />
        <StatCard
          label="High-Risk Sessions"
          value={isLoading ? "…" : (summary?.high_risk_sessions ?? 0).toLocaleString()}
          delta={`${summary?.completed_sessions ?? 0} completed`}
          positive={(summary?.high_risk_sessions ?? 0) === 0}
          icon={CheckCircle}
          iconColor="text-foreground"
        />
        <StatCard
          label="Page Views (7 days)"
          value={pageViewsError ? "unavailable" : pageViews ? pageViews.page_views.toLocaleString() : "…"}
          delta="Separate from trust sessions"
          icon={BarChart3}
          iconColor="text-foreground"
        />
      </div>
      {pageViewsError && (
        <p role="alert" className="text-sm text-danger">
          Page-view analytics could not be loaded: {pageViewsError instanceof Error ? pageViewsError.message : "request failed"}
        </p>
      )}
      <p className="text-xs text-muted -mt-4">
        Mean trust is the average 0–100 score of scored sessions in the selected project and period. It does not represent the percentage of site visitors who are human.
      </p>

      {!isLoading && !hasSessions ? (
        <EmptyState
          icon={BarChart3}
          title="No session data yet"
          description="Analytics populate from real sessions and events in your organization. Create sessions via the SDK or API to see trends here."
        />
      ) : (
        <>
          <div className="card p-5">
            <h2 className="text-sm font-medium text-foreground mb-4">
              Trust & Risk Trend
            </h2>
            <ResponsiveContainer width="100%" height={220}>
              <LineChart data={trend}>
                <CartesianGrid strokeDasharray="3 3" stroke={chart.grid} />
                <XAxis dataKey="label" tick={{ fill: chart.axis, fontSize: 11 }} tickLine={false} axisLine={false} />
                <YAxis domain={[0, 100]} tick={{ fill: chart.axis, fontSize: 11 }} tickLine={false} axisLine={false} />
                <Tooltip {...tip} />
                <Legend wrapperStyle={{ fontSize: 12, color: chart.axis }} />
                <Line type="monotone" dataKey="avg_trust" stroke={chart.primary} strokeWidth={2} dot={false} name="Avg Trust" />
                <Line type="monotone" dataKey="avg_risk" stroke={chart.secondary} strokeWidth={2} dot={false} name="Avg Risk" />
              </LineChart>
            </ResponsiveContainer>
          </div>

          <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
            <div className="card p-5">
              <h2 className="text-sm font-medium text-foreground mb-4">Session Volume</h2>
              <ResponsiveContainer width="100%" height={180}>
                <BarChart data={trend}>
                  <CartesianGrid strokeDasharray="3 3" stroke={chart.grid} vertical={false} />
                  <XAxis dataKey="label" tick={{ fill: chart.axis, fontSize: 11 }} tickLine={false} axisLine={false} />
                  <YAxis tick={{ fill: chart.axis, fontSize: 11 }} tickLine={false} axisLine={false} allowDecimals={false} />
                  <Tooltip {...tip} />
                  <Bar dataKey="sessions" fill={chart.primary} radius={[4, 4, 0, 0]} name="Sessions" />
                </BarChart>
              </ResponsiveContainer>
            </div>

            <div className="card p-5">
              <h2 className="text-sm font-medium text-foreground mb-4">Module Flag Rates</h2>
              {modules.length === 0 ? (
                <p className="text-sm text-muted py-10 text-center">
                  No module usage in this period
                </p>
              ) : (
                <ResponsiveContainer width="100%" height={180}>
                  <BarChart data={modules} layout="vertical">
                    <CartesianGrid strokeDasharray="3 3" stroke={chart.grid} horizontal={false} />
                    <XAxis type="number" tick={{ fill: chart.axis, fontSize: 11 }} tickLine={false} axisLine={false} allowDecimals={false} />
                    <YAxis dataKey="module" type="category" width={80} tick={{ fill: chart.axis, fontSize: 11 }} tickLine={false} axisLine={false} />
                    <Tooltip {...tip} />
                    <Bar dataKey="flagged" fill={chart.secondary} radius={[0, 4, 4, 0]} name="Flagged" />
                    <Bar dataKey="total" fill={chart.track} radius={[0, 4, 4, 0]} name="Total" />
                  </BarChart>
                </ResponsiveContainer>
              )}
            </div>
          </div>

          <div className="card p-5">
            <h2 className="text-sm font-medium text-foreground mb-4">Decisions</h2>
            {recommendations.length === 0 ? (
              <p className="text-sm text-muted py-6 text-center">No evaluated sessions in this period</p>
            ) : (
              <ResponsiveContainer width="100%" height={180}>
                <BarChart data={recommendations}>
                  <CartesianGrid strokeDasharray="3 3" stroke={chart.grid} vertical={false} />
                  <XAxis dataKey="recommendation" tick={{ fill: chart.axis, fontSize: 11 }} tickLine={false} axisLine={false} />
                  <YAxis tick={{ fill: chart.axis, fontSize: 11 }} tickLine={false} axisLine={false} allowDecimals={false} />
                  <Tooltip {...tip} />
                  <Bar dataKey="count" fill={chart.primary} radius={[4, 4, 0, 0]} name="Sessions" />
                </BarChart>
              </ResponsiveContainer>
            )}
          </div>

          <div className="card p-5">
            <h2 className="text-sm font-medium text-foreground mb-4">
              Top Event Signals
            </h2>
            {topSignals.length === 0 ? (
              <p className="text-sm text-muted py-6 text-center">
                No events recorded in this period
              </p>
            ) : (
              <div className="space-y-3">
                {topSignals.map((sig, i) => {
                  const max = topSignals[0]?.count || 1;
                  const pct = (sig.count / max) * 100;
                  return (
                    <div key={sig.name} className="flex items-center gap-3">
                      <span className="w-4 text-xs text-muted text-right shrink-0">
                        {i + 1}
                      </span>
                      <div className="flex-1">
                        <div className="flex items-center justify-between mb-1">
                          <span className="text-xs text-foreground">{titleCase(sig.name)}</span>
                          <span className="text-xs text-muted">{sig.count}</span>
                        </div>
                        <div className="h-1.5 bg-surface-2 rounded-full overflow-hidden">
                          <div
                            className="h-full bg-foreground rounded-full transition-all"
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
