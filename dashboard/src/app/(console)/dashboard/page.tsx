"use client";

import useSWR from "swr";
import {
  ShieldCheck,
  AlertTriangle,
  Eye,
  Zap,
  Users,
  LayoutDashboard,
} from "lucide-react";
import {
  AreaChart,
  Area,
  XAxis,
  YAxis,
  CartesianGrid,
  Tooltip,
  ResponsiveContainer,
  PieChart,
  Pie,
  Cell,
} from "recharts";
import { StatCard } from "@/components/ui/StatCard";
import { Badge, severityVariant, statusVariant } from "@/components/ui/Badge";
import { formatDate } from "@/lib/utils";
import Link from "next/link";
import { listSessions, listAlerts, getAnalyticsOverview, getPageViewAnalytics } from "@/lib/api";
import { chartTooltip, useChartTheme } from "@/lib/chartTheme";
import { useVisiblePoll } from "@/lib/live";

const fetcher = () => listSessions({ limit: 20 });
const alertFetcher = () => listAlerts({ status: "open", limit: 10 });
const analyticsFetcher = () => getAnalyticsOverview(7);
const pageViewsFetcher = () => getPageViewAnalytics(7);

export default function DashboardPage() {
  const chart = useChartTheme();
  const refresh = useVisiblePoll(2000);
  const { data: sessions, isLoading: sessLoading } = useSWR("sessions", fetcher, {
    refreshInterval: refresh,
  });
  const { data: alerts } = useSWR("alerts-open", alertFetcher, {
    refreshInterval: refresh,
  });
  const { data: analytics } = useSWR("analytics-overview", analyticsFetcher, {
    refreshInterval: refresh,
  });
  const { data: pageViews, error: pageViewsError } = useSWR("pageviews-overview", pageViewsFetcher, {
    refreshInterval: refresh,
  });

  const totalSessions = sessions?.count ?? 0;
  const activeSessions = sessions?.active ?? 0;
  const scoredCount = sessions?.scored ?? 0;
  const avgTrust = scoredCount > 0 ? (analytics?.summary.avg_trust ?? 0) : null;
  const openAlerts = alerts?.count ?? 0;

  const trustTrend = (analytics?.trend ?? []).map((p) => ({
    time: p.label,
    trust: p.avg_trust,
    risk: p.avg_risk,
  }));

  const buckets = sessions?.risk_buckets;
  const riskDist = [
    { name: "Low", value: buckets?.low ?? 0, color: "#4ade80" },
    { name: "Moderate", value: buckets?.moderate ?? 0, color: "#facc15" },
    { name: "High", value: buckets?.high ?? 0, color: "#fb923c" },
    { name: "Critical", value: buckets?.critical ?? 0, color: "#f87171" },
  ].filter((d) => d.value > 0);

  const trustDelta = analytics?.summary.avg_trust_delta ?? 0;
  const tip = chartTooltip(chart);

  return (
    <div className="dashboard-page space-y-6">
      {/* Page header */}
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div className="flex items-center gap-4">
          <div className="page-heading-icon">
            <LayoutDashboard className="h-5 w-5" />
          </div>
          <div>
            <h1 className="console-page-title">Trust overview</h1>
            <p className="text-sm text-muted mt-1">
              Real-time mean trust score across your platform
            </p>
          </div>
        </div>
        <span className="live-indicator">Live monitoring</span>
      </div>

      {/* Stat cards */}
      <div className="stat-grid grid grid-cols-2 md:grid-cols-3 xl:grid-cols-5 gap-4">
        <StatCard
          label="Trust Health"
          value={avgTrust == null ? "not scored" : `${Math.round(avgTrust)}%`}
          delta={
            trustDelta === 0
              ? "No change vs prior period"
              : `${trustDelta > 0 ? "↑" : "↓"} ${Math.abs(trustDelta).toFixed(1)} pts vs prior period`
          }
          positive={trustDelta >= 0}
          icon={ShieldCheck}
          iconColor="text-accent"
        />
        <StatCard
          label="Active Sessions"
          value={activeSessions}
          delta="Live"
          icon={Zap}
          iconColor="text-success"
        />
        <StatCard
          label="Open Alerts"
          value={openAlerts}
          delta={openAlerts > 5 ? "Action required" : "Within normal range"}
          positive={openAlerts <= 5}
          icon={AlertTriangle}
          iconColor="text-danger"
        />
        <StatCard
          label="Total Sessions"
          value={totalSessions.toLocaleString()}
          delta={`${sessions?.shields?.bot ?? 0} bot · ${sessions?.shields?.agent ?? 0} agent · ${sessions?.shields?.deepfake ?? 0} deepfake/voice`}
          icon={Users}
          iconColor="text-warning"
        />
        <StatCard
          label="Page Views (7 days)"
          value={pageViewsError ? "unavailable" : pageViews ? pageViews.page_views.toLocaleString() : "…"}
          delta="Across all projects"
          icon={Eye}
          iconColor="text-accent"
        />
      </div>
      {pageViewsError && (
        <p role="alert" className="text-sm text-danger">
          Page-view analytics could not be loaded: {pageViewsError instanceof Error ? pageViewsError.message : "request failed"}
        </p>
      )}
      <p className="text-xs text-muted -mt-4">
        Mean trust is the average 0–100 trust score across scored sessions in the last 7 days. It is not a percentage of all visitors or a site-wide human score.
      </p>

      {/* Charts row */}
      <div className="grid grid-cols-1 xl:grid-cols-3 gap-5">
        {/* Trust/Risk trend */}
        <div className="card p-5 col-span-2">
          <div className="flex items-center justify-between mb-4">
            <h2 className="text-sm font-medium text-foreground">
              Trust & Risk Trend (7d)
            </h2>
            <div className="flex items-center gap-4 text-xs text-muted">
              <span className="flex items-center gap-1.5">
                <span className="w-2 h-2 rounded-full bg-foreground inline-block" />
                Trust
              </span>
              <span className="flex items-center gap-1.5">
                <span className="w-2 h-2 rounded-full bg-muted inline-block" />
                Risk
              </span>
            </div>
          </div>
          {trustTrend.length === 0 ? (
            <p className="text-sm text-muted py-16 text-center">No trend data yet</p>
          ) : (
          <ResponsiveContainer width="100%" height={200}>
            <AreaChart data={trustTrend}>
              <defs>
                <linearGradient id="gTrust" x1="0" y1="0" x2="0" y2="1">
                  <stop offset="5%"  stopColor={chart.primary} stopOpacity={0.25} />
                  <stop offset="95%" stopColor={chart.primary} stopOpacity={0} />
                </linearGradient>
                <linearGradient id="gRisk" x1="0" y1="0" x2="0" y2="1">
                  <stop offset="5%"  stopColor={chart.secondary} stopOpacity={0.2} />
                  <stop offset="95%" stopColor={chart.secondary} stopOpacity={0} />
                </linearGradient>
              </defs>
              <CartesianGrid strokeDasharray="3 3" stroke={chart.grid} />
              <XAxis dataKey="time" tick={{ fill: chart.axis, fontSize: 11 }} tickLine={false} axisLine={false} />
              <YAxis domain={[0, 100]} tick={{ fill: chart.axis, fontSize: 11 }} tickLine={false} axisLine={false} />
              <Tooltip {...tip} />
              <Area type="monotone" dataKey="trust" stroke={chart.primary} fill="url(#gTrust)" strokeWidth={2} dot={false} />
              <Area type="monotone" dataKey="risk"  stroke={chart.secondary} fill="url(#gRisk)"  strokeWidth={2} dot={false} />
            </AreaChart>
          </ResponsiveContainer>
          )}
        </div>

        {/* Risk distribution */}
        <div className="card p-5">
          <h2 className="text-sm font-medium text-foreground mb-4">
            Risk Distribution
          </h2>
          <div className="flex flex-col items-center">
            <ResponsiveContainer width="100%" height={150}>
              <PieChart>
                <Pie
                  data={riskDist}
                  cx="50%"
                  cy="50%"
                  innerRadius={45}
                  outerRadius={65}
                  paddingAngle={3}
                  dataKey="value"
                >
                  {riskDist.map((entry) => (
                    <Cell key={entry.name} fill={entry.color} />
                  ))}
                </Pie>
                <Tooltip
                  {...tip}
                  formatter={(v: number) => [`${v}`, "sessions"]}
                />
              </PieChart>
            </ResponsiveContainer>
            <div className="w-full space-y-2 mt-2">
              {riskDist.map((d) => (
                <div key={d.name} className="flex items-center justify-between text-xs">
                  <span className="flex items-center gap-2 text-muted-foreground">
                    <span
                      className="w-2 h-2 rounded-full shrink-0"
                      style={{ background: d.color }}
                    />
                    {d.name}
                  </span>
                  <span className="text-foreground font-medium">{d.value}</span>
                </div>
              ))}
            </div>
          </div>
        </div>
      </div>

      {/* Recent sessions */}
      <div className="card">
        <div className="flex items-center justify-between px-5 py-4 border-b border-border">
          <h2 className="text-sm font-medium text-foreground">Recent Sessions</h2>
          <Link href="/sessions" className="text-xs text-muted-foreground hover:text-foreground">
            View all
          </Link>
        </div>
        {sessLoading ? (
          <div className="px-5 py-8 text-center text-muted text-sm">Loading…</div>
        ) : (
          <div className="divide-y divide-border">
            {(sessions?.sessions ?? []).slice(0, 8).map((sess) => (
              <Link
                key={sess.id}
                href={`/sessions/${sess.id}`}
                className="flex items-center gap-4 px-5 py-3 hover:bg-surface-2 transition-colors"
              >
                <div className="min-w-0 flex-1">
                  <p className="text-xs font-mono text-foreground truncate">{sess.id}</p>
                  <p className="text-[11px] text-muted">
                    {sess.recommendation ?? "not scored"}
                    {sess.top_reason ? ` · ${sess.top_reason}` : ""}
                  </p>
                </div>
                <span className="text-[11px] text-muted shrink-0">
                  {sess.trust_score == null ? "not scored" : `trust ${Math.round(sess.trust_score)}`}
                </span>
                <Badge variant={statusVariant(sess.status)}>{sess.status}</Badge>
                <Badge variant="gray" className="hidden sm:inline-flex">{sess.type}</Badge>
                <span className="text-[11px] text-muted hidden md:block shrink-0">
                  {formatDate(sess.created_at)}
                </span>
              </Link>
            ))}
            {(sessions?.sessions ?? []).length === 0 && (
              <div className="px-5 py-8 text-center text-muted text-sm">
                No sessions yet. Integrate the SDK to start seeing data.
              </div>
            )}
          </div>
        )}
      </div>

      {/* Open alerts preview */}
      {openAlerts > 0 && (
        <div className="card">
          <div className="flex items-center justify-between px-5 py-4 border-b border-border">
            <h2 className="text-sm font-medium text-foreground flex items-center gap-2">
              <AlertTriangle className="w-4 h-4 text-muted" />
              Open Alerts
            </h2>
            <Link href="/alerts" className="text-xs text-muted-foreground hover:text-foreground">
              View all
            </Link>
          </div>
          <div className="divide-y divide-border">
            {(alerts?.alerts ?? []).slice(0, 4).map((a) => (
              <div key={a.id} className="flex items-center gap-4 px-5 py-3">
                <Badge variant={severityVariant(a.severity)}>{a.severity}</Badge>
                <p className="flex-1 text-xs text-foreground truncate">{a.title}</p>
                <span className="text-[11px] text-muted shrink-0 hidden sm:block">
                  {formatDate(a.created_at)}
                </span>
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}
