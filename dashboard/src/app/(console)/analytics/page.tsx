"use client";

import {
  AreaChart, Area, BarChart, Bar,
  XAxis, YAxis, CartesianGrid, Tooltip,
  ResponsiveContainer, LineChart, Line, Legend,
} from "recharts";
import { StatCard } from "@/components/ui/StatCard";
import { TrendingUp, Users, ShieldAlert, CheckCircle } from "lucide-react";

// In production these come from ClickHouse /analytics/* endpoints
const trustTrend = [
  { date: "Jul 28", avg_trust: 84, avg_risk: 18, sessions: 420 },
  { date: "Jul 29", avg_trust: 87, avg_risk: 15, sessions: 510 },
  { date: "Jul 30", avg_trust: 82, avg_risk: 22, sessions: 480 },
  { date: "Jul 31", avg_trust: 90, avg_risk: 12, sessions: 620 },
  { date: "Aug 1",  avg_trust: 88, avg_risk: 14, sessions: 590 },
  { date: "Aug 2",  avg_trust: 91, avg_risk: 10, sessions: 710 },
  { date: "Aug 3",  avg_trust: 92, avg_risk: 9,  sessions: 680 },
];

const moduleBreakdown = [
  { module: "Fraud",       flagged: 12, total: 340 },
  { module: "Bot",         flagged: 28, total: 680 },
  { module: "Interview",   flagged: 8,  total: 120 },
  { module: "Deepfake",    flagged: 3,  total: 98 },
  { module: "Anomaly",     flagged: 15, total: 290 },
];

const topSignals = [
  { name: "New device",          count: 142 },
  { name: "Location mismatch",   count: 98 },
  { name: "Abnormal behavior",   count: 87 },
  { name: "Window switches",     count: 64 },
  { name: "VPN detected",        count: 51 },
  { name: "Failed logins",       count: 43 },
];

const TOOLTIP_STYLE = {
  contentStyle: { background: "#18181b", border: "1px solid #27272a", borderRadius: 8 },
  labelStyle: { color: "#a1a1aa" },
  itemStyle: { color: "#e4e4e7" },
};

export default function AnalyticsPage() {
  return (
    <div className="space-y-6 max-w-7xl">
      <div>
        <h1 className="text-xl font-semibold text-white">Analytics</h1>
        <p className="text-sm text-zinc-500 mt-0.5">
          Trust patterns, risk trends, and platform intelligence
        </p>
      </div>

      {/* Summary stats */}
      <div className="grid grid-cols-2 lg:grid-cols-4 gap-4">
        <StatCard label="Avg Trust Score" value="91" delta="↑ 4 pts this week" positive icon={TrendingUp} iconColor="text-emerald-400" />
        <StatCard label="Verified Users"  value="12,480" delta="87% of total" positive icon={Users} iconColor="text-brand-400" />
        <StatCard label="Risk Events"     value="324" delta="↓ 12% from last week" positive icon={ShieldAlert} iconColor="text-amber-400" />
        <StatCard label="Fraud Prevented" value="89" delta="Saved est. $42,000" positive icon={CheckCircle} iconColor="text-green-400" />
      </div>

      {/* Trust & Risk trend */}
      <div className="card p-5">
        <h2 className="text-sm font-medium text-zinc-300 mb-4">
          7-Day Trust & Risk Trend
        </h2>
        <ResponsiveContainer width="100%" height={220}>
          <LineChart data={trustTrend}>
            <CartesianGrid strokeDasharray="3 3" stroke="#27272a" />
            <XAxis dataKey="date" tick={{ fill: "#71717a", fontSize: 11 }} tickLine={false} axisLine={false} />
            <YAxis domain={[0, 100]} tick={{ fill: "#71717a", fontSize: 11 }} tickLine={false} axisLine={false} />
            <Tooltip {...TOOLTIP_STYLE} />
            <Legend wrapperStyle={{ fontSize: 12, color: "#71717a" }} />
            <Line type="monotone" dataKey="avg_trust" stroke="#6366f1" strokeWidth={2} dot={false} name="Avg Trust" />
            <Line type="monotone" dataKey="avg_risk"  stroke="#f87171" strokeWidth={2} dot={false} name="Avg Risk" />
          </LineChart>
        </ResponsiveContainer>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-2 gap-4">
        {/* Session volume */}
        <div className="card p-5">
          <h2 className="text-sm font-medium text-zinc-300 mb-4">Session Volume</h2>
          <ResponsiveContainer width="100%" height={180}>
            <BarChart data={trustTrend}>
              <CartesianGrid strokeDasharray="3 3" stroke="#27272a" vertical={false} />
              <XAxis dataKey="date" tick={{ fill: "#71717a", fontSize: 11 }} tickLine={false} axisLine={false} />
              <YAxis tick={{ fill: "#71717a", fontSize: 11 }} tickLine={false} axisLine={false} />
              <Tooltip {...TOOLTIP_STYLE} />
              <Bar dataKey="sessions" fill="#6366f1" radius={[4, 4, 0, 0]} name="Sessions" />
            </BarChart>
          </ResponsiveContainer>
        </div>

        {/* Module flag rates */}
        <div className="card p-5">
          <h2 className="text-sm font-medium text-zinc-300 mb-4">Module Flag Rates</h2>
          <ResponsiveContainer width="100%" height={180}>
            <BarChart data={moduleBreakdown} layout="vertical">
              <CartesianGrid strokeDasharray="3 3" stroke="#27272a" horizontal={false} />
              <XAxis type="number" tick={{ fill: "#71717a", fontSize: 11 }} tickLine={false} axisLine={false} />
              <YAxis dataKey="module" type="category" width={65} tick={{ fill: "#a1a1aa", fontSize: 11 }} tickLine={false} axisLine={false} />
              <Tooltip {...TOOLTIP_STYLE} />
              <Bar dataKey="flagged" fill="#f87171" radius={[0, 4, 4, 0]} name="Flagged" />
            </BarChart>
          </ResponsiveContainer>
        </div>
      </div>

      {/* Top signals */}
      <div className="card p-5">
        <h2 className="text-sm font-medium text-zinc-300 mb-4">
          Top Risk Signals (Last 7 Days)
        </h2>
        <div className="space-y-3">
          {topSignals.map((sig, i) => {
            const pct = (sig.count / topSignals[0].count) * 100;
            return (
              <div key={sig.name} className="flex items-center gap-3">
                <span className="w-4 text-xs text-zinc-600 text-right shrink-0">{i + 1}</span>
                <div className="flex-1">
                  <div className="flex items-center justify-between mb-1">
                    <span className="text-xs text-zinc-300">{sig.name}</span>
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
      </div>
    </div>
  );
}
