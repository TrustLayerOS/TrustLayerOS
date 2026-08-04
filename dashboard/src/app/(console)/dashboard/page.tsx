"use client";

import useSWR from "swr";
import {
  ShieldCheck,
  AlertTriangle,
  Zap,
  Users,
  TrendingUp,
  Activity,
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
import { Badge, severityVariant, statusVariant, recommendationVariant } from "@/components/ui/Badge";
import { ScoreRing } from "@/components/ui/ScoreRing";
import { formatDate, trustColor, riskColor } from "@/lib/utils";
import { listSessions, listAlerts } from "@/lib/api";

const fetcher = () => listSessions({ limit: 20 });
const alertFetcher = () => listAlerts({ status: "open", limit: 10 });

// Mock trend data (in production these would come from ClickHouse analytics API)
const trustTrend = [
  { time: "00:00", trust: 88, risk: 14 },
  { time: "04:00", trust: 85, risk: 18 },
  { time: "08:00", trust: 91, risk: 11 },
  { time: "12:00", trust: 87, risk: 20 },
  { time: "16:00", trust: 93, risk: 9 },
  { time: "20:00", trust: 89, risk: 15 },
  { time: "Now",   trust: 92, risk: 12 },
];

const riskDist = [
  { name: "Low",      value: 65, color: "#34d399" },
  { name: "Moderate", value: 22, color: "#fbbf24" },
  { name: "High",     value: 10, color: "#fb923c" },
  { name: "Critical", value: 3,  color: "#f87171" },
];

export default function DashboardPage() {
  const { data: sessions, isLoading: sessLoading } = useSWR("sessions", fetcher, {
    refreshInterval: 10000,
  });
  const { data: alerts } = useSWR("alerts-open", alertFetcher, {
    refreshInterval: 15000,
  });

  const totalSessions = sessions?.count ?? 0;
  const activeSessions = sessions?.sessions.filter((s) => s.status === "active").length ?? 0;
  const avgTrust =
    sessions?.sessions.reduce((acc, s) => acc + (s.trust_score ?? 80), 0) /
    Math.max(sessions?.sessions.length ?? 1, 1);
  const openAlerts = alerts?.count ?? 0;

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
          value={`${Math.round(avgTrust ?? 88)}%`}
          delta="↑ 3% from yesterday"
          positive={true}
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
          delta="Last 24 hours"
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
              Trust & Risk Trend (24h)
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
