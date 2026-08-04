"use client";

import useSWR from "swr";
import {
  ShieldCheck,
  AlertTriangle,
  Zap,
  Users,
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
import { ScoreRing } from "@/components/ui/ScoreRing";
import { formatDate } from "@/lib/utils";
import { listSessions, listAlerts, getAnalyticsOverview } from "@/lib/api";

const fetcher = () => listSessions({ limit: 20 });
const alertFetcher = () => listAlerts({ status: "open", limit: 10 });
const analyticsFetcher = () => getAnalyticsOverview(7);

export default function DashboardPage() {
  const { data: sessions, isLoading: sessLoading } = useSWR("sessions", fetcher, {
    refreshInterval: 10000,
  });
  const { data: alerts } = useSWR("alerts-open", alertFetcher, {
    refreshInterval: 15000,
  });
  const { data: analytics } = useSWR("analytics-overview", analyticsFetcher, {
    refreshInterval: 30000,
  });

  const totalSessions = sessions?.count ?? 0;
  const activeSessions = sessions?.sessions.filter((s) => s.status === "active").length ?? 0;
  const scored = sessions?.sessions.filter((s) => s.trust_score != null) ?? [];
  const avgTrust =
    scored.length > 0
      ? scored.reduce((acc, s) => acc + (s.trust_score ?? 0), 0) / scored.length
      : analytics?.summary.avg_trust ?? 0;
  const openAlerts = alerts?.count ?? 0;

  const trustTrend = (analytics?.trend ?? []).map((p) => ({
    time: p.label,
    trust: p.avg_trust,
    risk: p.avg_risk,
  }));

  const sessList = sessions?.sessions ?? [];
  const riskBuckets = { Low: 0, Moderate: 0, High: 0, Critical: 0 };
  for (const s of sessList) {
    const r = s.risk_score;
    if (r == null) continue;
    if (r < 30) riskBuckets.Low++;
    else if (r < 60) riskBuckets.Moderate++;
    else if (r < 80) riskBuckets.High++;
    else riskBuckets.Critical++;
  }
  const riskTotal = Object.values(riskBuckets).reduce((a, b) => a + b, 0) || 1;
  const riskDist = [
    { name: "Low", value: Math.round((riskBuckets.Low / riskTotal) * 100), color: "#34d399" },
    { name: "Moderate", value: Math.round((riskBuckets.Moderate / riskTotal) * 100), color: "#fbbf24" },
    { name: "High", value: Math.round((riskBuckets.High / riskTotal) * 100), color: "#fb923c" },
    { name: "Critical", value: Math.round((riskBuckets.Critical / riskTotal) * 100), color: "#f87171" },
  ];

  const trustDelta = analytics?.summary.avg_trust_delta ?? 0;

  return (
    <div className="space-y-6 max-w-7xl">
      {/* Page header */}
      <div>
        <h1 className="text-xl font-semibold text-white">Trust Overview</h1>
        <p className="text-sm text-zinc-500 mt-0.5">
          Real-time trust health across your platform
        </p>
      </div>

      {/* Stat cards */}
      <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
        <StatCard
          label="Trust Health"
          value={`${Math.round(avgTrust)}%`}
          delta={
            trustDelta === 0
              ? "No change vs prior period"
              : `${trustDelta > 0 ? "↑" : "↓"} ${Math.abs(trustDelta).toFixed(1)} pts vs prior period`
          }
          positive={trustDelta >= 0}
          icon={ShieldCheck}
          iconColor="text-emerald-400"
        />
        <StatCard
          label="Active Sessions"
          value={activeSessions}
          delta="Live"
          icon={Zap}
          iconColor="text-brand-400"
        />
        <StatCard
          label="Open Alerts"
          value={openAlerts}
          delta={openAlerts > 5 ? "Action required" : "Within normal range"}
          positive={openAlerts <= 5}
          icon={AlertTriangle}
          iconColor="text-amber-400"
        />
        <StatCard
          label="Total Sessions"
          value={totalSessions.toLocaleString()}
          delta={`${analytics?.summary.total_sessions ?? 0} in last 7 days`}
          icon={Users}
          iconColor="text-purple-400"
        />
      </div>

      {/* Charts row */}
      <div className="grid grid-cols-1 lg:grid-cols-3 gap-4">
        {/* Trust/Risk trend */}
        <div className="card p-5 col-span-2">
          <div className="flex items-center justify-between mb-4">
            <h2 className="text-sm font-medium text-zinc-300">
              Trust & Risk Trend (7d)
            </h2>
            <div className="flex items-center gap-4 text-xs text-zinc-500">
              <span className="flex items-center gap-1.5">
                <span className="w-2 h-2 rounded-full bg-brand-400 inline-block" />
                Trust
              </span>
              <span className="flex items-center gap-1.5">
                <span className="w-2 h-2 rounded-full bg-red-400 inline-block" />
                Risk
              </span>
            </div>
          </div>
          {trustTrend.length === 0 ? (
            <p className="text-sm text-zinc-600 py-16 text-center">No trend data yet</p>
          ) : (
          <ResponsiveContainer width="100%" height={200}>
            <AreaChart data={trustTrend}>
              <defs>
                <linearGradient id="gTrust" x1="0" y1="0" x2="0" y2="1">
                  <stop offset="5%"  stopColor="#6366f1" stopOpacity={0.3} />
                  <stop offset="95%" stopColor="#6366f1" stopOpacity={0} />
                </linearGradient>
                <linearGradient id="gRisk" x1="0" y1="0" x2="0" y2="1">
                  <stop offset="5%"  stopColor="#f87171" stopOpacity={0.3} />
                  <stop offset="95%" stopColor="#f87171" stopOpacity={0} />
                </linearGradient>
              </defs>
              <CartesianGrid strokeDasharray="3 3" stroke="#27272a" />
              <XAxis dataKey="time" tick={{ fill: "#71717a", fontSize: 11 }} tickLine={false} axisLine={false} />
              <YAxis domain={[0, 100]} tick={{ fill: "#71717a", fontSize: 11 }} tickLine={false} axisLine={false} />
              <Tooltip
                contentStyle={{ background: "#18181b", border: "1px solid #27272a", borderRadius: 8 }}
                labelStyle={{ color: "#a1a1aa" }}
                itemStyle={{ color: "#e4e4e7" }}
              />
              <Area type="monotone" dataKey="trust" stroke="#6366f1" fill="url(#gTrust)" strokeWidth={2} dot={false} />
              <Area type="monotone" dataKey="risk"  stroke="#f87171" fill="url(#gRisk)"  strokeWidth={2} dot={false} />
            </AreaChart>
          </ResponsiveContainer>
          )}
        </div>

        {/* Risk distribution */}
        <div className="card p-5">
          <h2 className="text-sm font-medium text-zinc-300 mb-4">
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
                  contentStyle={{ background: "#18181b", border: "1px solid #27272a", borderRadius: 8 }}
                  formatter={(v: number) => [`${v}%`, ""]}
                />
              </PieChart>
            </ResponsiveContainer>
            <div className="w-full space-y-2 mt-2">
              {riskDist.map((d) => (
                <div key={d.name} className="flex items-center justify-between text-xs">
                  <span className="flex items-center gap-2 text-zinc-400">
                    <span
                      className="w-2 h-2 rounded-full shrink-0"
                      style={{ background: d.color }}
                    />
                    {d.name}
                  </span>
                  <span className="text-zinc-300 font-medium">{d.value}%</span>
                </div>
              ))}
            </div>
          </div>
        </div>
      </div>

      {/* Recent sessions */}
      <div className="card">
        <div className="flex items-center justify-between px-5 py-4 border-b border-zinc-800">
          <h2 className="text-sm font-medium text-zinc-300">Recent Sessions</h2>
          <a href="/sessions" className="text-xs text-brand-400 hover:text-brand-300">
            View all →
          </a>
        </div>
        {sessLoading ? (
          <div className="px-5 py-8 text-center text-zinc-600 text-sm">Loading…</div>
        ) : (
          <div className="divide-y divide-zinc-800">
            {(sessions?.sessions ?? []).slice(0, 8).map((sess) => (
              <div
                key={sess.id}
                className="flex items-center gap-4 px-5 py-3 hover:bg-zinc-800/30 transition-colors"
              >
                <div className="flex gap-2 shrink-0">
                  <ScoreRing score={sess.trust_score ?? 75} size={36} strokeWidth={4} type="trust" />
                  <ScoreRing score={sess.risk_score  ?? 20} size={36} strokeWidth={4} type="risk" />
                </div>
                <div className="min-w-0 flex-1">
                  <p className="text-xs font-mono text-zinc-300 truncate">{sess.id}</p>
                  <p className="text-[11px] text-zinc-600">{sess.user_id ?? "anonymous"}</p>
                </div>
                <Badge variant={statusVariant(sess.status)}>{sess.status}</Badge>
                <Badge variant="gray" className="hidden sm:inline-flex">{sess.type}</Badge>
                <span className="text-[11px] text-zinc-600 hidden md:block shrink-0">
                  {formatDate(sess.created_at)}
                </span>
              </div>
            ))}
            {(sessions?.sessions ?? []).length === 0 && (
              <div className="px-5 py-8 text-center text-zinc-600 text-sm">
                No sessions yet. Integrate the SDK to start seeing data.
              </div>
            )}
          </div>
        )}
      </div>

      {/* Open alerts preview */}
      {openAlerts > 0 && (
        <div className="card">
          <div className="flex items-center justify-between px-5 py-4 border-b border-zinc-800">
            <h2 className="text-sm font-medium text-zinc-300 flex items-center gap-2">
              <AlertTriangle className="w-4 h-4 text-amber-400" />
              Open Alerts
            </h2>
            <a href="/alerts" className="text-xs text-brand-400 hover:text-brand-300">
              View all →
            </a>
          </div>
          <div className="divide-y divide-zinc-800">
            {(alerts?.alerts ?? []).slice(0, 4).map((a) => (
              <div key={a.id} className="flex items-center gap-4 px-5 py-3">
                <Badge variant={severityVariant(a.severity)}>{a.severity}</Badge>
                <p className="flex-1 text-xs text-zinc-300 truncate">{a.title}</p>
                <span className="text-[11px] text-zinc-600 shrink-0 hidden sm:block">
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
